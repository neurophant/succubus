# Start here, agent

For an agent — any model that reads an instruction — that sets the protection of a site up with
Succubus, the HTTP tarpit. The page is the entry: how to install the binary, where to take the
instruction, what the loop is, what to hand back to the operator and where to read what the
instruction names. Everything the agent works by stands in the instruction itself. This page
opens the way to it and nothing more. The words are those of the [glossary](glossary.md).

## Install the binary

Linux on amd64 or arm64. The operator names the way. Each is written whole, with its checks
and its variables, in [installation](install.md). One line per way:

```bash
curl -fsSL https://github.com/neurophant/succubus/releases/latest/download/get-succubus.sh | sh   # the script: /usr/local/bin/succubus
curl -fsSL https://github.com/neurophant/succubus/releases/latest/download/get-succubus.sh | SUCCUBUS_BINDIR="$HOME/.local/bin" sh   # the same, into a directory of the operator's
brew install neurophant/tap/succubus                                                   # Homebrew
sudo dpkg -i succubus_0.2.0_amd64.deb                                                 # the package of Debian and Ubuntu, from the page of releases: /usr/bin/succubus
go install github.com/neurophant/succubus/cmd/succubus@v0.2.0                          # from the source
docker run --rm ghcr.io/neurophant/succubus:0.2.0 version                              # the image, nothing installed
```

The archive of a release, checked against `checksums.txt` and unpacked by hand, is the sixth
way: [installation](install.md#the-archive-of-a-release).

Read that the binary answers — the version, then the commit and the time of the commit:

```bash
succubus version
# succubus 0.2.0
```

The lists of words for the documents, once, where the operator wants the words of English and
real names: `succubus language install` — [installation](install.md#the-words-of-the-documents).

## Take the instruction

```bash
succubus prompt protect            # the instruction of the protection, from its first line
succubus prompt protect --skill    # the same text as the file of a skill, for a host that loads skills
docker run --rm ghcr.io/neurophant/succubus:0.2.0 prompt protect   # from the image alone
```

The skill of the repository: [skills/succubus-operator/SKILL.md](../skills/succubus-operator/SKILL.md).
When the agent has the binary and nothing else, `succubus prompt install` prints the way in:
this page, then the instruction.
The agent needs the instruction, the binary on the machine, and the answers of the operator —
nothing else.

## The loop

The instruction has the whole of it. Its shape, in the words of the instruction:

1. **Ask.** Put every question of the questionnaires to the operator, with its options. What
   the operator leaves unanswered is asked again. Nothing about the site is the agent's to
   invent.
2. **Prepare.** From the answers, write the labyrinths from the source the operator named, the
   configuration, the recipe of the proxy and the recipe of the monitoring.
3. **Check.** `succubus validate` reads the files; `succubus serve` stands the run as the
   operator will; `succubus check --json` walks the protection as it stands live.
4. **Rework.** Every line that is not `pass` names the fact and the fix. Change what it names,
   put it in place by `succubus reload` or by starting the run again, and check again.

The loop ends when no line fails and every warning is taken away or accepted by the operator
in words.

## Hand back

A directory of scenarios with the labyrinths, `config.yaml`, the recipe of the proxy, the
recipe of the monitoring, and the lines of the last check. What stays the operator's, and what
the operator reads before anything goes further: [working with an agent](agents.md#what-stays-yours).
What the agent must never do stands in the instruction. The same list for the operator's eye:
[working with an agent](agents.md#what-the-agent-must-never-do).

## Where to read

| What | Where |
|---|---|
| The instruction of the protection — the loop, the questionnaires, the rules of generation, the commands of the check | [prompts/protect.md](../prompts/protect.md), printed by `succubus prompt protect` from this one file |
| The rules the instructions share: the format as an instruction states it, the synthetic data, what holds an agent, what to check before answering, as real as the service | [prompts/parts/](../prompts/parts/) |
| The questionnaires: the service, the deployment, the source of the labyrinths, the monitoring, the journal, the realism | [prompts/questionnaires/](../prompts/questionnaires/) |
| The format of a labyrinth, every rule of validation, every sort of document, the skeletons, the samples | [docs/scenario-schema.md](scenario-schema.md) |
| The skeletons — one per class of what an attacker looks for — and the table that says which weakness each imitates | [templates/](../templates/) |
| The instructions of the other sources: a labyrinth from a skeleton, from a record of the CVE List, from the logs of the service | [prompts/](../prompts/), by `succubus prompt new-labyrinth` and `succubus prompt cve`; the instruction of a double is written by `succubus double` beside the draft |
| A weakness from the CVE List, from a local copy of it | [docs/cve.md](cve.md) |
| A double: the capture, the draft, the audit, the alarm | [docs/doubles.md](doubles.md) |
| Every key of the configuration: the meaning, the default, the flag over it, reload or restart | [docs/configuration.md](configuration.md) |
| The recipes of the five proxies and the ways of running; the address of the client behind a proxy | [deploy/](../deploy/) and [docs/integration.md](integration.md) |
| Where Succubus stands in each configuration: a diagram for each | [docs/deployment.md](deployment.md) |
| The pauses and the timeout of the proxy: the two numbers | [docs/calibration.md](calibration.md) |
| The listener of the management, Prometheus, Grafana, the alarm of a double | [docs/monitoring.md](monitoring.md) |
| The lines of the check `C1`–`C13`, what each means and how it is mended | [docs/troubleshooting.md](troubleshooting.md) |
| The whole path with an agent and by hand | [docs/guide.md](guide.md) |
| Every term in one meaning | [docs/glossary.md](glossary.md) |
| Every capability in six parts: what, why, how to turn it on, where it shows, its limit, its proof | [docs/features.md](features.md) |
| The architecture: every flow drawn, every package and its imports | [docs/architecture.md](architecture.md) |
| The measured properties — speed, memory, load, the estimate of the tokens — with the way to measure them again | [docs/performance.md](performance.md) |
