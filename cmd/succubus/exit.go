// SPDX-License-Identifier: MIT

package main

// exitStatus is an error that ends the binary with a code of its own, as main reads it: a
// command that found what it looked for ends with 1 and says nothing more — it has written
// what it found — and a command misused ends with 2, after the cause of the misuse.
type exitStatus struct {
	code  int
	cause error
}

func (e exitStatus) Error() string {
	if e.cause == nil {
		return ""
	}
	return e.cause.Error()
}

func (e exitStatus) Unwrap() error { return e.cause }

// misused makes the error of a misuse of a command: the binary ends with 2 after it.
func misused(err error) error { return exitStatus{code: 2, cause: err} }

// found is the end of a command that found what it looked for: the binary ends with 1.
func found() error { return exitStatus{code: 1} }
