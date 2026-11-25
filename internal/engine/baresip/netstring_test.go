package baresip

import (
	"bufio"
	"bytes"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestRoundTripAndMultipleFrames(t *testing.T) {
	var b bytes.Buffer
	for _, s := range []string{"hello", "", `{"a":1}`} {
		if err := WriteNetstring(&b, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	r := bufio.NewReader(&b)
	for _, want := range []string{"hello", "", `{"a":1}`} {
		got, err := ReadNetstring(r)
		if err != nil || string(got) != want {
			t.Fatalf("got %q %v want %q", got, err, want)
		}
	}
	if _, err := ReadNetstring(r); err != io.EOF {
		t.Fatalf("want EOF, got %v", err)
	}
}

func TestSplitReads(t *testing.T) {
	r := bufio.NewReader(iotest.OneByteReader(strings.NewReader("5:hello,3:abc,")))
	for _, want := range []string{"hello", "abc"} {
		got, err := ReadNetstring(r)
		if err != nil || string(got) != want {
			t.Fatalf("got %q %v", got, err)
		}
	}
}

func TestMalformed(t *testing.T) {
	for _, in := range []string{":x,", "a:b,", "5:hello;", "99999999999:x", "3:ab", "-1:x,", "5"} {
		_, err := ReadNetstring(bufio.NewReader(strings.NewReader(in)))
		if err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}

func FuzzReadNetstring(f *testing.F) {
	f.Add("5:hello,")
	f.Add("0:,")
	f.Add("::")
	f.Fuzz(func(t *testing.T, in string) {
		r := bufio.NewReader(strings.NewReader(in))
		for i := 0; i < 8; i++ {
			if _, err := ReadNetstring(r); err != nil {
				return
			}
		}
	})
}
