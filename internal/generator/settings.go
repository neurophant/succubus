// SPDX-License-Identifier: MIT

package generator

import (
	"slices"
	"strconv"
	"strings"
)

// envSection is one section of a listing of settings: its title, its settings in their order
// and, for the section that goes on without end, what makes its settings. A listing names a
// setting once and grows to the size asked of it by the diversity of its settings: sections
// enough, and the last one open.
type envSection struct {
	title   string
	entries []envEntry
	maker   func(d *draft) envEntry // makes the next setting of the section that goes on
}

// services are the services of the organization a dump of settings carries, each under a
// section of its own with the settings a service of a deployment has.
var services = []string{
	"orders", "billing", "identity", "search", "notifications", "exports", "audit", "ledger",
	"catalog", "carts", "payments", "shipping", "taxes", "reports", "media", "webhooks",
	"integrations", "admin", "gateway", "worker", "scheduler", "mailer", "indexer", "support",
}

// serviceHost returns the name of the host of a service of the organization: the service, its
// region when it has one, and the domain of the labyrinth.
func serviceHost(service, region string) func(d *draft) {
	return func(d *draft) {
		d.buf = append(d.buf, service...)
		if region != "" {
			d.buf = append(d.buf, '-')
			d.buf = append(d.buf, region...)
		}
		d.buf = append(d.buf, '.')
		d.buf = append(d.buf, d.corporateHost()...)
	}
}

// serviceSection is the section of one service of the organization: its host in every region
// the platform has, its port, its database, its queue, its level of log and its standing on
// TLS.
func serviceSection(service string) envSection {
	name := strings.ToUpper(service)
	entries := []envEntry{
		{name + "_HOST", serviceHost(service, "")},
		{name + "_PORT", func(d *draft) { d.buf = append(d.buf, d.pick(logPorts)...) }},
		{name + "_DB_NAME", func(d *draft) { d.buf = append(d.buf, d.pick(dbNames)...) }},
		{name + "_DB_USER", func(d *draft) { d.buf = append(d.buf, d.pick(dbUsers)...) }},
		{name + "_DB_PASSWORD", func(d *draft) { d.buf = append(d.buf, d.fake.Password()...) }},
		{name + "_QUEUE", func(d *draft) { d.buf = append(d.buf, d.pick(kafkaTopics)...) }},
		{name + "_LOG_LEVEL", func(d *draft) { d.buf = append(d.buf, d.pick(logLevels)...) }},
		{name + "_TLS_ENABLED", func(d *draft) { d.buf = strconv.AppendBool(d.buf, d.coin()) }},
	}
	for _, region := range awsRegions {
		suffix := strings.ToUpper(strings.ReplaceAll(region, "-", "_"))
		entries = append(entries, envEntry{name + "_HOST_" + suffix, serviceHost(service, region)})
	}
	return envSection{title: service, entries: entries}
}

// loggingSection is the section of the levels the packages of the labyrinth's own family of
// log log at: one setting per logger of the family, named after its last part.
func loggingSection(d *draft) envSection {
	entries := make([]envEntry, 0, len(d.loggers))
	for _, logger := range d.loggers {
		entries = append(entries, envEntry{
			"LOGGING_LEVEL_" + strings.ToUpper(logger[strings.LastIndex(logger, ".")+1:]),
			func(d *draft) { d.buf = append(d.buf, d.pick(logLevels)...) },
		})
	}
	return envSection{title: "logging", entries: entries}
}

// flagStanding writes the standing of a feature flag: true or false.
func flagStanding(d *draft) { d.buf = strconv.AppendBool(d.buf, d.coin()) }

// serviceFlag names a feature flag no flag of its service holds yet: the name of the service
// and two English words, in capital letters. The settings a section lists as they stand are
// apart by their names; a flag is drawn again while the document has named it.
func (d *draft) serviceFlag() string {
	for {
		d.name = append(d.name[:0], d.pick(services)...)
		d.name = append(d.name, "_FEATURE_"...)
		d.name = englishWords.appendWord(d.name, d.rng)
		d.name = append(d.name, '_')
		d.name = englishWords.appendWord(d.name, d.rng)
		capitals(d.name)
		if name := string(d.name); !d.flags[name] {
			d.flags[name] = true
			return name
		}
	}
}

// capitals writes the small letters of ASCII of a name as capitals, in place: they stand
// thirty-two places under the capitals. The other characters stand as they are.
func capitals(letters []byte) {
	for i, c := range letters {
		if 'a' <= c && c <= 'z' {
			letters[i] = c - 'a' + 'A'
		}
	}
}

// openFlags returns the section that goes on without end: the feature flags of the services
// of the organization, a flag no service held yet each time.
func openFlags() envSection {
	return envSection{title: "feature flags of the services", maker: func(d *draft) envEntry {
		return envEntry{d.serviceFlag(), flagStanding}
	}}
}

// dumpSections is the programme of a dump of settings: the sections of the platform, then one
// section per service of the organization, the levels of its loggers, and the flags of its
// services, which go on.
func dumpSections(d *draft) []envSection {
	sections := slices.Clone(envSections)
	for _, service := range services {
		sections = append(sections, serviceSection(service))
	}
	return append(sections, loggingSection(d), openFlags())
}

// flatten returns the settings of sections in one list, a section after the other.
func flatten(sections []envSection) []envEntry {
	var entries []envEntry
	for _, section := range sections {
		entries = append(entries, section.entries...)
	}
	return entries
}

// startProgramme puts the sections of a listing of settings in front of the document.
func (d *draft) startProgramme(sections []envSection) {
	d.programme = sections
	d.section = -1
	d.flags = map[string]bool{}
	d.masked = maskedSettings(sections)
}

// nextSetting returns the next record of the listing: the title of a section that begins —
// with no setting — or a setting the section has not written yet: the next of its list, or
// one its maker makes once the list is done.
func (d *draft) nextSetting() (title string, entry envEntry, begins bool) {
	if d.section >= 0 && (d.line < len(d.programme[d.section].entries) || d.programme[d.section].maker != nil) {
		section := d.programme[d.section]
		if d.line < len(section.entries) {
			entry = section.entries[d.order[d.line]]
		} else {
			entry = section.maker(d)
		}
		d.line++
		return "", entry, false
	}
	if d.section == len(d.programme)-1 {
		panic("the listing of settings came to its end before the document was whole")
	}
	d.section++
	d.shuffle(len(d.programme[d.section].entries))
	return d.programme[d.section].title, envEntry{}, true
}
