package main

import (
	"bytes"
	"errors"
	"math"
	"reflect"
	"testing"
)

func TestTotalArea(t *testing.T) {
	shapes := []Shape{
		Rectangle{Width: 3, Height: 4}, // 12
		Circle{Radius: 1},               // pi
	}
	got := TotalArea(shapes)
	want := 12 + math.Pi
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("TotalArea = %v, want %v", got, want)
	}
}

func TestConsoleLogger(t *testing.T) {
	var buf bytes.Buffer
	l := NewConsoleLogger(&buf)
	l.Log("hello")
	l.Log("world")
	if buf.String() != "hello\nworld\n" {
		t.Errorf("buffer = %q, want %q", buf.String(), "hello\nworld\n")
	}
}

func TestMemoryLogger(t *testing.T) {
	l := NewMemoryLogger()
	l.Log("a")
	l.Log("b")
	if !reflect.DeepEqual(l.Messages(), []string{"a", "b"}) {
		t.Errorf("Messages = %v, want [a b]", l.Messages())
	}
}

func TestLookup(t *testing.T) {
	m := map[string]string{"foo": "bar"}

	v, err := Lookup(m, "foo")
	if err != nil || v != "bar" {
		t.Errorf("hit: got (%q, %v), want (bar, nil)", v, err)
	}

	_, err = Lookup(m, "missing")
	if err == nil {
		t.Fatal("expected error on miss")
	}
	var nfe *NotFoundError
	if !errors.As(err, &nfe) {
		t.Fatalf("errors.As failed on %v", err)
	}
	if nfe.Key != "missing" {
		t.Errorf("nfe.Key = %q, want missing", nfe.Key)
	}
}
