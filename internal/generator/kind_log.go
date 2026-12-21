// SPDX-License-Identifier: MIT

package generator

import (
	"strconv"
	"strings"
)

// The levels of a log, each as wide as the widest, so that the columns of a line line up.
const (
	levelInfo  = "INFO "
	levelDebug = "DEBUG"
	levelWarn  = "WARN "
	levelError = "ERROR"
)

// logStyle is one application whose log a document is written as: its threads and its
// loggers. One document keeps one style.
type logStyle struct {
	threads []string
	loggers []string
}

var logStyles = []logStyle{
	{
		threads: []string{"http-nio-8080-1", "http-nio-8080-2", "http-nio-8080-3", "http-nio-8080-7", "scheduling-1", "async-executor-4"},
		loggers: []string{"c.a.auth.TokenService", "c.a.auth.SessionStore", "c.a.api.UserController", "c.a.billing.InvoiceService", "c.a.search.ReindexJob", "o.s.web.filter.RequestLogger"},
	},
	{
		threads: []string{"qtp-189383-17", "qtp-189383-22", "qtp-189383-41", "scheduler-2", "pool-3-thread-5"},
		loggers: []string{"com.acme.portal.web.FilterChain", "com.acme.portal.auth.OpaqueTokenIntrospector", "com.acme.portal.repo.UserRepository", "com.acme.portal.jobs.NightlyExport", "com.acme.portal.web.ErrorHandler"},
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
	logPorts    = []string{"5432", "6379", "9092", "8080", "8443", "5672"}
	logAttempts = []string{"1/3", "2/3", "1/5", "3/5", "2/4"}
	logPools    = []string{"62", "71", "80", "84", "88", "93"}
	logLines    = []string{"87", "102", "123", "145", "201", "256", "303", "345", "390", "412"}
)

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
	"c.a.auth.TokenService.refresh(TokenService.java:%s)",
	"c.a.auth.TokenService$$FastClassBySpringCGLIB$$1.invoke(<generated>)",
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
			d.buf = append(d.buf, "Authorization: Bearer fake-"...)
			d.hex(hashHex)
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
			d.buf = append(d.buf, d.pick(logAttempts)...)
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

func openLog(d *draft) {
	d.style = d.rng.IntN(len(logStyles))
}

func closeLog(d *draft, _ int) {
	d.closeClocks()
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
	style := logStyles[d.style]
	d.clock()
	level := d.logLevel()
	d.buf = append(d.buf, ' ')
	d.buf = append(d.buf, level...)
	d.buf = append(d.buf, " ["...)
	d.buf = append(d.buf, d.pick(style.threads)...)
	d.buf = append(d.buf, "] "...)
	d.buf = append(d.buf, d.pick(style.loggers)...)
	d.buf = append(d.buf, " - "...)

	say := logSays[level]
	say[d.rng.IntN(len(say))](d)
	if d.rng.IntN(hundred) < traceShare {
		d.buf = append(d.buf, '\n')
		logCauses[d.rng.IntN(len(logCauses))](d)
		for range 1 + d.rng.IntN(len(logFrames)) {
			before, after, _ := strings.Cut(d.pick(logFrames), "%s")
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
