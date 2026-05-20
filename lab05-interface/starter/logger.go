package main

import "io"

// TODO: define Logger interface with Log(msg string).
//
// TODO: ConsoleLogger writes each message + "\n" to an io.Writer.
//   - NewConsoleLogger(w io.Writer) *ConsoleLogger
//   - (*ConsoleLogger).Log(msg string)
//
// TODO: MemoryLogger stores all messages in a slice.
//   - NewMemoryLogger() *MemoryLogger
//   - (*MemoryLogger).Log(msg string)
//   - (*MemoryLogger).Messages() []string

var _ io.Writer // keep import; remove if you don't end up using io
