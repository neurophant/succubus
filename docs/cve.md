# A weakness from the CVE List

A labyrinth stands behind a weakness an agent looks for. The records of the
[CVE List](https://www.cve.org/) say which weaknesses are published now and which products they
concern. A record carries no shape of a request or of an answer — that shape is what a labyrinth
adds, and a model of yours writes it from an instruction that carries the record and the skeleton
of its class. Two commands: `cve` picks the records, `prompt cve` prints the instruction.

```mermaid
flowchart LR
    copy["A local copy of the CVE List,<br>the directory the operator names"] -->|"succubus cve --data <dir>,<br>by a day, by the catalog, by a product, by a weakness"| table["The table of records: the identifier,<br>the day, a product, the weaknesses,<br>whether exploited, the skeleton of the class"]
    catalog["The catalog of known exploited vulnerabilities of CISA,<br>a file the operator names"] -->|"succubus cve --kev <file>"| table
    classes["templates/cwe.yaml:<br>which skeleton imitates a weakness"] --> table
    table -->|"succubus prompt cve --cve <id> --data <dir>"| instruction["The instruction: the record<br>and the skeleton of its class, its slots unfilled"]
    classes --> instruction
    instruction -->|"a model of the operator's"| labyrinth["A labyrinth of that weakness in that product,<br>the identifier of the record in its cve"]
    labyrinth -->|"succubus install"| set["The set"]
```

The source: `internal/cve` for the table and the instruction, `templates/cwe.yaml` for the
table of the classes, the command `install` of [the commands of an
author](architecture.md#the-commands-of-an-author).

## The data is yours and stays on the machine

Succubus fetches nothing. Put two files where you name them:

- **A copy of the CVE List** — clone the repository `CVEProject/cvelistV5`, or unpack one of
  its zip releases. The command reads every record under the directory you name. The repository
  keeps a record under its year, in the leaf that names the number of its identifier without the
  last three digits — CVE-2021-44228 in `44xxx`.
- **The catalog of known exploited vulnerabilities of CISA**,
  [known_exploited_vulnerabilities.json](https://www.cisa.gov/sites/default/files/feeds/known_exploited_vulnerabilities.json) —
  for the column that says whether the weakness is known to be exploited. It is not needed:
  without it the column stands empty.

Neither enters the binary.

**The terms of the two sources.** The CVE List is used under the
[CVE Program Terms of Use](https://www.cve.org/Legal/TermsOfUse): MITRE grants a perpetual,
worldwide, royalty-free license to reproduce and distribute it, on the condition that a copy
carries MITRE's copyright designation and the license, and the information comes as is. The
table and the instruction print the designation and the license under what they take from the
List. The catalog of CISA is under
[CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/): it may be used in any legal
manner, which does not authorize the use of the CISA logo or the seal of DHS.

## Pick the records: `succubus cve`

```bash
# the newest twenty records of the copy, with the skeleton that imitates each weakness
succubus cve --data cvelistV5 --kev known_exploited_vulnerabilities.json --limit 20
# the SQL injection known to be exploited, published since a day
succubus cve --data cvelistV5 --kev known_exploited_vulnerabilities.json \
    --kev-only --cwe CWE-89 --since 2025-01-01
# the records of a product or a vendor, without regard to case
succubus cve --data cvelistV5 --kev known_exploited_vulnerabilities.json --product log4j
```

The table prints the identifier, the day of publication, a product — the count beside it says
how many more the record names — the weaknesses as the dictionary names them, whether the
catalog knows the record to be exploited, and the skeleton of the binary that imitates its
weakness, or a dash when none does. The first published comes last. `--limit` is yours to
state: without it every record that passes is printed. A record the copy holds that cannot be
read stands in no selection: under the table the command says how many there are and names the
first.

```text
CVE		PUBLISHED	PRODUCT				CWE				KEV	SKELETON
CVE-2025-33128	2026-06-22	Engineering Workflow Management	CWE-79				-	xss-search
CVE-2024-27088	2024-02-26	es5-ext				CWE-400, CWE-1333		-	-
CVE-2021-44228	2021-12-10	Apache Log4j2			CWE-502, CWE-400, CWE-20	yes	-
The CVE List: Copyright © 1999-2026, The MITRE Corporation. Used under the CVE Program Terms of Use, https://www.cve.org/Legal/TermsOfUse
```

The command keeps no index: every record of the copy is read on each run, and a larger copy
takes longer in proportion to its count — a copy of 1,247 records in about a tenth of a second,
the whole List in from 44 to 56 seconds: [docs/performance.md](performance.md#a-copy-of-the-cve-list).

## The instruction: `succubus prompt cve`

```bash
succubus prompt cve --cve CVE-2025-33128 --data cvelistV5 > instruction.md
# give instruction.md to a model of yours and save what it answers as labyrinth.yaml
succubus install labyrinth.yaml --scenarios scenarios
```

The instruction carries the record and the skeleton of its class, and asks the model to write a
labyrinth of that weakness in that product, with the identifier of the record written into `cve`
of the labyrinth — `cve: [CVE-2025-33128]`. What the model does: it reads and writes. What the
product does: it reads the files you name, prints the instruction, and checks what comes back —
`install` copies a labyrinth only when the set loads. The format, the rules of the synthetic data
and what holds an agent: [docs/scenario-schema.md](scenario-schema.md) and
[the instructions and their parts](../prompts/).

Measured on a directory of three records of the List taken from the repository of the CVE
Program — one by each of three years — and the catalog of CISA of 1,867 entries: `cve` printed
the table above with the code 0, the selection by the catalog alone with a weakness and a day
printed the head alone, and `prompt cve` wrote an instruction of 410 lines with the code 0.
