package main

import (
	"sort"
	"sync"

	"github.com/example/softphone/internal/engine"
)

// popupQueue decides which incoming call the popup shows and when it must close.
// Several calls can ring at once; the popup shows the oldest and counts the rest.
type popupQueue struct {
	mu  sync.Mutex
	ids []engine.CallID
}

// add reports whether this is the first ringing call (popup must open).
func (q *popupQueue) add(id engine.CallID) (first bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, x := range q.ids {
		if x == id {
			return false
		}
	}
	q.ids = append(q.ids, id)
	return len(q.ids) == 1
}

// remove reports whether the queue became empty (popup must close).
func (q *popupQueue) remove(id engine.CallID) (empty bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i, x := range q.ids {
		if x == id {
			q.ids = append(q.ids[:i], q.ids[i+1:]...)
			return len(q.ids) == 0
		}
	}
	return false
}

func (q *popupQueue) list() []engine.CallID {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := append([]engine.CallID(nil), q.ids...)
	sort.SliceStable(out, func(i, j int) bool { return false }) // keep arrival order
	return out
}

// placeTopRight returns the popup origin inside a work area, with a margin.
func placeTopRight(areaX, areaY, areaW, popupW, margin int) (x, y int) {
	return areaX + areaW - popupW - margin, areaY + margin
}
