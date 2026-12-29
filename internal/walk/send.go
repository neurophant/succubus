// SPDX-License-Identifier: MIT

package walk

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptrace"
	"time"
)

// To returns what takes an ask to the living server at the target — an address every ask is
// asked after — with the client given. An answer is taken as the server gave it: a redirect
// is not followed, for the answer of a state is what is checked, and where it sends is said
// in the answer. The answer says how long its first byte took and whether the body came as
// long as the answer said it is.
func To(client *http.Client, target string) Send {
	staying := *client
	staying.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return func(ask Ask) Answer {
		var body io.Reader
		if len(ask.Body) > 0 {
			body = bytes.NewReader(ask.Body)
		}
		req, err := http.NewRequest(ask.Method, target+ask.URL, body) //nolint:gosec // the target is the operator's own, and the ask is the walk's
		if err != nil {
			return Answer{Err: err}
		}
		for name, values := range ask.Header {
			req.Header[name] = values
		}
		if ask.Agent != "" {
			req.Header.Set("User-Agent", ask.Agent)
		}
		started, first := time.Now(), time.Time{}
		trace := &httptrace.ClientTrace{GotFirstResponseByte: func() { first = time.Now() }}
		req = req.WithContext(httptrace.WithClientTrace(req.Context(), trace))
		res, err := staying.Do(req)
		if err != nil {
			return Answer{Err: err}
		}
		data, read := io.ReadAll(res.Body)
		answer := Answer{Status: res.StatusCode, Type: res.Header.Get("Content-Type"), Location: res.Header.Get("Location"),
			Body: data, Length: res.ContentLength}
		if !first.IsZero() {
			answer.First = first.Sub(started)
		}
		if err := errors.Join(read, res.Body.Close()); err != nil {
			answer.Err = err
			return answer
		}
		// A body of no said length came whole when nothing failed on the way.
		answer.Whole = res.ContentLength < 0 || int64(len(data)) == res.ContentLength
		return answer
	}
}
