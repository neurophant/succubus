// SPDX-License-Identifier: MIT

package scenario

import (
	"mime"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Raw is the one value the reflect of a state takes. Such a state repeats the payload as the
// client sent it — cut and without control characters, but escaped for no type of content —
// and its answer carries no policy of content.
const Raw = "raw"

// checkReflect applies to the reflect of a state the rule of the format: the field takes raw
// alone, and stands on a state with an inline body whose type of content is not JSON (E18).
// In a JSON document the payload would break the syntax, and the bait of a generated document
// is placed as its generator quotes it. A state that reflects raw is warned of (W5) while the
// limits allow it; while they do not, it is warned of (W6) and the labyrinth is left out of
// the set: a state that reflects raw opens a weakness of its own on the host that serves it.
func (s *site) checkReflect(id string, state *State, node *yaml.Node, limits Limits, fail, warn finding) {
	if state.Reflect == "" {
		return
	}
	line := lineOf(child(node, "reflect"))
	switch {
	case state.Reflect != Raw:
		fail(line, "E18", "state %s: reflect is %s alone, not %q", id, Raw, state.Reflect)
	case state.Bloat != nil:
		fail(line, "E18", "state %s: a generated document takes no reflect; its bait is placed as its generator quotes it", id)
	case isJSON(declaredType(state.Headers)):
		fail(line, "E18", "state %s: a JSON answer takes no reflect; the payload would break the document", id)
	case limits.AllowRaw:
		warn(line, "W5", "state %s: reflect raw answers the payload as the client sent it, and carries no policy of content", id)
	default:
		s.leftOut = true
		warn(line, "W6", "state %s: reflect raw stands behind raw_reflection of the configuration, which is off: the labyrinth is left out", id)
	}
}

// declaredType is the type of content the headers of a state name, or nothing.
func declaredType(headers map[string]string) string {
	for name, value := range headers {
		if strings.EqualFold(name, "Content-Type") {
			return value
		}
	}
	return ""
}

// isJSON reports whether a type of content is a JSON document — application/json, or a type
// that ends in +json — which quotes whatever is placed inside it.
func isJSON(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	return err == nil && (mediaType == "application/json" || strings.HasSuffix(mediaType, "+json"))
}
