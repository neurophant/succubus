// SPDX-License-Identifier: MIT

package generator

// The content type a sort of document is served under when a state names none.
const (
	plainText = "text/plain; charset=utf-8"
	jsonType  = "application/json"
	csvType   = "text/csv"
)

// kinds are the sorts of documents the generator makes, each in the file that carries its
// name, with the content type each is served under by default.
var kinds = map[string]kind{
	"users_json":   {open: openUsers, record: (*draft).user, close: closeUsers, bait: baitUsers, contentType: jsonType},
	"app_log":      {open: openLog, record: (*draft).logLine, close: closeLog, bait: baitLog, contentType: plainText},
	"sql_dump":     {open: openDump, record: (*draft).sqlStatement, close: closeDump, bait: baitDump, contentType: plainText},
	"csv":          {open: openListing, record: (*draft).listingRow, close: closeNothing, bait: baitListing, contentType: csvType},
	"env_dump":     {open: openEnv, record: (*draft).envLine, close: closeNothing, bait: baitEnv, contentType: plainText},
	"actuator_env": {open: openActuator, record: (*draft).actuatorRecord, close: closeActuator, bait: baitActuator, contentType: jsonType},
}

// ContentType returns the content type a sort of document is served under when a state
// names none; a sort the generator does not make and an inline body are plain text.
func ContentType(kind string) string {
	if k, known := kinds[kind]; known {
		return k.contentType
	}
	return plainText
}

func closeNothing(*draft, int) {}

// The distributions of the documents are the owner's design decisions: a line of a log in
// the hundred below a level's bound is of that level, a line of the log in the share of the
// stack traces carries one, the user in so many of a listing holds an API key, and one
// INSERT of a dump holds its least and its most tuples.
const (
	infoUntil     = 60
	debugUntil    = 80
	warnUntil     = 92
	hundred       = 100
	traceShare    = 5
	apiKeyOneIn   = 40
	tuplesAtLeast = 5
	tuplesAtMost  = 20
)

// apiKeyMarker opens a key of an API: the kind of the key, then its random part.
const apiKeyMarker = "sk-live-" //nolint:gosec // the constant opens a value made from the seed; it is no credential
