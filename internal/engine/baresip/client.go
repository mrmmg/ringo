package baresip

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strconv"
	"sync"
)

// Event is an asynchronous notification from baresip.
type Event struct {
	Type        string `json:"type"`
	Class       string `json:"class"`
	AccountAddr string `json:"accountaddr"`
	PeerURI     string `json:"peeruri"`
	ID          string `json:"id"`
	Param       string `json:"param"`
}

type response struct {
	OK    bool   `json:"ok"`
	Data  string `json:"data"`
	Token string `json:"token"`
}

// Client speaks the ctrl_tcp protocol over a connection.
type Client struct {
	conn   net.Conn
	wmu    sync.Mutex
	mu     sync.Mutex
	seq    int
	wait   map[string]chan response
	events chan Event
	done   chan struct{}
	err    error
}

// NewClient starts the read loop on conn. Events are delivered on Events();
// the channel is closed when the connection ends.
func NewClient(conn net.Conn) *Client {
	c := &Client{
		conn:   conn,
		wait:   map[string]chan response{},
		events: make(chan Event, 128),
		done:   make(chan struct{}),
	}
	go c.readLoop()
	return c
}

func (c *Client) Events() <-chan Event  { return c.events }
func (c *Client) Done() <-chan struct{} { return c.done }
func (c *Client) Close() error          { return c.conn.Close() }

func (c *Client) readLoop() {
	defer func() {
		c.mu.Lock()
		for _, ch := range c.wait {
			close(ch)
		}
		c.wait = map[string]chan response{}
		c.mu.Unlock()
		close(c.events)
		close(c.done)
	}()
	r := bufio.NewReader(c.conn)
	for {
		frame, err := ReadNetstring(r)
		if err != nil {
			c.err = err
			return
		}
		var head struct {
			Event    bool `json:"event"`
			Response bool `json:"response"`
		}
		if json.Unmarshal(frame, &head) != nil {
			continue // ignore garbage JSON, keep the stream alive
		}
		switch {
		case head.Event:
			var ev Event
			if json.Unmarshal(frame, &ev) == nil {
				select {
				case c.events <- ev:
				default: // slow consumer: drop rather than block the reader
				}
			}
		case head.Response:
			var rs response
			if json.Unmarshal(frame, &rs) != nil {
				continue
			}
			c.mu.Lock()
			ch, ok := c.wait[rs.Token]
			delete(c.wait, rs.Token)
			c.mu.Unlock()
			if ok {
				ch <- rs
			}
		}
	}
}

// Do sends a command and waits for the correlated response.
func (c *Client) Do(ctx context.Context, command, params string) (string, error) {
	c.mu.Lock()
	c.seq++
	token := strconv.Itoa(c.seq)
	ch := make(chan response, 1)
	c.wait[token] = ch
	c.mu.Unlock()

	payload, _ := json.Marshal(map[string]string{"command": command, "params": params, "token": token})
	c.wmu.Lock()
	err := WriteNetstring(c.conn, payload)
	c.wmu.Unlock()
	if err != nil {
		c.forget(token)
		return "", err
	}
	select {
	case rs, ok := <-ch:
		if !ok {
			return "", errors.New("baresip: connection closed")
		}
		if !rs.OK {
			return rs.Data, fmt.Errorf("baresip: %s failed: %s", command, rs.Data)
		}
		return rs.Data, nil
	case <-ctx.Done():
		c.forget(token)
		return "", ctx.Err()
	}
}

func (c *Client) forget(token string) {
	c.mu.Lock()
	delete(c.wait, token)
	c.mu.Unlock()
}
