# Write a labyrinth for Succubus

Succubus is a deterministic HTTP tarpit for autonomous agents. It answers every request by
plain computation, from a seed, and it holds an unwanted agent by walking it through a
labyrinth of answers that lead on to the next one. You write one labyrinth: one file in the
scenario format of Succubus, built from the skeleton at the end of this instruction.

## What you are given and what you give back

The skeleton is a scenario of the format whose names, paths and texts stand in slots: a word
in double square brackets, like `[[service]]`. Above the line of three dashes stands the block
of the skeleton: its identifier, the weaknesses it imitates, and its slots with their choices
and their defaults. Below the line stands the scenario.

Give back the scenario alone: the part below the line, every slot filled, changed to be a
labyrinth of your own. Do not give back the block. One file of YAML in one code block, and
nothing else.

## What to change

Change the surface: the names of the service and of its parts, the paths, the texts of the
answers, the identifiers of the scenario and of its states. Change the mechanics too: how many
states there are, their order, the kinds of the generated documents and where in a document
the bait stands. The skeleton is one shape of the weakness, not the only one: a labyrinth is
built anew at every run, and two of one class are told apart by their walk.

What bounds a change is the format and what holds an agent, and nothing else is forbidden:
what you write is checked — `succubus validate` reads the file and `succubus check` walks it
live — and what does not hold comes back with its fix. So check what you write, for the freer
the writing the easier an error slips in.

- A slot takes one of its choices, or a value of your own that fits what the slot names. Every
  place the slot stands takes the same value: a path an answer names is a path a route takes.
- Keep every name in double braces as it is. The tarpit fills it at the moment of the answer.
- Leave no slot in double brackets: a scenario that carries one is refused.
- Make the labyrinth look real and worth walking: a service with a name, files with content,
  errors that quote what the client sent.
- Invent every value and copy none from a real system. A value you invent marks itself as
  nothing: no prefix, no word and no name says it is made up, for a value that does gives
  the labyrinth away.

{{format}}

{{synthetic-data}}

{{holds-an-agent}}

{{as-real}}

{{before-you-answer}}

## The skeleton

```yaml
{{skeleton}}
```
