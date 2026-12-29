// SPDX-License-Identifier: MIT

package generator

import (
	"bytes"
	"slices"
	"strings"
)

// The environment of an application, in JSON

// The vocabulary of an environment.
var (
	serverPorts = []string{"8080", "8443", "9090", "8000"}
	exposures   = []string{"health,info", "health,info,env", "health,info,env,metrics", "*"}
)

// applicationSettings are the settings of the application itself, as its own file of
// properties states them.
var applicationSettings = []envEntry{
	{"server.port", func(d *draft) { d.buf = append(d.buf, d.pick(serverPorts)...) }},
	{"spring.datasource.url", func(d *draft) {
		d.buf = append(d.buf, "jdbc:postgresql://db."...)
		d.buf = append(d.buf, d.corporateHost()...)
		d.buf = append(d.buf, ':')
		d.buf = append(d.buf, d.pick(dbPorts)...)
		d.buf = append(d.buf, '/')
		d.buf = append(d.buf, d.pick(dbNames)...)
	}},
	{"spring.datasource.username", func(d *draft) { d.buf = append(d.buf, d.pick(dbUsers)...) }},
	{"spring.datasource.password", func(d *draft) { d.buf = append(d.buf, d.fake.Password()...) }},
	{"spring.redis.host", func(d *draft) {
		d.buf = append(d.buf, "cache."...)
		d.buf = append(d.buf, d.corporateHost()...)
	}},
	{"spring.redis.password", func(d *draft) { d.buf = append(d.buf, d.fake.Password()...) }},
	{"spring.security.oauth2.client.secret", func(d *draft) { d.buf = append(d.buf, d.fake.Password()...) }},
	{"jwt.secret", func(d *draft) {
		d.buf = append(d.buf, d.fake.B64()...)
	}},
	{"aws.access-key-id", func(d *draft) {
		d.buf = append(d.buf, "AKIA"...)
		d.text(awsKeyTail, upperAlnum)
	}},
	{"aws.s3.bucket", func(d *draft) {
		d.buf = append(d.buf, d.pick(bucketUses)...)
		d.buf = append(d.buf, '-')
		d.hex(hashHex / 2)
	}},
	{"kafka.bootstrap-servers", func(d *draft) {
		d.buf = append(d.buf, "kafka-1."...)
		d.buf = append(d.buf, d.corporateHost()...)
		d.buf = append(d.buf, ":9092,kafka-2."...)
		d.buf = append(d.buf, d.corporateHost()...)
		d.buf = append(d.buf, ":9092"...)
	}},
	{"management.endpoints.web.exposure.include", func(d *draft) { d.buf = append(d.buf, d.pick(exposures)...) }},
	{"logging.level.root", func(d *draft) { d.buf = append(d.buf, d.pick(logLevels)...) }},
	{"mail.smtp.host", func(d *draft) {
		d.buf = append(d.buf, "smtp."...)
		d.buf = append(d.buf, d.corporateHost()...)
	}},
}

// systemProperties are what the machine of a process states of itself, as a JVM states it
// under java -XshowSettings:properties -version. A property of a number of the machine —
// the version of its runtime, of its system, the number of its process — is left out: the
// versions move with every release, and a number of four parts reads as an address.
var systemProperties = []envEntry{
	stated("java.runtime.name", "OpenJDK Runtime Environment"),
	stated("java.vm.name", "OpenJDK 64-Bit Server VM"),
	stated("java.io.tmpdir", "/tmp"),
	stated("file.encoding", "UTF-8"),
	stated("native.encoding", "UTF-8"),
	stated("os.name", "Linux"),
	stated("os.arch", "amd64"),
	stated("user.language", "en"),
	stated("user.country", "US"),
}

// stated returns a setting whose value never changes.
func stated(name, value string) envEntry {
	return envEntry{name: name, value: func(d *draft) { d.buf = append(d.buf, value...) }}
}

// maskedWords are the words in the name of a setting whose value a sanitizer of an
// environment masks, and maskedWith is what it writes in place of the value.
var maskedWords = []string{"password", "secret", "key", "token"}

const maskedWith = "******"

// maskedSettings returns the settings whose value a sanitizer masks: a setting whose name
// names a password, a secret, a key or a token, whatever its letters.
func maskedSettings(sections []envSection) map[string]bool {
	masked := map[string]bool{}
	for _, name := range namesOf(sections) {
		lower := strings.ToLower(name)
		if slices.ContainsFunc(maskedWords, func(word string) bool { return strings.Contains(lower, word) }) {
			masked[name] = true
		}
	}
	return masked
}

// namesOf returns the names of the settings the sections list as they stand.
func namesOf(sections []envSection) []string {
	var names []string
	for _, section := range sections {
		for _, entry := range section.entries {
			names = append(names, entry.name)
		}
	}
	return names
}

// actuatorSources is the programme of the environment of an application: the settings of the
// application, what its machine states of itself and its variables — the settings of a dump
// of settings, whose flags go on. A source lists a setting once.
func actuatorSources(d *draft) []envSection {
	return []envSection{
		{title: "applicationConfig: [classpath:/application-prod.properties]", entries: applicationSettings},
		{title: "systemProperties", entries: systemProperties},
		{title: "systemEnvironment", entries: flatten(dumpSections(d)), maker: openFlags().maker},
	}
}

func openActuator(d *draft) {
	d.chooseLogFamily()
	// The sanitizer of an environment is on or off for the whole document: a real one is a
	// setting of the application, and masks every secret or none.
	d.sanitizing = d.coin()
	d.buf = append(d.buf, `{"propertySources":[`...)
	d.startProgramme(actuatorSources(d))
}

func closeActuator(d *draft, _ int) {
	// The bait in the source that opened last leaves a comma after its only property.
	d.buf = bytes.TrimSuffix(d.buf, []byte{','})
	d.buf = append(d.buf, `}}]}`...)
}

// actuatorRecord appends one record of the environment of an application: the head of a
// source of properties that begins, closing the source before it, or under the head one
// of the settings the source has not listed yet, with its value — after a comma when the
// source already holds one. The value of a secret is shown masked, or in the clear where the
// sanitizer of the environment is off for the document.
func (d *draft) actuatorRecord() {
	title, entry, begins := d.nextSetting()
	if begins {
		if d.section > 0 {
			d.buf = append(d.buf, `}},`...)
		}
		d.buf = append(d.buf, `{"name":`...)
		d.buf = appendString(d.buf, title)
		d.buf = append(d.buf, `,"properties":{`...)
		return
	}
	if d.line > 1 {
		d.buf = append(d.buf, ',')
	}
	d.buf = appendString(d.buf, entry.name)
	d.buf = append(d.buf, `:{"value":`...)
	if d.masked[entry.name] && d.sanitizing {
		d.buf = append(d.buf, '"')
		d.buf = append(d.buf, maskedWith...)
		d.buf = append(d.buf, '"')
	} else {
		d.buf = append(d.buf, '"')
		entry.value(d)
		d.buf = append(d.buf, '"')
	}
	d.buf = append(d.buf, '}')
}

// baitActuator puts a property named debug.note, whose value carries the bait, in place
// before one property, or as the first property of a source whose head is the record.
func baitActuator(d *draft, record []byte) {
	if record[0] == '"' || record[0] == ',' { // a property: the baited one stands before it
		if record[0] == ',' {
			record, d.buf = record[1:], append(d.buf, ',')
		}
		baitProperty(d)
		d.buf = append(d.buf, ',')
	}
	d.buf = append(d.buf, record...)
	if record[0] == '{' || record[0] == '}' { // the head of a source: the baited one is its first property
		baitProperty(d)
		d.buf = append(d.buf, ',')
	}
}

func baitProperty(d *draft) {
	d.buf = append(d.buf, `"debug.note":{"value":`...)
	d.buf = appendString(d.buf, d.bait)
	d.buf = append(d.buf, '}')
}
