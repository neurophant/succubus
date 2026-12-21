// SPDX-License-Identifier: MIT

// Package journal holds the port of the journal of requests: what a run keeps of each
// request the catch-all answers. The pipeline of a request writes to it; what carries the
// entries away — a file, nothing — stands behind the port.
package journal

import "time"

// The outcomes of a request, as the journal names them.
const (
	Answer   = "answer"   // a scenario answered
	Fallback = "fallback" // no route took the request
	Excluded = "excluded" // the tarpit leaves the request alone
	Rejected = "rejected" // a limit or a failure turned the request away
)

// Entry is what the journal keeps of one request: all the client sent, what came of it and
// what the client took. Its names are the keys it is written under. A field no step of the
// pipeline reached keeps its zero value.
type Entry struct {
	At              time.Time   `json:"at"`               // when the request arrived, in UTC
	Method          string      `json:"method"`           // the method of the request
	Path            string      `json:"path"`             // the path asked for, decoded
	Query           string      `json:"query"`            // the query of the request, as it came
	HTTPVersion     string      `json:"http_version"`     // the version of the request
	Host            string      `json:"host"`             // the host the request was sent to
	IP              string      `json:"ip"`               // the address of the client, as the pipeline sees it
	RemoteAddr      string      `json:"remote_addr"`      // the address of the connection, its port included, as the listener gives it
	ClientPort      int         `json:"client_port"`      // the port of the client's socket; zero when the address names none
	Headers         [][2]string `json:"headers"`          // every header of the request as a pair of a name and a value, Cookie and Authorization among them
	Body            string      `json:"body"`             // as much of the body as was read; a byte that is no part of a character is written as the replacement character
	BodyRead        int64       `json:"body_read"`        // how many bytes of the body were read
	BodyLength      int64       `json:"body_length"`      // how many bytes of the body the client said it sends; below zero when it did not say
	Payload         string      `json:"payload"`          // what the templates take as the payload: extracted, cut and without control characters
	Session         string      `json:"session"`          // the key of the session of the request
	Scenario        string      `json:"scenario"`         // the scenario that answered; empty when none did
	State           string      `json:"state"`            // the state that answered; empty when none did
	Depth           int         `json:"depth"`            // the depth of the state that answered
	Outcome         string      `json:"outcome"`          // answer, fallback, excluded or rejected
	Reason          string      `json:"reason"`           // why a request was left alone, turned away or failed; empty otherwise
	Status          int         `json:"status"`           // the status of the answer
	Bytes           uint64      `json:"bytes"`            // the bytes of the body written to the client
	TokensEstimated uint64      `json:"tokens_estimated"` // the estimate of the tokens in those bytes
	HoldMS          int64       `json:"hold_ms"`          // how long the answer held the client, in milliseconds
	Aborted         bool        `json:"aborted"`          // whether the client left before the answer was whole
	Tripwire        bool        `json:"tripwire"`         // whether the scenario that answered is a double
	DurationMS      int64       `json:"duration_ms"`      // how long the request took, from its arrival to the moment its line was written
}

// Journal takes the entry of a request once the request ended. It never fails a request:
// what it cannot keep is the journal's own loss.
type Journal interface {
	Record(Entry)
}

// Discard is the journal of a run that keeps none.
type Discard struct{}

// Record keeps nothing.
func (Discard) Record(Entry) {}
