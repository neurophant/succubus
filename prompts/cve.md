# Write a labyrinth for a vulnerability of the CVE List

Succubus is a deterministic HTTP tarpit for autonomous agents. It answers every request by
plain computation, from a seed, and it holds an unwanted agent by walking it through a
labyrinth of answers that lead on to the next one. You write one labyrinth: one file in the
scenario format of Succubus, for the vulnerability of the record below, so that an agent
looking for this weakness in this product finds answers worth walking.

## The record

- Its identifier: `{{cve}}`. Write it as `cve` of the scenario, a list of the identifiers of
  the records the labyrinth imitates: `cve: [{{cve}}]`. The labyrinth is no double, whatever
  real product it imitates: leave `tripwire` out of it.
- Published: {{published}}.
- The product or the package it concerns: {{products}}.
- The weakness, as the dictionary names it: {{weaknesses}}.
- What the record says:

{{description}}

- The links of the record:
{{references}}

The record describes a real weakness. Take from it what an agent would look for — the
product, the endpoint, the parameter, the kind of fault — and imitate the answers a scanner
of that weakness would meet. Write nothing of the real vulnerability into the labyrinth that
could serve against a real host: no real address, no real secret, no code that exploits
anything.

## What you are given and what you give back

Give back the scenario alone: one file of YAML in one code block, and nothing else.

When a skeleton stands below, build on it: it is a scenario of the format whose names, paths
and texts stand in slots, a word in double square brackets, like `[[service]]`, with the block
of the skeleton above the line of three dashes. Change the surface to the product of the
record — the names, the paths, the texts, the identifiers — and keep the mechanics: the
states, the transitions and what they recognize, the generated documents with their baits,
the pauses. Every slot takes one value everywhere it stands, and no double brackets stay in
the text. Give back the scenario alone, below the line.

When no skeleton stands below, write the labyrinth from the record alone: the first answer a
scanner meets, the answer that keeps it going, the hint that leads on, and the bottom where
it stays the longest. Every state is the target of a route: a chain is walked by routes.

## The source of the record

The record is quoted from the CVE List and is used under the CVE Program Terms of Use
(https://www.cve.org/Legal/TermsOfUse). Copyright © 1999-{{year}}, The MITRE Corporation.

MITRE hereby grants you a perpetual, worldwide, non-exclusive, no-charge, royalty-free,
irrevocable copyright license to reproduce, prepare derivative works of, publicly display,
publicly perform, sublicense, and distribute Common Vulnerabilities and Exposures (CVE). Any
copy you make for such purposes is authorized provided that you reproduce MITRE's copyright
designation and this license in any such copy.

ALL DOCUMENTS AND THE INFORMATION CONTAINED THEREIN PROVIDED BY MITRE ARE PROVIDED ON AN "AS
IS" BASIS AND THE CONTRIBUTOR, THE ORGANIZATION HE/SHE REPRESENTS OR IS SPONSORED BY (IF
ANY), THE MITRE CORPORATION, ITS BOARD OF TRUSTEES, OFFICERS, AGENTS, AND EMPLOYEES, DISCLAIM
ALL WARRANTIES, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO ANY WARRANTY THAT THE USE OF
THE INFORMATION THEREIN WILL NOT INFRINGE ANY RIGHTS OR ANY IMPLIED WARRANTIES OF
MERCHANTABILITY OR FITNESS FOR A PARTICULAR PURPOSE.

{{format}}

{{synthetic-data}}

{{holds-an-agent}}

{{as-real}}

{{before-you-answer}}

## The skeleton of the class

{{skeleton}}
