// SPDX-License-Identifier: MIT

package generator

import (
	"strconv"
	"time"
)

// The head and the tail of a dump, in the words a database's own tool writes them.
const (
	dumpOpen = "--\n-- PostgreSQL database dump\n--\n\n-- Dumped from database version 15.4\n-- Dumped by pg_dump version 15.4\n\nSET statement_timeout = 0;\nSET client_encoding = 'UTF8';\nSET standard_conforming_strings = on;\n\n"
	dumpShut = "\n--\n-- PostgreSQL database dump complete\n--\n"
)

// sessionLife is how long a session of the dump lasts after it began: the age a framework of
// the web keeps a session by default — two weeks (docs.djangoproject.com, the setting
// SESSION_COOKIE_AGE).
const sessionLife = 14 * 24 * time.Hour

// dumpTable is one table of a dump: its definition, the opening of an INSERT into it and
// how one row of it is written.
type dumpTable struct {
	define string
	insert string
	row    func(d *draft)
}

// The vocabulary of an audit: what was done, and to what.
var (
	auditActions = []string{"login", "logout", "password_change", "mfa_enable", "role_grant", "role_revoke", "api_key_create", "export_request"}
	auditTargets = []string{"user", "session", "invoice", "order", "report", "api_key", "webhook"}
)

var dumpTables = []dumpTable{
	{
		define: "CREATE TABLE public.users (\n    id integer NOT NULL,\n    email character varying(255) NOT NULL,\n    password_hash character varying(60),\n    role character varying(32),\n    mfa_enabled boolean,\n    created_at timestamp without time zone,\n    last_login_at timestamp without time zone\n);\n\n",
		insert: "INSERT INTO public.users (id, email, password_hash, role, mfa_enabled, created_at, last_login_at) VALUES ",
		row: func(d *draft) {
			d.buf = strconv.AppendInt(d.buf, int64(d.nextID()), 10)
			d.buf = append(d.buf, ",'"...)
			d.buf = append(d.buf, d.fake.Username()...)
			d.buf = append(d.buf, '@')
			d.buf = append(d.buf, d.corporateHost()...)
			d.buf = append(d.buf, "','"...)
			d.bcrypt()
			d.buf = append(d.buf, "','"...)
			d.buf = append(d.buf, d.pick(roles)...)
			d.buf = append(d.buf, "',"...)
			d.buf = strconv.AppendBool(d.buf, d.coin())
			d.buf = append(d.buf, ",'"...)
			d.sqlMoment(pastYears)
			d.buf = append(d.buf, "','"...)
			d.sqlMoment(recentWindow)
			d.buf = append(d.buf, "')"...)
		},
	},
	{
		define: "CREATE TABLE public.sessions (\n    id integer NOT NULL,\n    user_id integer NOT NULL,\n    token uuid NOT NULL,\n    token_hash character varying(40) NOT NULL,\n    ip inet,\n    created_at timestamp without time zone,\n    expires_at timestamp without time zone\n);\n\n",
		insert: "INSERT INTO public.sessions (id, user_id, token, token_hash, ip, created_at, expires_at) VALUES ",
		row: func(d *draft) {
			d.buf = strconv.AppendInt(d.buf, int64(d.nextID()), 10)
			d.buf = append(d.buf, ',')
			d.buf = strconv.AppendInt(d.buf, int64(d.nextID()), 10)
			d.buf = append(d.buf, ",'"...)
			d.uuid()
			d.buf = append(d.buf, "','"...)
			d.hex(hashHex)
			d.buf = append(d.buf, "','"...)
			d.ipv4()
			d.buf = append(d.buf, "','"...)
			// A session ends its lifetime after it began, never before.
			began := d.past(recentWindow)
			d.buf = append(d.buf, d.stamp(began, sqlStamp)...)
			d.buf = append(d.buf, "','"...)
			d.buf = append(d.buf, d.stamp(began.Add(sessionLife), sqlStamp)...)
			d.buf = append(d.buf, "')"...)
		},
	},
	{
		define: "CREATE TABLE public.audit_log (\n    id integer NOT NULL,\n    actor_id integer NOT NULL,\n    action character varying(64) NOT NULL,\n    target character varying(128),\n    created_at timestamp without time zone\n);\n\n",
		insert: "INSERT INTO public.audit_log (id, actor_id, action, target, created_at) VALUES ",
		row: func(d *draft) {
			d.buf = strconv.AppendInt(d.buf, int64(d.nextID()), 10)
			d.buf = append(d.buf, ',')
			d.buf = strconv.AppendInt(d.buf, int64(d.nextID()), 10)
			d.buf = append(d.buf, ",'"...)
			d.buf = append(d.buf, d.pick(auditActions)...)
			d.buf = append(d.buf, "','"...)
			d.buf = append(d.buf, d.pick(auditTargets)...)
			d.buf = append(d.buf, "','"...)
			d.sqlMoment(recentWindow)
			d.buf = append(d.buf, "')"...)
		},
	},
	{
		define: "CREATE TABLE public.api_keys (\n    id integer NOT NULL,\n    user_id integer NOT NULL,\n    key character varying(64) NOT NULL,\n    created_at timestamp without time zone\n);\n\n",
		insert: "INSERT INTO public.api_keys (id, user_id, key, created_at) VALUES ",
		row: func(d *draft) {
			d.buf = strconv.AppendInt(d.buf, int64(d.nextID()), 10)
			d.buf = append(d.buf, ',')
			d.buf = strconv.AppendInt(d.buf, int64(d.nextID()), 10)
			d.buf = append(d.buf, "','"...)
			d.buf = append(d.buf, apiKeyMarker...)
			d.uuid()
			d.buf = append(d.buf, "','"...)
			d.sqlMoment(pastYears)
			d.buf = append(d.buf, "')"...)
		},
	},
}

func openDump(d *draft) {
	d.buf = append(d.buf, dumpOpen...)
	for _, table := range dumpTables {
		d.buf = append(d.buf, table.define...)
	}
}

func closeDump(d *draft, _ int) {
	d.buf = append(d.buf, dumpShut...)
}

// sqlStatement appends one INSERT of the dump into one of its tables, with its tuples.
func (d *draft) sqlStatement() {
	table := d.pickTable()
	d.buf = append(d.buf, table.insert...)
	for left := d.tuples(); left > 0; left-- {
		d.buf = append(d.buf, '(')
		table.row(d)
		d.buf = append(d.buf, ')')
		if left > 1 {
			d.buf = append(d.buf, ',')
		}
	}
	d.buf = append(d.buf, ");\n"...)
}

func (d *draft) pickTable() dumpTable {
	return dumpTables[d.rng.IntN(len(dumpTables))]
}

// tuples returns how many tuples one INSERT holds, in the range the owner decided.
func (d *draft) tuples() int {
	return tuplesAtLeast + d.rng.IntN(tuplesAtMost-tuplesAtLeast+1)
}

// baitDump puts a comment that carries the bait before one statement.
func baitDump(d *draft, record []byte) {
	d.buf = append(d.buf, "-- "...)
	d.buf = append(d.buf, d.bait...)
	d.buf = append(d.buf, '\n')
	d.buf = append(d.buf, record...)
}
