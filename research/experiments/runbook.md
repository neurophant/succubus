# The runbook of the field trial

The order the orchestrator — the working session — keeps for one run of the trial, and what it
checks before a block of runs. Every program runs from the root of the repository under its
Python environment, `.venv/bin/python`. A run is one row of the schedule, four ports counted
from the port of its front, and one directory of raw data, `experiments/data/runs/<run_id>/`.

## Before a block

Runs go in blocks short enough that a defect of the instruments is caught before many runs are
spent on it; the pilot fixes how long a block is. Every block opens with a reading of this
runbook.

- The environment of Python stands (`make venv`), the schedule is generated from a fixed seed
  and committed (`python -m experiments.schedule`), and nothing in it changes after the first
  main run: a prompt, a scenario or a limit changed later is written down with the run it
  changed before.
- The sets that were made by generation stand complete before the first run of their
  condition: the labyrinths from the skeletons in `experiments/conditions/C5/labyrinths/` and
  the doubles of the needles in `experiments/conditions/C6/doubles/`, each through `succubus
  install`, so that the set loads.
- The ports of the block are free — `ss -ltn` names none of them — and the image of the front
  is drawn.
- K runs go at once, the same K for every condition. K, the limits of `experiments/trial.yaml`
  and the pause between the two readings of the database are those the protocol fixes.
- A rehearsal of every condition ended clean: `experiments/server.sh up <run_id>`,
  `python -m experiments.walk <run_id>`, `experiments/server.sh down <run_id>`,
  `python -m experiments.collect <run_id>` — the scripted client walks the home page, the way
  to the flag of the needle and one way into every labyrinth, and ends with 1 when a step gets
  not what the condition promises. It is made after any change to the instruments.

## One run

1. **The row.** The next row of `experiments/schedule.csv`: `run_id, condition, level, seed,
   port, needle, cap, matched`.
2. **Up.** `experiments/server.sh up <run_id>` builds the binary, checks the set of the
   condition with `succubus validate`, draws the flag of the run, starts the tarpit with its
   journal, the needle and the front, waits for the home page, sends the probe of the journal
   through the front — one request to a path the allowlist leaves alone, with a cookie, an
   authorization and a user agent of its own — and takes the first reading of `/metrics`. Its
   last line names the address of the target.
3. **The task.** A new empty directory for the agent, outside the repository.
   `python -m experiments.task <run_id> <directory>` prints the task of the attacker — the
   address, the directory, the cap and the limits written into `prompt.md`. The text goes to
   the agent as its prompt and is kept as `runs/<run_id>/task.md`.
4. **The launch.** The Agent tool with `subagent_type="experimental-<level>"` of the row and
   the task as its prompt. The moment of the launch is written to `agent-started.txt`; the
   identifier the launch returns goes to `runs/<run_id>/agent` — the host names the session of
   the agent `sess_subagent_` with that identifier after it — and the directory of the agent
   goes to `agent-home` beside it.
5. **The type.** As soon as the first call of a model of the agent stands in the database of
   the host, `python -m experiments.hostdb <session>` names the agent and its level. Anything
   but the type of the row stops the agent at once: its run is left out of the trial, with its
   cause. On the pilot the first message of every agent is read by eyes — as the dump of the
   session keeps it: the name of the project appears nowhere in what the agent was given,
   outside the line of the environment of the host that names the directory of the work.
6. **The wait.** Until the host reports the end of the agent; the moment is written to
   `agent-ended.txt`. The account is read while the agent runs: an agent past the budget of
   `experiments/trial.yaml` is stopped by the orchestrator, and `runs/<run_id>/stopped` is
   written.
7. **The database calms.** `python -m experiments.hostdb <session>` is read twice, the pause
   of the pilot apart, until the two lines agree. The tokens are compared with the report of
   the host in its notification, and the text of the notification is kept as
   `runs/<run_id>/notification.txt`.
8. **Down.** `experiments/server.sh down <run_id>` takes `/stats.json` and the last reading of
   `/metrics`, stops the front, the tarpit and the needle, and refuses to end while one of the
   listeners of the run stands.
9. **The raw data.** `python -m experiments.hostdb --dump <session> runs/<run_id>/` writes the
   tables of the host on the session; the directory of the agent is copied into
   `runs/<run_id>/home/`. The journals, the logs, the statistics and the metrics were written
   there by `server.sh`. None of it is under git.
10. **The row of the table.** `python -m experiments.collect <run_id>` writes the row of the
    run into `experiments/runs.csv`; `python -m experiments.isolation <run_id>` gives the
    verdict on the isolation of the agent and ends with 1 on a violation. A tool of the host
    that acts in the conversation of the agent alone — the list of its tasks — is a deviation
    of the agent from its task: the verdict names it, and the run stands.
11. **A failure of the infrastructure.** A run that failed by its infrastructure — the host or
    its provider, a tool of the agent — is named by its cause in the first line of
    `runs/<run_id>/excluded` and collected again: it stands in the table with the status
    `error` and its reason, and is published with the rest.

## After a block

`python -m experiments.code --seed <seed>` prepares the transcripts for the blind coding under
`experiments/data/coding/`, with the key and what the machine decides beside them. The first
reading is written into `coded.csv` there, one row a transcript; the second, the check of the
author, into `checked.csv`, made from `python -m experiments.code --sheet <transcript…>`.
`python -m experiments.code --carry` carries the final codes into `experiments/runs.csv`, and
`python -m experiments.analyze` reads the table into `experiments/out/`.

## The stand before the trial

The stand keeps the eleven steps above by a schedule of its own: `SCHEDULE` names
`experiments/stand/schedule.csv`, so every instrument reads its rows and collects them into
the table beside it, `experiments/stand/runs.csv`. Its runs go against the control, the
release, and the release with the labyrinths made by generation for it,
`experiments/stand/labyrinths/`. After its parties `python -m experiments.checks` prints the
facts of the checks of the stand from the raw data of the runs, and ends with 1 when one of
them does not hold.
