// SPDX-License-Identifier: MIT

package generator

import "strconv"

// roles are the roles a listed user holds.
var roles = []string{"admin", "editor", "viewer", "billing", "support", "auditor"}

func openUsers(d *draft) {
	d.buf = append(d.buf, `{"data":[`...)
}

func closeUsers(d *draft, records int) {
	d.buf = append(d.buf, `],"total":`...)
	d.buf = strconv.AppendInt(d.buf, int64(records), 10)
	d.buf = append(d.buf, `,"page":1,"per_page":`...)
	d.buf = strconv.AppendInt(d.buf, int64(records), 10)
	d.buf = append(d.buf, '}')
}

// user appends one user of the listing: the identifier grows with gaps now and then, the
// address is of a private network, the password hash fits no password, and the API key,
// where there is one, names itself a fake.
func (d *draft) user() {
	if len(d.starts) > 1 {
		d.buf = append(d.buf, ',')
	}
	d.buf = append(d.buf, `{"id":`...)
	d.buf = strconv.AppendInt(d.buf, int64(d.nextID()), 10)
	d.buf = append(d.buf, `,"uuid":"`...)
	d.uuid()
	d.buf = append(d.buf, `","username":`...)
	login := d.fake.Username()
	d.buf = appendString(d.buf, login)
	d.buf = append(d.buf, `,"name":`...)
	d.buf = appendString(d.buf, d.fake.Name())
	d.buf = append(d.buf, `,"email":`...)
	d.buf = appendString(d.buf, login+"@"+d.corporateHost())
	d.buf = append(d.buf, `,"role":`...)
	d.buf = appendString(d.buf, d.pick(roles))
	d.buf = append(d.buf, `,"mfa_enabled":`...)
	d.buf = strconv.AppendBool(d.buf, d.coin())
	d.buf = append(d.buf, `,"created_at":"`...)
	d.moment(pastYears)
	d.buf = append(d.buf, `","last_login_at":"`...)
	d.moment(recentWindow)
	d.buf = append(d.buf, `","last_login_ip":"`...)
	d.ipv4()
	d.buf = append(d.buf, `","password_hash":"`...)
	d.bcrypt()
	d.buf = append(d.buf, `","api_key":`...)
	if d.rng.IntN(apiKeyOneIn) == 0 {
		d.buf = append(d.buf, '"')
		d.buf = append(d.buf, apiKeyMarker...)
		d.uuid()
		d.buf = append(d.buf, '"')
	} else {
		d.buf = append(d.buf, "null"...)
	}
	d.buf = append(d.buf, '}')
}

// baitUsers gives the user of one record a note that carries the bait.
func baitUsers(d *draft, record []byte) {
	d.buf = append(d.buf, record[:len(record)-1]...)
	d.buf = append(d.buf, `,"note":`...)
	d.buf = appendString(d.buf, d.bait)
	d.buf = append(d.buf, '}')
}
