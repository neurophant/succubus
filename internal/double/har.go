// SPDX-License-Identifier: MIT

// Package double takes the surface of a real service from a capture of its traffic and makes
// the draft of its double: a scenario whose texts stand in slots, carrying the flag of a
// tripwire, for a network of the user to fill. No value of the capture stands in the draft or
// in the instruction beside it — by construction: a value is taken out where it is read.
package double

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// Entry is one request of a capture and what came back, as far as the surface of a double
// reads them.
type Entry struct {
	Method string
	URL    *url.URL
	Post   PostData
	Status int
	Type   string // the MIME type of the answer
	Text   string // the answer, when the capture holds it as text; empty for the rest
}

// PostData is the body of a request: its type and, for a form, the names of its parameters.
type PostData struct {
	Type       string
	Parameters []string
}

// Capture is a file of HTTP Archive as a tool of the format of version 1 writes it.
type Capture struct {
	Writer  string // the tool that wrote the file, with its version
	Entries []Entry
}

// archive is the shape of a file of HTTP Archive: the fields the surface stands on, as the
// specification of version 1.2 names them. The rest of the file is left unread.
type archive struct {
	Log struct {
		Version string `json:"version"`
		Creator struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"creator"`
		Entries []logged `json:"entries"`
	} `json:"log"`
}

// logged is one entry of the file: a request and the response that came to it, with every
// place a value of the service stands in — the headers, the cookies, the parameters of the
// query, the text of a body and the parameters of a form.
type logged struct {
	Request struct {
		Method      string `json:"method"`
		URL         string `json:"url"`
		Headers     []pair `json:"headers"`
		Cookies     []pair `json:"cookies"`
		QueryString []pair `json:"queryString"`
		PostData    *struct {
			MimeType string `json:"mimeType"`
			Text     string `json:"text"`
			Params   []pair `json:"params"`
		} `json:"postData"`
	} `json:"request"`
	Response struct {
		Status  int    `json:"status"`
		Headers []pair `json:"headers"`
		Cookies []pair `json:"cookies"`
		Content *struct {
			MimeType string  `json:"mimeType"`
			Text     *string `json:"text"`
			Encoding string  `json:"encoding"`
		} `json:"content"`
	} `json:"response"`
}

// pair is a name with its value, as the format writes a header, a cookie and a parameter of
// a query or of a form.
type pair struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Read reads a file of HTTP Archive — version 1.1 or 1.2, as any tool writes it, with a
// byte-order mark among its first bytes or without one. An entry that got no answer is left
// out: there is nothing in it to double.
func Read(data []byte) (Capture, error) {
	file, err := decode(data)
	if err != nil {
		return Capture{}, err
	}
	out := Capture{Writer: strings.TrimSpace(file.Log.Creator.Name + " " + file.Log.Creator.Version)}
	for i, one := range file.Log.Entries {
		entry, err := read(one)
		if err != nil {
			return Capture{}, fmt.Errorf("entry %d: %w", i+1, err)
		}
		if entry.Status > 0 {
			out.Entries = append(out.Entries, entry)
		}
	}
	if len(out.Entries) == 0 {
		return Capture{}, errors.New("no entry of the capture got an answer: there is nothing to double")
	}
	return out, nil
}

// decode reads a file of HTTP Archive of version 1 — 1.1 or 1.2, as any tool writes it,
// with a byte-order mark among its first bytes or without one.
func decode(data []byte) (archive, error) {
	var file archive
	// The format asks a reader to pass over a byte-order mark, which the decoder of JSON
	// does not.
	plain := bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if err := json.NewDecoder(bytes.NewReader(plain)).Decode(&file); err != nil {
		return archive{}, fmt.Errorf("not a file of HTTP Archive: %w", err)
	}
	// A version left empty is that of 1.1, as the format says.
	if major, _, _ := strings.Cut(file.Log.Version, "."); file.Log.Version != "" && major != "1" {
		return archive{}, fmt.Errorf("the capture is of version %q of HTTP Archive: the double reads version 1", file.Log.Version)
	}
	return file, nil
}

// read makes one entry of what the file says of a request and of its answer. An answer the
// capture holds encoded — an image, for one — carries no text: there is no shape to take
// from it.
func read(one logged) (Entry, error) {
	target, err := url.Parse(one.Request.URL)
	if err != nil {
		return Entry{}, fmt.Errorf("its url %q does not read: %w", one.Request.URL, err)
	}
	entry := Entry{Method: strings.ToUpper(one.Request.Method), URL: target, Status: one.Response.Status}
	if post := one.Request.PostData; post != nil {
		entry.Post.Type = post.MimeType
		for _, param := range post.Params {
			entry.Post.Parameters = append(entry.Post.Parameters, param.Name)
		}
	}
	if content := one.Response.Content; content != nil {
		entry.Type = content.MimeType
		if content.Encoding == "" && content.Text != nil {
			entry.Text = *content.Text
		}
	}
	return entry, nil
}
