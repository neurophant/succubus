// SPDX-License-Identifier: MIT

package scenario

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// WebSocket is a stream of messages over a WebSocket connection, in the place of the answer of
// a state: a pause before every message, and the messages in a cycle.
type WebSocket struct {
	MessageDelayMS Range       `yaml:"message_delay_ms"`
	Messages       []WSMessage `yaml:"messages"`
}

// WSMessage is one message of a stream: an inline body or a generated document.
type WSMessage struct {
	Body  *string `yaml:"body"`
	Bloat *Bloat  `yaml:"bloat"`
}

// answerFields are the fields of the answer of a state, none of which a stream carries.
var answerFields = []string{"status", "headers", "delay_ms", "body", "bloat", "stream", "next", "reflect"}

// checkStream applies to the stream of a state the rules of the format. The state carries no
// field of an answer (E14). The list of its messages is not empty, and every message is one of
// a body and a generated document (E15). The pause before a message stays inside the limit of
// the hold (E19). The rules of a template and of a generated document hold for a message as
// they hold for a state.
func checkStream(id string, state *State, node *yaml.Node, limits Limits, fail, warn finding) {
	var carried []string
	for _, key := range answerFields {
		if child(node, key) != nil {
			carried = append(carried, key)
		}
	}
	if len(carried) > 0 {
		fail(lineOf(node), "E14", "state %s: a stream carries none of the fields of an answer; it carries %s", id, strings.Join(carried, ", "))
	}

	block := child(node, "websocket")
	delay := child(block, "message_delay_ms")
	if limits.MaxHoldMS > 0 && state.WS.MessageDelayMS.Max > limits.MaxHoldMS {
		fail(lineOf(delay), "E19", "state %s: message_delay_ms %d exceeds the hold limit of %d", id, state.WS.MessageDelayMS.Max, limits.MaxHoldMS)
	}

	list := child(block, "messages")
	if len(state.WS.Messages) == 0 {
		line := lineOf(list)
		if list == nil {
			line = lineOf(block)
		}
		fail(line, "E15", "state %s: the stream carries no message", id)
	}
	for j, message := range state.WS.Messages {
		item := entry(list, j)
		body, bloat := child(item, "body"), child(item, "bloat")
		where := fmt.Sprintf("state %s: message %d", id, j+1)
		switch {
		case message.Body != nil && message.Bloat != nil:
			fail(lineOf(bloat), "E15", "%s: body and bloat are both set; exactly one of them is allowed", where)
		case message.Body == nil && message.Bloat == nil:
			fail(lineOf(item), "E15", "%s: neither body nor bloat is set", where)
		}
		if message.Body != nil {
			for _, name := range UnknownPlaceholders(*message.Body) {
				fail(lineOf(body), "E11", "%s: unknown placeholder {{%s}}", where, name)
			}
		}
		checkBloat(where, message.Bloat, bloat, limits, fail, warn)
	}
}

// checkBloat applies to a generated document — the one of a state or the one of a message of a
// stream — the rules of the format: its size from one kilobyte, the lower bound first, up to
// the limit of the configuration (E7); its bait on one line and, even without its
// placeholders, within the limit of bytes (E12). A loose object takes no bait: one given is
// ignored, and warned of (W3). Noise takes none either, as its content means nothing on
// purpose: a bait given on it is an error (E17).
func checkBloat(where string, bloat *Bloat, node *yaml.Node, limits Limits, fail, warn finding) {
	if bloat == nil {
		return
	}
	size := lineOf(child(node, "size_kb"))
	if bloat.SizeKB.Min < 1 || bloat.SizeKB.Min > bloat.SizeKB.Max {
		fail(size, "E7", "%s: size_kb %d to %d: at least 1, the lower bound first", where, bloat.SizeKB.Min, bloat.SizeKB.Max)
	}
	if limits.MaxBloatKB > 0 && bloat.SizeKB.Max > limits.MaxBloatKB {
		fail(size, "E7", "%s: size_kb %d exceeds the limit of %d", where, bloat.SizeKB.Max, limits.MaxBloatKB)
	}
	bait := lineOf(child(node, "bait"))
	if strings.ContainsAny(bloat.Bait, "\r\n") {
		fail(bait, "E12", "%s: bait carries a line break", where)
	}
	static := placeholderRe.ReplaceAllString(bloat.Bait, "")
	if limits.MaxBaitBytes > 0 && len(static) > limits.MaxBaitBytes {
		fail(bait, "E12", "%s: bait is %d bytes even without its placeholders, over the limit of %d", where, len(static), limits.MaxBaitBytes)
	}
	if bloat.Kind == "git_object" && bloat.Bait != "" {
		warn(bait, "W3", "%s: git_object carries no bait; it is ignored", where)
	}
	if bloat.Kind == "noise" && bloat.Bait != "" {
		fail(bait, "E17", "%s: noise carries no bait: its content means nothing on purpose", where)
	}
}
