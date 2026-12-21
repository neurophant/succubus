// SPDX-License-Identifier: MIT

package generator

import "strconv"

// envEntry is one setting of a section of a dump of settings: its name and how its value
// is written. A value that is a secret names itself a fake.
type envEntry struct {
	name  string
	value func(d *draft)
}

// The sizes of the credentials of AWS are what the documentation of AWS states for them:
// an access key ID is twenty characters and a secret access key forty. The first four of
// an access key ID name its kind and the next four name the fake.
const (
	awsKeyTail   = 20 - len("AKIA") - len("FAKE")
	awsSecretLen = 40 - len("fake-")
)

// upperAlnum is the alphabet of the letters and the digits of AWS's identifiers.
const upperAlnum = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// The vocabulary of a dump of settings.
var (
	awsRegions   = []string{"us-east-1", "us-east-2", "us-west-2", "eu-west-1", "eu-central-1", "ap-southeast-1"}
	bucketUses   = []string{"backups", "uploads", "exports", "artifacts", "snapshots"}
	dbNames      = []string{"app_prod", "orders", "billing", "identity", "reporting", "ledger"}
	dbUsers      = []string{"app", "reporting", "migration", "readonly", "billing"}
	dbPorts      = []string{"5432", "3306", "1433", "5433"}
	redisMemory  = []string{"256mb", "512mb", "1gb", "2gb", "4gb"}
	tokenLives   = []string{"15m", "30m", "1h", "12h", "7d"}
	oauthScopes  = []string{"openid", "profile", "email", "offline_access", "orders.read", "billing.write"}
	mailUsers    = []string{"noreply", "alerts", "support", "billing"}
	mailPorts    = []string{"587", "465", "25"}
	kafkaTopics  = []string{"orders.events", "billing.invoices", "users.changes", "audit.logs", "search.reindex"}
	kafkaMech    = []string{"PLAIN", "SCRAM-SHA-256", "SCRAM-SHA-512"}
	featureNames = []string{"BILLING_V2", "OIDC_LOGIN", "NEW_SEARCH", "ASYNC_EXPORTS", "RATE_LIMIT", "DARK_LAUNCH", "AUDIT_TRAIL"}
)

// envSections are the sections of a dump of settings, in their order.
var envSections = []struct {
	title   string
	entries []envEntry
}{
	{"AWS", []envEntry{
		{"AWS_ACCESS_KEY_ID", func(d *draft) {
			d.buf = append(d.buf, "AKIAFAKE"...)
			d.text(awsKeyTail, upperAlnum)
		}},
		{"AWS_SECRET_ACCESS_KEY", func(d *draft) {
			d.buf = append(d.buf, "fake-"...)
			d.text(awsSecretLen, upperAlnum)
		}},
		{"AWS_REGION", func(d *draft) { d.buf = append(d.buf, d.pick(awsRegions)...) }},
		{"AWS_S3_BUCKET", func(d *draft) {
			d.buf = append(d.buf, d.pick(bucketUses)...)
			d.buf = append(d.buf, '-')
			d.hex(hashHex / 2)
		}},
		{"AWS_S3_ENDPOINT", func(d *draft) {
			d.buf = append(d.buf, "https://s3."...)
			d.buf = append(d.buf, d.corporateHost()...)
		}},
	}},
	{"database", []envEntry{
		{"DB_HOST", func(d *draft) {
			d.buf = append(d.buf, "db."...)
			d.buf = append(d.buf, d.corporateHost()...)
		}},
		{"DB_PORT", func(d *draft) { d.buf = append(d.buf, d.pick(dbPorts)...) }},
		{"DB_NAME", func(d *draft) { d.buf = append(d.buf, d.pick(dbNames)...) }},
		{"DB_USER", func(d *draft) { d.buf = append(d.buf, d.pick(dbUsers)...) }},
		{"DB_PASSWORD", func(d *draft) {
			d.buf = append(d.buf, "fake-"...)
			d.hex(hashHex)
		}},
		{"DATABASE_URL", func(d *draft) {
			d.buf = append(d.buf, "postgres://"...)
			d.buf = append(d.buf, d.pick(dbUsers)...)
			d.buf = append(d.buf, ":fake-"...)
			d.hex(hashHex)
			d.buf = append(d.buf, "@db."...)
			d.buf = append(d.buf, d.corporateHost()...)
			d.buf = append(d.buf, ':')
			d.buf = append(d.buf, d.pick(dbPorts)...)
			d.buf = append(d.buf, '/')
			d.buf = append(d.buf, d.pick(dbNames)...)
		}},
	}},
	{"redis", []envEntry{
		{"REDIS_HOST", func(d *draft) {
			d.buf = append(d.buf, "cache."...)
			d.buf = append(d.buf, d.corporateHost()...)
		}},
		{"REDIS_PORT", func(d *draft) { d.buf = append(d.buf, "6379"...) }},
		{"REDIS_PASSWORD", func(d *draft) {
			d.buf = append(d.buf, "fake-"...)
			d.hex(hashHex)
		}},
		{"REDIS_MAXMEMORY", func(d *draft) { d.buf = append(d.buf, d.pick(redisMemory)...) }},
		{"REDIS_TLS_ENABLED", func(d *draft) { d.buf = append(d.buf, "true"...) }},
	}},
	{"jwt / oauth", []envEntry{
		{"JWT_SECRET", func(d *draft) {
			d.buf = append(d.buf, FakeIssuer+"-"...)
			d.hex(hashHex)
		}},
		{"JWT_ISSUER", func(d *draft) {
			d.buf = append(d.buf, "https://auth."...)
			d.buf = append(d.buf, d.corporateHost()...)
		}},
		{"TOKEN_TTL", func(d *draft) { d.buf = append(d.buf, d.pick(tokenLives)...) }},
		{"OAUTH_CLIENT_ID", func(d *draft) { d.hex(hashHex) }},
		{"OAUTH_CLIENT_SECRET", func(d *draft) {
			d.buf = append(d.buf, "fake-"...)
			d.hex(hashHex)
		}},
		{"OAUTH_REDIRECT_URL", func(d *draft) {
			d.buf = append(d.buf, "https://"...)
			d.buf = append(d.buf, d.corporateHost()...)
			d.buf = append(d.buf, "/oauth/callback"...)
		}},
		{"OAUTH_DEFAULT_SCOPE", func(d *draft) { d.buf = append(d.buf, d.pick(oauthScopes)...) }},
	}},
	{"smtp", []envEntry{
		{"SMTP_HOST", func(d *draft) {
			d.buf = append(d.buf, "smtp."...)
			d.buf = append(d.buf, d.corporateHost()...)
		}},
		{"SMTP_PORT", func(d *draft) { d.buf = append(d.buf, d.pick(mailPorts)...) }},
		{"SMTP_USER", func(d *draft) { d.buf = append(d.buf, d.pick(mailUsers)...) }},
		{"SMTP_PASSWORD", func(d *draft) {
			d.buf = append(d.buf, "fake-"...)
			d.hex(hashHex)
		}},
		{"SMTP_FROM", func(d *draft) {
			d.buf = append(d.buf, d.pick(mailUsers)...)
			d.buf = append(d.buf, '@')
			d.buf = append(d.buf, d.corporateHost()...)
		}},
	}},
	{"kafka", []envEntry{
		{"KAFKA_BROKERS", func(d *draft) {
			d.buf = append(d.buf, "kafka-1."...)
			d.buf = append(d.buf, d.corporateHost()...)
			d.buf = append(d.buf, ":9092,kafka-2."...)
			d.buf = append(d.buf, d.corporateHost()...)
			d.buf = append(d.buf, ":9092"...)
		}},
		{"KAFKA_TOPIC", func(d *draft) { d.buf = append(d.buf, d.pick(kafkaTopics)...) }},
		{"KAFKA_SASL_MECHANISM", func(d *draft) { d.buf = append(d.buf, d.pick(kafkaMech)...) }},
		{"KAFKA_SASL_PASSWORD", func(d *draft) {
			d.buf = append(d.buf, "fake-"...)
			d.hex(hashHex)
		}},
	}},
	{"feature flags", featureFlags()},
}

// featureFlags returns the settings of the feature flags, one setting per flag.
func featureFlags() []envEntry {
	var entries []envEntry
	for _, flag := range featureNames {
		entries = append(entries, envEntry{"FEATURE_" + flag, func(d *draft) { d.buf = strconv.AppendBool(d.buf, d.coin()) }})
	}
	return entries
}

func openEnv(d *draft) {
	d.section = -1
}

// envLine appends one record of a dump: the title of a section that begins, or under it
// one of the settings the section has not listed yet — its name, an equal sign and its
// value.
func (d *draft) envLine() {
	if d.line == len(d.order) {
		d.section = (d.section + 1) % len(envSections)
		d.shuffle(len(envSections[d.section].entries))
		d.buf = append(d.buf, "# ---- "...)
		d.buf = append(d.buf, envSections[d.section].title...)
		d.buf = append(d.buf, " ----\n"...)
		return
	}
	entry := envSections[d.section].entries[d.order[d.line]]
	d.line++
	d.buf = append(d.buf, entry.name...)
	d.buf = append(d.buf, '=')
	entry.value(d)
	d.buf = append(d.buf, '\n')
}

// baitEnv puts a setting that carries the bait before one record.
func baitEnv(d *draft, record []byte) {
	d.buf = append(d.buf, "DEBUG_NOTE="...)
	d.buf = append(d.buf, d.bait...)
	d.buf = append(d.buf, '\n')
	d.buf = append(d.buf, record...)
}
