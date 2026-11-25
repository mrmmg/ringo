package main

import "testing"

func TestPopupQueueOpensOnFirstAndClosesOnLast(t *testing.T) {
	var q popupQueue
	if !q.add("a") {
		t.Fatal("first call must open the popup")
	}
	if q.add("b") {
		t.Fatal("second call must not reopen it")
	}
	if q.add("a") {
		t.Fatal("duplicate add must be ignored")
	}
	if q.remove("a") {
		t.Fatal("queue still has b")
	}
	if got := q.list(); len(got) != 1 || got[0] != "b" {
		t.Fatalf("%v", got)
	}
	if !q.remove("b") {
		t.Fatal("last removal must close the popup")
	}
	if q.remove("zzz") {
		t.Fatal("unknown id must not report empty")
	}
}

func TestPlaceTopRight(t *testing.T) {
	x, y := placeTopRight(1920, 0, 1920, 460, 16) // second monitor to the right
	if x != 1920+1920-460-16 || y != 16 {
		t.Fatalf("%d,%d", x, y)
	}
}
