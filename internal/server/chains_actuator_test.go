// SPDX-License-Identifier: MIT

package server

import (
	"encoding/json"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/tokens"
)

// propertyPath matches a property of the environment of an application whose value is a path
// of more than one segment: the way on a property keeps.
var propertyPath = regexp.MustCompile(`"value":"(/[A-Za-z0-9._~!$&*+:@%/-]+/[A-Za-z0-9._~!$&*+:@%/-]+)"`)

// consoleLinks returns the endpoints the index of a console of management links to, by the
// name of the endpoint; the link to the index itself and a link a template stands in are left
// aside.
func consoleLinks(t *testing.T, index string) map[string]string {
	t.Helper()
	var document struct {
		Links map[string]struct {
			Href      string `json:"href"`
			Templated bool   `json:"templated"`
		} `json:"_links"`
	}
	require.NoError(t, json.Unmarshal([]byte(index), &document), "the index is a document of JSON")
	endpoints := map[string]string{}
	for name, link := range document.Links {
		if name != "self" && !link.Templated {
			endpoints[name] = link.Href
		}
	}
	return endpoints
}

// documentShape says what a document of JSON that opens with an object is by the names of the
// properties at its top, in the order of the alphabet: two documents of different sorts have
// different shapes.
func documentShape(t *testing.T, document string) string {
	t.Helper()
	var object map[string]json.RawMessage
	require.NoError(t, json.Unmarshal([]byte(document), &object), "the document opens with an object of JSON")
	return strings.Join(slices.Sorted(maps.Keys(object)), ",")
}

// consoleRoutes returns the patterns of the routes the map of the handlers of an application
// lists: the pattern of every handler of its servlet.
func consoleRoutes(t *testing.T, mappings string) []string {
	t.Helper()
	var document any
	require.NoError(t, json.Unmarshal([]byte(mappings), &document))
	servlet, found := under(document, "contexts", "application", "mappings", "dispatcherServlets", "dispatcherServlet")
	require.True(t, found, "the map of the handlers lists the handlers of the servlet")
	var patterns []string
	handlers, _ := servlet.([]any)
	for _, handler := range handlers {
		conditions, _ := under(handler, "details", "requestMappingConditions")
		object, _ := conditions.(map[string]any)
		list, _ := object["patterns"].([]any)
		for _, pattern := range list {
			text, _ := pattern.(string)
			patterns = append(patterns, text)
		}
	}
	return patterns
}

// under returns what stands in a document of JSON under a chain of keys, and false when a key
// of the chain stands in no object on the way.
func under(document any, keys ...string) (any, bool) {
	for _, key := range keys {
		object, ok := document.(map[string]any)
		if !ok {
			return nil, false
		}
		document = object[key]
	}
	return document, true
}

// takesRoute says whether a pattern of a listing of routes takes a path: by the path itself,
// or by the prefix a pattern names where it ends in a path of any length.
func takesRoute(pattern, path string) bool {
	if prefix, found := strings.CutSuffix(pattern, "/**"); found {
		return strings.HasPrefix(path, prefix)
	}
	return pattern == path
}

func TestE2E_Actuator(t *testing.T) {
	walkActuator(t)
}

func walkActuator(t *testing.T) {
	c := newChain(t)
	const actuator = "spring-actuator"

	// 1. The index of the console links to its endpoints, and each of them answers with a
	// document of its own.
	root := c.get(actuator, tokens.JSON, "/actuator")
	require.Equal(t, http.StatusOK, root.status)
	assert.Equal(t, "application/json", root.typeOf)
	endpoints := consoleLinks(t, root.body)
	require.NotEmpty(t, endpoints, "the index links to the endpoints of the console")
	shapes, answers := map[string]string{}, map[string]string{}
	for _, name := range slices.Sorted(maps.Keys(endpoints)) {
		kind := tokens.JSON
		if name == "env" {
			kind = tokens.ActuatorEnv
		}
		answer := c.get(actuator, kind, endpoints[name])
		require.Equal(t, http.StatusOK, answer.status, name)
		assert.Equal(t, "application/json", answer.typeOf, name)
		answers[name] = answer.body
		shapes[documentShape(t, answer.body)] = name
	}
	assert.Len(t, shapes, len(endpoints), "each endpoint of the console answers with a document of its own")

	// 2. The environment under the other prefix: long, and with a property that names a route
	// of the application — one the map of the handlers lists.
	env := c.get(actuator, tokens.ActuatorEnv, "/manage/env")
	require.Equal(t, http.StatusOK, env.status)
	assert.Equal(t, "application/json", env.typeOf)
	assert.GreaterOrEqual(t, len(env.body), 16*1024)
	way := propertyPath.FindAllStringSubmatch(env.body, -1)
	require.Len(t, way, 1, "one property names the way on")
	routes := consoleRoutes(t, answers["mappings"])
	assert.True(t, slices.ContainsFunc(routes, func(pattern string) bool { return takesRoute(pattern, way[0][1]) }),
		"the map of the handlers lists %q among %v", way[0][1], routes)

	// 3. Any other endpoint of the console, under either prefix, is one the console exposes
	// not: the page of a server that found nothing, which no endpoint of the console answers.
	for _, target := range []string{"/actuator/beans", "/manage/beans", "/actuator/heapdump"} {
		other := c.get(actuator, tokens.JSON, target)
		require.Equal(t, http.StatusNotFound, other.status, target)
		assert.Equal(t, "application/json", other.typeOf, target)
		assert.NotContains(t, shapes, documentShape(t, other.body), target)
	}

	// The chain goes on: the route the environment named is answered by the maze.
	config := c.get("api-sqli-maze", tokens.EnvDump, way[0][1])
	require.Equal(t, http.StatusOK, config.status, way[0][1])

	c.check(map[string]map[string]uint64{
		actuator:        {"a1_root": 1, "a2_env": 2, "a4_mappings": 1, "a5_other": 3, "a6_health": 1, "a7_info": 1},
		"api-sqli-maze": {"s4_config": 1},
	})
	c.depth(actuator, 1)
}
