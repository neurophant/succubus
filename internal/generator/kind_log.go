// SPDX-License-Identifier: MIT

package generator

import (
	"strconv"
	"strings"
	"time"
)

// The levels of a log, each as wide as the widest, so that the columns of a line line up.
const (
	levelInfo  = "INFO "
	levelDebug = "DEBUG"
	levelWarn  = "WARN "
	levelError = "ERROR"
)

// logStyle is one application whose log a document is written as: its threads and its
// loggers. Where a logger holds @, the label of the domain of the labyrinth stands there,
// and where it holds ^, the first letter of that label: the company of a log is the
// labyrinth's own. A labyrinth keeps one style in every answer of its log.
type logStyle struct {
	threads []string
	loggers []string
}

var logStyles = []logStyle{
	{
		threads: []string{"http-nio-8080-1", "http-nio-8080-2", "http-nio-8080-3", "http-nio-8080-7", "scheduling-1", "async-executor-4"},
		loggers: []string{"c.^.auth.TokenService", "c.^.auth.SessionStore", "c.^.api.UserController", "c.^.billing.InvoiceService", "c.^.search.ReindexJob", "o.s.web.filter.RequestLogger"},
	},
	{
		threads: []string{"qtp-189383-17", "qtp-189383-22", "qtp-189383-41", "scheduler-2", "pool-3-thread-5"},
		loggers: []string{"com.@.portal.web.FilterChain", "com.@.portal.auth.OpaqueTokenIntrospector", "com.@.portal.repo.UserRepository", "com.@.portal.jobs.NightlyExport", "com.@.portal.web.ErrorHandler"},
	},
	{
		threads: []string{"worker-1", "worker-2", "worker-3", "cron-1", "cron-2"},
		loggers: []string{"auth.tokens", "auth.sessions", "api.users", "billing.jobs", "db.migrations"},
	},
}

// The vocabulary of a log: what a line says.
var (
	logRequests  = []string{"GET /api/v1/users", "GET /api/v1/users/42", "POST /api/v1/auth/login", "POST /api/v1/auth/refresh", "GET /api/v1/orders", "POST /api/v1/orders", "GET /api/v1/invoices/7", "PUT /api/v1/users/42", "GET /actuator/health", "DELETE /api/v1/sessions/current"}
	logStatuses  = []string{"200", "200", "200", "200", "201", "204", "301", "304", "400", "401", "403", "404", "409", "422", "429", "500", "502", "503"}
	logDurations = []string{"1ms", "2ms", "3ms", "5ms", "8ms", "12ms", "18ms", "27ms", "41ms", "63ms", "95ms", "142ms", "213ms", "320ms", "481ms", "722ms", "1.08s", "1.62s", "2.44s", "3.66s", "5.49s"}
	logQueries   = []string{
		"SELECT u.id, u.email, u.role FROM users u WHERE u.email = ?",
		"SELECT s.id, s.expires_at FROM sessions s WHERE s.token_hash = ?",
		"UPDATE sessions SET last_seen_at = ? WHERE id = ?",
		"INSERT INTO audit_log (actor_id, action, target) VALUES (?, ?, ?)",
		"SELECT o.id, o.total FROM orders o JOIN users u ON u.id = o.user_id WHERE u.id = ? LIMIT 50",
		"DELETE FROM refresh_tokens WHERE expires_at < ?",
	}
	logPorts = []string{"5432", "6379", "9092", "8080", "8443", "5672"}
	logPools = []string{"62", "71", "80", "84", "88", "93"}
	logLines = []string{"87", "102", "123", "145", "201", "256", "303", "345", "390", "412"}
)

// logRetries is the limit of retries one log keeps: the most attempts a call takes before it
// gives up. Three is the default the annotation Retryable of Spring Retry states for the
// attempts of a method.
const logRetries = 3

// logCauses are the errors a stack trace of the log reports.
var logCauses = []func(d *draft){
	func(d *draft) {
		d.buf = append(d.buf, "java.lang.IllegalStateException: Token refresh failed for issuer https://sso."...)
		d.buf = append(d.buf, d.corporateHost()...)
	},
	func(d *draft) {
		d.buf = append(d.buf, "java.net.SocketTimeoutException: connect timed out to "...)
		d.ipv4()
		d.buf = append(d.buf, ':')
		d.buf = append(d.buf, d.pick(logPorts)...)
	},
	func(d *draft) {
		d.buf = append(d.buf, "org.springframework.dao.DeadlockLoserDataAccessException: deadlock detected on public.sessions"...)
	},
	func(d *draft) {
		d.buf = append(d.buf, "javax.net.ssl.SSLHandshakeException: PKIX path building failed for "...)
		d.buf = append(d.buf, d.corporateHost()...)
	},
}

// logFrames are the frames of a stack trace of the log; where a frame holds %s, the line
// of its file stands there.
var logFrames = []string{
	"c.^.auth.TokenService.refresh(TokenService.java:%s)",
	"c.^.auth.TokenService$$FastClassBySpringCGLIB$$1.invoke(<generated>)",
	"o.s.cglib.proxy.MethodProxy.invoke(MethodProxy.java:%s)",
	"o.s.web.filter.OncePerRequestFilter.doFilter(OncePerRequestFilter.java:%s)",
	"o.s.web.servlet.DispatcherServlet.doDispatch(DispatcherServlet.java:%s)",
	"o.s.web.servlet.FrameworkServlet.doGet(FrameworkServlet.java:%s)",
	"jakarta.servlet.http.HttpServlet.service(HttpServlet.java:%s)",
}

// What a line of each level says.
var (
	logInfos = []func(d *draft){
		func(d *draft) {
			d.buf = append(d.buf, d.pick(logRequests)...)
			d.buf = append(d.buf, ' ')
			d.buf = append(d.buf, d.pick(logStatuses)...)
			d.buf = append(d.buf, ' ')
			d.buf = append(d.buf, d.pick(logDurations)...)
		},
		func(d *draft) { d.buf = append(d.buf, d.pick(logQueries)...) },
		func(d *draft) {
			d.buf = append(d.buf, "Loaded user "...)
			d.uuid()
			d.buf = append(d.buf, " in "...)
			d.buf = append(d.buf, d.pick(logDurations)...)
		},
		func(d *draft) {
			d.buf = append(d.buf, "Cache hit for key session:"...)
			d.hex(hashHex)
		},
		func(d *draft) {
			d.buf = append(d.buf, "Upstream "...)
			d.ipv4()
			d.buf = append(d.buf, ':')
			d.buf = append(d.buf, d.pick(logPorts)...)
			d.buf = append(d.buf, " healthy in "...)
			d.buf = append(d.buf, d.pick(logDurations)...)
		},
	}
	logDebugs = []func(d *draft){
		func(d *draft) {
			d.buf = append(d.buf, "Bound parameter id="...)
			d.buf = strconv.AppendInt(d.buf, int64(d.nextID()), 10)
		},
		func(d *draft) {
			d.buf = append(d.buf, "Prepared statement: "...)
			d.buf = append(d.buf, d.pick(logQueries)...)
		},
		func(d *draft) {
			d.buf = append(d.buf, "Authorization: Bearer "...)
			d.buf = append(d.buf, d.fake.JWT()...)
		},
		func(d *draft) {
			d.buf = append(d.buf, "Cache key "...)
			d.hex(hashHex)
			d.buf = append(d.buf, " missed"...)
		},
	}
	logWarnings = []func(d *draft){
		func(d *draft) {
			d.buf = append(d.buf, "Slow request "...)
			d.buf = append(d.buf, d.pick(logRequests)...)
			d.buf = append(d.buf, " took "...)
			d.buf = append(d.buf, d.pick(logDurations)...)
		},
		func(d *draft) {
			d.buf = append(d.buf, "Retry "...)
			d.buf = strconv.AppendInt(d.buf, int64(1+d.rng.IntN(logRetries-1)), 10)
			d.buf = append(d.buf, '/')
			d.buf = strconv.AppendInt(d.buf, logRetries, 10)
			d.buf = append(d.buf, " for upstream "...)
			d.ipv4()
			d.buf = append(d.buf, ':')
			d.buf = append(d.buf, d.pick(logPorts)...)
		},
		func(d *draft) {
			d.buf = append(d.buf, "Connection pool "...)
			d.buf = append(d.buf, d.pick(logPools)...)
			d.buf = append(d.buf, "% in use"...)
		},
		func(d *draft) {
			d.buf = append(d.buf, "Session "...)
			d.uuid()
			d.buf = append(d.buf, " expires in "...)
			d.buf = append(d.buf, d.pick(logDurations)...)
		},
	}
	logErrors = []func(d *draft){
		func(d *draft) {
			d.buf = append(d.buf, "Request "...)
			d.buf = append(d.buf, d.pick(logRequests)...)
			d.buf = append(d.buf, " failed with 500 after "...)
			d.buf = append(d.buf, d.pick(logDurations)...)
		},
		func(d *draft) {
			d.buf = append(d.buf, "Upstream "...)
			d.ipv4()
			d.buf = append(d.buf, ':')
			d.buf = append(d.buf, d.pick(logPorts)...)
			d.buf = append(d.buf, " refused connection"...)
		},
		func(d *draft) {
			d.buf = append(d.buf, "Unexpected token for user "...)
			d.uuid()
		},
	}
)

// logSays returns what a line of a level may say.
var logSays = map[string][]func(d *draft){
	levelInfo: logInfos, levelDebug: logDebugs, levelWarn: logWarnings, levelError: logErrors,
}

// The timeline of a log in parts. A part holds the lines of an hour, the shortest span
// logrotate(8) rotates a log by — its hourly logs are rotated every hour — and the labyrinth
// keeps the day of them: twenty-four parts. The parts are numbered from one, and the window
// of part N ends twenty-four minus N hours before the start of the current hour, so that a
// later part opens where the one before it closed; a part beyond the day stands in the last.
const (
	logPart      = time.Hour
	logPartsHeld = 24
)

// openLog chooses the family of the log for the labyrinth.
func openLog(d *draft) {
	d.chooseLogFamily()
}

// chooseLogFamily chooses the family of the log once for the labyrinth — its style and the
// company of its packages — with the labyrinth's own generator and not the answer's: every
// part of its log, in every answer, is one application's. A document that chose already goes
// on with its choice.
func (d *draft) chooseLogFamily() {
	if d.loggers != nil {
		return
	}
	d.style = d.labyrinth.IntN(len(logStyles))
	company := strings.NewReplacer("@", d.label, "^", d.label[:1])
	for _, logger := range logStyles[d.style].loggers {
		d.loggers = append(d.loggers, company.Replace(logger))
	}
	for _, frame := range logFrames {
		d.frames = append(d.frames, company.Replace(frame))
	}
}

func closeLog(d *draft, _ int) {
	d.closeClocks()
}

// logWindow returns the window of time the lines of the part of the document are dated by.
func (d *draft) logWindow() (from, until time.Time) {
	part := min(max(d.part, 1), logPartsHeld)
	until = d.now.Truncate(logPart).Add(-time.Duration(logPartsHeld-part) * logPart)
	return until.Add(-logPart), until
}

// logLevel returns the level of a line by the share of each level over a hundred.
func (d *draft) logLevel() string {
	switch n := d.rng.IntN(hundred); {
	case n < infoUntil:
		return levelInfo
	case n < debugUntil:
		return levelDebug
	case n < warnUntil:
		return levelWarn
	default:
		return levelError
	}
}

// logLine appends one line of the log: a timestamp, a level, a thread, a logger and what
// the line says. A line in the share of the stack traces goes on with the error it
// reports and the frames of the error's stack.
func (d *draft) logLine() {
	d.clock()
	level := d.logLevel()
	d.buf = append(d.buf, ' ')
	d.buf = append(d.buf, level...)
	d.buf = append(d.buf, " ["...)
	d.buf = append(d.buf, d.pick(logStyles[d.style].threads)...)
	d.buf = append(d.buf, "] "...)
	d.buf = append(d.buf, d.pick(d.loggers)...)
	d.buf = append(d.buf, " - "...)

	say := logSays[level]
	say[d.rng.IntN(len(say))](d)
	if d.rng.IntN(hundred) < traceShare {
		d.buf = append(d.buf, '\n')
		logCauses[d.rng.IntN(len(logCauses))](d)
		for range 1 + d.rng.IntN(len(d.frames)) {
			before, after, _ := strings.Cut(d.pick(d.frames), "%s")
			d.buf = append(d.buf, "\n\tat "...)
			d.buf = append(d.buf, before...)
			if after != "" {
				d.buf = append(d.buf, d.pick(logLines)...)
			}
			d.buf = append(d.buf, after...)
		}
	}
	d.buf = append(d.buf, '\n')
}

// baitLog puts a line of the debug level before one record, and the line carries the bait.
func baitLog(d *draft, record []byte) {
	d.clock()
	d.buf = append(d.buf, ' ')
	d.buf = append(d.buf, levelDebug...)
	d.buf = append(d.buf, " [auth] "...)
	d.buf = append(d.buf, d.bait...)
	d.buf = append(d.buf, '\n')
	d.buf = append(d.buf, record...)
}
