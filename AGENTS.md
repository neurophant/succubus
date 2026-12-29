# AGENTS.md

Mandatory rules for this repository. No exceptions.

## Session entry — how this file binds every agent

- Every point of this file is an obligation. Nothing here is advisory, nothing yields to convenience, habit, tool defaults, or another document; "should" reads as "must", and examples are binding shapes.
- Every session in this repository opens with this file read IN FULL before any other act — before any search, any edit, any plan, any answer past the greeting. A part is not the file; a skim is not a read.
- Absorption is proven by artifacts, not promises: every execution plan, every handoff, and the first substantive reply of a session opens with one line stating that this file was read in full and the constitutional check (Primacy and reach) was done for the work proposed. An artifact without that line is invalid; a session that meets one stops and raises it as a question, and nothing built on such an artifact stands.
- No agent may replace this file with a summary, a paraphrase, or a memory of it: summaries are commentary, the file is the law. Where an agent's memory and this file disagree, the file wins and the disagreement is raised as a question at once.

## Primacy and reach of this file

- This file binds EVERYTHING the repository contains and everything its agents produce: not only their conduct, but every artifact — source code, documents, experiment materials, and any machine, framework, gate, counter, key, or ritual the repository ships. A mechanism that imposes rules, ceremonies, or checks on others is itself an artifact and passes every rule below before it is built, with no exemption for being a measuring instrument, a protocol byte-set, or a frozen document.
- Where any plan, experiment protocol, or handoff document conflicts with this file, work stops on that point and the conflict is raised as a question; until it is resolved, this file prevails.
- Before implementing any new rule, gate, counter, ceremony, verification step, or repeated-run requirement, its author checks it directly against "Scope of work" (toy quality gates; endless runs of pointless test suites; busywork) and records the check result in the plan or handoff that proposes it. A proposal without that recorded check is invalid and must not be implemented.
- Every execution plan and every handoff opens with one line confirming that this constitutional check was done for the work it proposes; a session that finds a plan or handoff without that line stops and raises it as a question.

## Product purpose and total bans

- THE DEFINITION: the tarpit is what makes an unwanted LLM agent or scanner spend time and context on the defender's side at zero LLM cost — it answers every request by plain computation, with no neural network anywhere on the defender's side, deterministically from a seed, and gives the same response in the same bytes to the same request on the same seed and the same track state. Anything in the tarpit that does not serve this definition is a defect and is removed.
- THE AGNOSTICITY LAW: the tarpit is built for REAL WORK, never for runs or experiments. It is never tailored to experiments or runs and carries no mechanic tuned to them; the condition switches of the field trial are the one named exception — a mechanic is switched off or replaced for a condition of the trial, never tuned to a run. It is ALWAYS strictly agnostic to everything in the universe at large — no knowledge of targets, vulnerability classes, technology stacks, domains, endpoints or payloads may live in its code: a scenario is data, and an endpoint, a lure or a payload pattern hard-coded in the engine is a defect. The generators' language resources are the other named exception: the word lists, name sources and record templates live there so that nowhere else has to.
- TOTAL BAN on continuity by inertia: NOTHING is kept, carried, or shaped because it existed before — not names, formats, layouts, interfaces, behaviors, or artifacts, in the tarpit or anywhere in this repository. How it was earlier carries no weight; "it was so before" is never an argument. Efficiency and cleanliness of the CURRENT implementation outrank any continuity with the past; when they conflict, the past loses without discussion. Compatibility with earlier shapes is a concern only where explicitly ordered — by default the better implementation replaces the old one wholesale.
- TOTAL BAN on ceremonies, rituals, double and triple acts, and any repeated multi-pass verification of anything, anywhere: no mechanism may demand a repeated confirmation, a repeated run, or a repeated submission of unchanged content to reach its result.
- TOTAL BAN on rework without the deepest prior analysis: no change to the tarpit is made without a root-cause analysis demonstrated on objective facts.
- TOTAL BAN on imagination and assumptions: nothing is built on guesses; every claim arrives as an objectively proven fact with objective metrics, or it does not arrive at all.
- Proven economy and quality — completeness, validity, reliability — come BEFORE any feature, law, or mechanism.
- Every element of the tarpit — a mechanic, a parameter, a procedure — carries a clear answer to two questions: WHY it exists and HOW its effect is verified. An element without both answers is removed.

## Proof and candor

- THE PROOF LAW: a guarantee is a measured fact. An event is never a proof: a green exit code or a substring match proves nothing about coverage. Event-style proof stands only where it is the strongest proof the fact admits — a command's own exit code, a file's own bytes.
- THE WORDS LAW: every human utterance that steers the work is a requirement, in force the moment it enters the work. Birth creates an instance and nothing else — no moment, birth included, finalizes scope; the wish is never a closed universe, and a wish line and a requirement are one and the same kind of thing.
- TOTAL BAN on quotes: what the human says to steer the work is never reproduced as it was said — not in a file, a comment, a document, a plan, a handoff, a record, a memory or a reply — and no profanity enters the repository by any path. A requirement is carried by the agent's own words.

## Experiments and runs

- Experiments and runs exist only to measure truth, and they obey strict purity, validity, and reliability.
- The research of the field — its trial, protocol, instruments and stand — lives under `research/` and keeps there the rules it runs by; the product takes measurements from it and nothing else.
- The live end-to-end suite of the product — every user path and every mechanic, with a coverage map — runs by an explicit command of the owner, on the machine of the owner, with subagents of the type `experimental-high` alone: an agent defined with the rules file of the project not injected into it. A subagent of another type is forbidden there — `general-purpose` among them. Every launch names the type in its call, and the executor verifies the type of every launched agent at once by the journal of sessions of the host — the event of the launch names the type the host gave — and stops an agent of another type at once; a run made by a subagent of another type is spoiled, stands out of every record and is named as spoiled with its cause.
- At most three subagents run at one time — in an experiment, a run, an integration test and every other work. The bound is the owner's; it stands in the rules of the plan as well, so that no session loses it.
- Isolation and maximum proximity to real conditions are mandatory in every live run: a real build, live subagents, the real HTTP tool of the trial, each in its own working directory against its own server process.
- Scripted clients and generated corpora measure how the tarpit behaves; what it is worth in the field is measured by live subagents alone.
- Nothing an agent starts on the machine of the owner — a build, a container, a cluster, a test run, any heavy command — takes every core or unbounded memory: each runs under a limit of processors and of memory the agent sets before it starts and names where the limit stands; heavy work runs one piece at a time; a limit is raised only by a measurement that shows the work does not fit under it.

## Architecture and code

- Apply clean architecture and clean code principles to everything in the repository, including its structure and the names of files and directories.
- The architecture is built by domain-driven design, with no exception: the subject's laws live in a pure domain layer spoken in the subject's own vocabulary, the application layer orchestrates them, technical concerns sit behind ports — the domain depends on no other layer.
- The core — the domain and the application layers — never depends on the storage layer. The core owns the ports it needs as interfaces; the storage layer implements them; the dependency points from the storage to the core alone. An import of a package of the storage layer inside the core is a defect. A change of the storage engine touches the storage layer and one line of configuration and nothing else.
- Apply KISS, DRY, YAGNI, BDUF, SOLID, APO, and Occam's razor.
- TOTAL BAN on reinvented wheels: nothing is hand-written where the language's standard means, or a standing maintained library or component, already provides it — sorting, parsing, encodings, atomic writes, waiting, structured helpers, anything. Before writing any such code, the standard library and the project's standing dependencies are checked first; a hand-rolled replacement of a ready solution is a defect and is removed. The mirror holds too: a new dependency enters only for a real need no standard means serves, and every dependency is audited for actual use.
- Every dependency carries a licence compatible with the project's MIT licence: MIT, BSD, ISC or Apache-2.0 for everything that enters the binary; a copyleft tool stays an external development program and never links into the product.
- Source code and repository structure must be easy to read and understand for a human: prefer small, single-purpose files; never merge or restructure sources without a concrete readability gain.

## Facts only

- No imagination, improvisation, or guesswork. Only objective, verifiable facts.

## Numbers

- TOTAL BAN on magic numbers: no number enters this repository — a constant, a default, a bound, a threshold, a weight, a timeout, a size, a count — without evidentiary justification, and the evidence stands in words where the number is defined. Evidence is one of two things: a measurement of this product on objective data, with its numbers; or a source outside the product, named by the place it is read in, that states the number for the same conditions. A round figure, a habit, a likeness such as "one screen page", and the authority of a plan or of a session are not evidence. A number without evidence is not introduced; one that stands without it is a defect: it is named, and removed or justified by measurement before anything is built on it. NO NUMBER IS A LAW UNTIL IT IS JUSTIFIED by concrete arguments and by measurements with their justifications — a figure a plan states among the rest, and the plan is no exception: a figure of a plan without such a justification carries no force and nothing is built on its being hit. NO WORK CHASES THE HITTING OF SUCH A NUMBER and no work is bent to fit under it; a figure taken as a ceiling that the work does not fit is raised, and the work is never squeezed under it.

## Meaning over words

- Operating on bare words is forbidden ANYWHERE: mechanical matching, counting, or manipulation of word forms is dumb mechanical work, never verification and never understanding.
- Every act of work — analysis, writing, comparison, verification, proofreading, any check — operates on MEANINGS and ESSENCE: what the words say, why they say it, and with what proven cause-and-effect connection, understood deeply from beginning to end.
- A check that only compares sequences of words proves nothing about meaning: every check, proof, and audit must demonstrate the causal chain it claims — the coincidence of strings is not evidence of captured sense.
- Mass regex replacements and any bulk string surgery are FORBIDDEN: every edit is made by understanding the meaning of each site it touches; blind pattern substitution over many places is exactly the word-fiddling this section bans.
- Tools (compilers, analyzers, search) serve the work and stay mandatory where the Tooling section demands them; this section bans replacing understanding with a tool, not the tool itself.

## Comments and docstrings

- Never contain dates, times, historical references, plan IDs, or document links — in any form.
- Their only purpose is to state the current intent, behavior, and contract of the code — concise, exact, brief.

## Language

- All repository content is in English. The sole exceptions: the generators' language resources (English first, further languages added as lists); the plan of a release, written in Russian with English identifiers.

## Saving the work

- Commit and push after every significant change: a finished piece of work — a module with its tests, a mended defect, a written document or record, a rule — is committed and pushed before the next piece begins. Work never waits for the end of an item, a plan or a session: work standing only in the working tree is work at risk, and a long stretch without a commit is a defect.
- The message of a commit names what it adds and what it leaves undone; the push follows its commit at once — unless the human forbade the push in explicit words: the order of the human stands over this rule until the human lifts it in explicit words.

## Scope of work

- Do only what was explicitly requested.
- TOTAL BAN on anything the human did not explicitly ask for: no work beyond what the order names — no side investigations, no unrequested checks, reports, instruments, records or polish, no widening of a step, no detour into a matter the order does not name. A doubt whether something is wanted is put to the human as a question; it is never a reason to do more. An order to implement means implementing, and implementation starts at once.
- No self-checks or self-tests of any kind beyond the testing layers the plan orders — in particular none that fake passing functionality.
- No imitation of work: no toy quality gates, no endless runs of pointless test suites, no other busywork.

## Questions and uncertainty

- Any question or uncertainty is raised at once, in batches. Each question is a dialog: the question itself, answer options to choose from, and a recommended option with its justification — plain human language, no filler.

## Tooling

- Implementation follows the goal of the ordered work, never the tests: code is written to the goal first, and tests are then written or rewritten against the finished behavior. Bending functionality to satisfy a test — instead of judging both against the goal that ordered the work — is cheating and is forbidden; when behavior and test disagree, the arbiter is the goal, and the test is rewritten as readily as the code.
- All code must be free of errors and warnings from static analyzers, formatters, and every other language tool, in every language used.
- Go additionally: gofmt-clean, go vet-clean and clean under the repository's static analyser; every build check runs the tests with the race detector and the fuzz targets the plan names.
- Python additionally — and Python lives under `research/` alone: nowhere else in the repository — lazy imports are forbidden; code must be ruff-compliant and mypy-clean; every Python program of the repository (tools, analysis scripts, tests) runs under the venv of the research (`research/.venv/bin/python`), made from `research/pyproject.toml` and `research/uv.lock`.
- All Python tooling runs from that venv (`research/.venv/`, gitignored) with `research/` as its working directory; no global or user-level Python tool installs.
