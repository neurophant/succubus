// SPDX-License-Identifier: MIT

// Package scenarios holds the samples of the release, embedded in the binary. They serve a
// demo and a test alone: a run takes them by the flag --demo and never without it, and the
// set of a deployment is the one its operator brings.
package scenarios

import "embed"

// files are the samples, each embedded by its name.
//
//go:embed api-sqli-maze.yaml env-leak.yaml idor-api.yaml path-traversal.yaml spring-actuator.yaml wp-sqli-trap.yaml ws-chat.yaml xss-search.yaml
var files embed.FS

// FS returns the samples embedded.
func FS() embed.FS { return files }
