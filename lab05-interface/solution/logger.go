package main

import (
	"fmt"
	"io"
)

type Logger interface {
	Log(msg string)
}

type ConsoleLogger struct {
	w io.Writer
}

func NewConsoleLogger(w io.Writer) *ConsoleLogger {
	return &ConsoleLogger{w: w}
}

func (c *ConsoleLogger) Log(msg string) {
	fmt.Fprintln(c.w, msg)
}

type MemoryLogger struct {
	msgs []string
}

func NewMemoryLogger() *MemoryLogger {
	return &MemoryLogger{}
}

func (m *MemoryLogger) Log(msg string) {
	m.msgs = append(m.msgs, msg)
}

func (m *MemoryLogger) Messages() []string {
	return m.msgs
}
