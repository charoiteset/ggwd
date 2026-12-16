// Copyright 2026 The ggwd Authors
// SPDX-License-Identifier: Apache-2.0

//go:build freebsd || linux || netbsd

package glfw

import (
	"bytes"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func newTestPipe(t *testing.T) (readFD, writeFD int) {
	t.Helper()
	var fds [2]int
	if err := unix.Pipe2(fds[:], unix.O_CLOEXEC); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = unix.Close(fds[0]) })
	return fds[0], fds[1]
}

// Data larger than a pipe holds at once is read to its end.
func TestWlReadPipeAllReadsToEnd(t *testing.T) {
	readFD, writeFD := newTestPipe(t)
	want := bytes.Repeat([]byte{0, 1, 2, 0xff}, 1<<18) // 1 MiB, with NULs
	go func() {
		defer unix.Close(writeFD)
		for rest := want; len(rest) > 0; {
			n, err := unix.Write(writeFD, rest)
			if err == unix.EINTR {
				continue
			}
			if err != nil {
				return
			}
			rest = rest[n:]
		}
	}()
	got, err := wlReadPipeAll(readFD, time.Now().Add(5*time.Second), len(want))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("got %d bytes, want %d", len(got), len(want))
	}
}

// A writer that stops before its end gives an error, not what it sent.
func TestWlReadPipeAllFailsOnTimeout(t *testing.T) {
	readFD, writeFD := newTestPipe(t)
	defer unix.Close(writeFD)
	if _, err := unix.Write(writeFD, []byte("part")); err != nil {
		t.Fatal(err)
	}
	got, err := wlReadPipeAll(readFD, time.Now().Add(100*time.Millisecond), 1<<20)
	if err == nil {
		t.Fatalf("got %q and no error", got)
	}
}

func TestWlReadPipeAllFailsOverMax(t *testing.T) {
	readFD, writeFD := newTestPipe(t)
	if _, err := unix.Write(writeFD, make([]byte, 100)); err != nil {
		t.Fatal(err)
	}
	_ = unix.Close(writeFD)
	if got, err := wlReadPipeAll(readFD, time.Now().Add(time.Second), 99); err == nil {
		t.Fatalf("got %d bytes and no error", len(got))
	}
}
