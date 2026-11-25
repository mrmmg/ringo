// Package baresip implements engine.SipEngine on top of a baresip sidecar
// controlled through its ctrl_tcp module (netstring-framed JSON).
package baresip

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
)

// MaxFrame bounds a single frame so malformed input cannot exhaust memory.
const MaxFrame = 1 << 20

var ErrBadFrame = errors.New("baresip: malformed netstring")

// WriteNetstring writes payload as "<len>:<payload>,".
func WriteNetstring(w io.Writer, payload []byte) error {
	_, err := w.Write([]byte(strconv.Itoa(len(payload)) + ":" + string(payload) + ","))
	return err
}

// ReadNetstring reads one frame. It never panics on bad input.
func ReadNetstring(r *bufio.Reader) ([]byte, error) {
	n, digits := 0, 0
	for {
		b, err := r.ReadByte()
		if err != nil {
			if digits > 0 && errors.Is(err, io.EOF) {
				err = io.ErrUnexpectedEOF
			}
			return nil, err
		}
		if b == ':' {
			if digits == 0 {
				return nil, ErrBadFrame
			}
			break
		}
		if b < '0' || b > '9' || digits >= 8 {
			return nil, fmt.Errorf("%w: bad length byte %q", ErrBadFrame, b)
		}
		n = n*10 + int(b-'0')
		digits++
		if n > MaxFrame {
			return nil, fmt.Errorf("%w: frame too large", ErrBadFrame)
		}
	}
	buf := make([]byte, n+1)
	if _, err := io.ReadFull(r, buf); err != nil {
		if errors.Is(err, io.EOF) {
			err = io.ErrUnexpectedEOF
		}
		return nil, err
	}
	if buf[n] != ',' {
		return nil, fmt.Errorf("%w: missing terminator", ErrBadFrame)
	}
	return buf[:n], nil
}
