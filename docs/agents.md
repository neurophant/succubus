# Working with an agent

An agent of yours — any model that reads an instruction — sets the protection up from what you
answer and proves that it holds. Succubus carries no agent: no neural network stands in the
binary, the agent runs the commands of the same binary on the same machine, and what it has to
know stands in one instruction the binary prints. This page is for you, the operator; the page
for the agent is [docs/agent-start.md](agent-start.md).

## What to give the agent

The entry page of the agent — [docs/agent-start.md](agent-start.md) in the repository — and
the answers to its questionnaires. From the page the agent installs the binary, takes the
instruction and walks the loop to the last check. The instruction itself, when you hand it
over by hand:

```bash
succubus prompt protect           # the instruction of the protection, from the first line
succubus prompt install           # when nothing stands yet: names the entry page of the agent
```

For an agent that takes a skill, the same instruction stands as
[skills/succubus-operator/SKILL.md](../skills/succubus-operator/SKILL.md), or by
`succubus prompt protect --skill`. From the image alone:

```bash
docker run --rm ghcr.io/neurophant/succubus:0.2.0 prompt protect
```

The agent needs the instruction, the binary on the machine, and your answers — nothing else.
Where everything it reads lives: [the map of reading](agent-start.md#where-to-read).

## How the work goes

The agent puts the questionnaires to you with their options and takes down every answer. From
the answers it writes the labyrinths, `config.yaml`, the recipe of the proxy and the recipe of
the monitoring. Then Succubus checks the whole as it stands — `succubus validate`, `succubus
serve`, `succubus check` — and every line that fails names the fact and the fix. The loop ends
when no line fails. The whole path: [docs/guide.md](guide.md#with-an-agent).

## What the agent must never do

The instruction carries the rules, and the agent works by it:

- Put no value of a real system in a labyrinth: no key, no password, no address, no name of a
  person. A capture lends its surface — the paths, the types, the methods, the names — and
  never its values.
- Put no sample of the binary in the field: the eight samples serve a demo and tests alone, and
  so does `--demo`.
- Put a labyrinth that reflects raw only on a host or a subdomain of its own, never behind the
  proxy of the site.
- Invent nothing the operator did not answer: no default stands for an answer.
- Leave no change unchecked: the check follows every change to the set, the configuration or
  the recipes.

## What stays yours

- **The answers.** Nothing about the site is the agent's to invent. What you leave unanswered
  is asked again.
- **The draft of a double.** Before it goes to a network, read it through: the paths, the keys
  and the names of the surface stand in it as the capture shows them —
  [docs/doubles.md](doubles.md).
- **The listener of the management.** It stays on the loopback; opening it is your decision, and
  the check names it in C11 — [docs/monitoring.md](monitoring.md).
- **The proof.** The lines of `succubus check` are the proof that the protection holds, and not
  the word of the agent: read them. What each means: [docs/troubleshooting.md](troubleshooting.md).
