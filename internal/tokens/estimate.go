// SPDX-License-Identifier: MIT

// Package tokens estimates how many tokens a body carries to the client that reads it. The
// estimate is integer arithmetic over the count of the body's bytes and the sort of its
// content: no tokenizer runs on the defender's side — whichever one the attacker uses is
// unknown, and it is the order of the count that matters.
package tokens

// Kind is a sort of content as far as the tokens of a body go: an inline body, or a document
// of one of the generator's sorts.
type Kind uint8

// The sorts of content.
const (
	Text        Kind = iota // an inline body that is not JSON
	JSON                    // an inline body in JSON
	UsersJSON               // a listing of users
	AppLog                  // the log of an application
	SQLDump                 // the dump of a database
	CSV                     // a listing in CSV
	EnvDump                 // the dump of environment settings
	ActuatorEnv             // the environment of a Spring Boot actuator
	Refs                    // the references of a repository
	GitObject               // a loose object of a repository
	Noise                   // a text of words that say nothing together
)

// names is how each sort of content is called: the label of the metrics.
var names = [...]string{"text", "json", "users_json", "app_log", "sql_dump", "csv", "env_dump", "actuator_env", "refs", "git_object", "noise"}

// k10 holds, for each sort of content, the bytes a token of it takes, ten times over. A
// figure is the median of what the calibration of the estimate read with the tokenizers
// cl100k_base and o200k_base: of a generated document, twenty seeds at each of 16, 64, 256
// and 512 KB, a loose object asked by a tree and by a commit in turn; of an inline body,
// twenty seeds of each inline body the scenarios of the release state — nine in JSON and
// seventeen in prose, from the configuration of a repository to the configuration of the
// file service. The tool of the calibration stands outside the binary.
var k10 = [...]uint64{35, 33, 23, 25, 19, 20, 26, 35, 20, 19, 36}

// String returns how a sort of content is called.
func (k Kind) String() string {
	return names[k]
}

// Parse returns the sort of content a generated document names, and false when no sort of
// content goes by the name.
func Parse(name string) (Kind, bool) {
	for kind := Kind(0); kind < Kind(len(names)); kind++ {
		if kind.String() == name {
			return kind, true
		}
	}
	return 0, false
}

// Estimate returns the tokens a body of a sort of content carries: ten times its bytes,
// shared among the bytes a token of that sort takes. It allocates nothing.
func Estimate(k Kind, bodyBytes uint64) uint64 {
	return bodyBytes * 10 / k10[k]
}
