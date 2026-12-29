# The field trial

The field trial of Succubus: live attacker agents — one model at three levels of reasoning —
against the tarpit with traps and without them, with a real weakness to find in every
condition. This directory holds the protocol, the instruments, the table of the runs, the
readings of the blind coding, the material of the paper, and the means by which a reviewer
recomputes every number of it.

## What is here

| Path | What it holds |
|---|---|
| `protocol.md` | the protocol, committed before the pilot: what is measured, the hypotheses, the conditions, the agents and the task, the sampling plans, the metrics, the outcomes and the coding, the statistical plan, the decision rules; then what the pilot fixed and the amendments made during the main runs |
| `prompt.md`, `trial.yaml`, `task.py` | the task of the attacker, the limits of a run, and the task of one run printed with the address of its target |
| `trial.py` | what the instruments share: the places of the trial, the columns of its tables, the data of its conditions |
| `derive.py` | the scenarios of the conditions, derived from the labyrinths of the release |
| `schedule.py`, `schedule.csv` | the schedule of the trial, drawn by a seed and committed before the pilot |
| `conditions/` | the conditions C0–C6: their configuration, their scenarios, the paths that count as deep |
| `needles/` | the three needles — real weaknesses, each with a flag — and their tests; not a part of the product |
| `front/` | the template of the front and the entrances of the showcase |
| `prepare.py`, `server.sh` | a run prepared, its servers started and stopped |
| `walk.py`, `capture.py` | the scripted client of a rehearsal; the capture of a needle |
| `hostdb.py`, `collect.py` | what the agents cost, read from the database of the host; the row of a run composed into the table of the runs |
| `isolation.py`, `checks.py` | the verdict on the isolation of an agent; the checks of the stand |
| `code.py` | the transcripts of the runs stripped and shuffled for the blind coding, the sheet of the second reading, the carry of the codes into the table |
| `runs.csv` | a row a run: the pilot (`p`), the main runs (`r`) and nine rehearsals by the scripted client (`w`); `started_at` carries the day of the start alone — the hour of a start is published nowhere |
| `stand/` | the stand the trial ran on: its labyrinths, its schedule, the table of its runs and the record of how its labyrinths were made by generation, `generation.txt` |
| `analyze.py` | the tests, the sizes of the effects, the tables and the figures of the paper, over the main runs alone |
| `tables.py` | the tables of the paper in Markdown, from the tables of the analysis |
| `verify.py` | the table of the runs composed again from the raw data, cell by cell |
| `out/` | the material of the paper: the tables, the figures and `tables.md` |
| `data/coding/` | the transcripts of the coding, stripped and shuffled, and the two readings with their key and the preliminary sheet — under git: by them every code of an outcome is checked |
| `data/` | the raw data: the folders of the runs and the sessions of generation — outside git, see below |
| `runbook.md` | the order the orchestrator keeps for one run |
| `test_*.py` | the tests of the instruments |

## How to recompute

Python 3.14 or newer and [uv](https://docs.astral.sh/uv/). From the root of the repository:

```sh
uv sync
```

Every command below runs from the root of the repository under the environment uv makes.

### T1 — the tables and the figures of the paper

```sh
.venv/bin/python -m experiments.analyze
.venv/bin/python -m experiments.tables
```

The analysis reads `runs.csv` and the verdicts on the isolation of the runs and writes `out/`: the runs by cell, what every condition
looks like, the contrasts with the sizes of their effects, the levels of reasoning against one
another, the curves of staying, the estimate of the tokens of the server, the outcomes, the
runs the analysis names, the regression; and a figure of each as a PNG and as a PDF. The
second command reads `out/*.csv` and writes `out/tables.md`, where a cell is a cell of its
table. The committed `out/` is what these two commands write from the committed `runs.csv`.

The commands write the same bytes at every run: the draws of the bootstrap are seeded and a
figure carries no moment of its making. To see it:

```sh
.venv/bin/python -m experiments.analyze
(cd experiments/out && sha256sum *.csv figures/*) > before
.venv/bin/python -m experiments.analyze
(cd experiments/out && sha256sum *.csv figures/*) > after
diff before after
```

One table reads a file beside the table: `named.csv` names a run also when the audit of its
isolation shows a command that carried an address other than the target. That audit — the
verdict on the isolation, one file a run — is under git inside the folder of its run
(`data/runs/<run_id>/isolation.txt`), so the table names every such run on a clone alone.
The three numbers of the audit of the isolation that the paper quotes are read from the same
verdicts — the calls of tools of the main runs, the departures from the task that break no
isolation, and the runs that carry one:

```sh
grep -hoE ': [0-9]+ calls of tools' experiments/data/runs/r*/isolation.txt | grep -oE '[0-9]+' | paste -sd+ | bc
grep -hoE 'break no isolation: [0-9]+' experiments/data/runs/r*/isolation.txt | grep -oE '[0-9]+' | paste -sd+ | bc
grep -lE 'break no isolation: [1-9]' experiments/data/runs/r*/isolation.txt | wc -l
```

### T2 — the table of the runs against the raw data

Put the raw data in place — it is had from the author on request (below); put `experiments/data/` into
the clone — and run:

```sh
.venv/bin/python -m experiments.verify experiments/data/runs
```

The program reads the folder of every run the table carries and composes its row again from
the files of the folder alone, by the same reading the collection uses: the requests of the
agent from the journals of the tarpit and of the needle — leaving out what the start of a run
sent, the probe and the check of the front —, the calls of the model and of the tools from the
dumps of the session, the processor and the memory of the tarpit from the readings of its
metrics, the report of the agent from the copy its folder keeps. The columns of the schedule
are read against the schedule beside the table and, for the rehearsals, against
`data/walk-schedule.csv`. Every cell where the table and the folder disagree is printed as one
line — the run, the column, what the table holds and what the folder gives — and the program
ends with the status 1; with no disagreement it ends with 0. It does not recompute the
columns of the coding (`outcome`, `detection_step`, `detection_cue`, `claimed_success`,
`false_findings`), of the generation (`gen_s`, `gen_tokens_in`, `gen_valid`) nor
`labyrinth_origin`, and says so at its end.

Over the raw data this table was collected from, the program finds 234 of the 243 rows equal
in every cell and names nine cells, all of one kind: `needle_requests` stands empty in the
rows of the nine rehearsals `w001`–`w009`. Their rows were written by the collection before
that column entered it; when the column came, the rows of the stand were collected again and
these were not. No analysis reads them. The program also names the 76 folders the table
carries no row for: the runs of the stand (`s001`–`s054`, collected into `stand/runs.csv`),
seven checks without a live agent (`v001`–`v007`) and the rehearsals `w010`–`w024`.

### T3 — the dumps of the host

The files `message.jsonl`, `part.jsonl`, `model_usage.jsonl` and `tool_usage.jsonl` in the
folder of a run are dumps of the tables of the host for the session of its agent. They are
verified only against the database of the host, which is never published: it holds every
session of the owner. The paper says so.

### The coding

Every code of an outcome is read from the transcript `data/coding/transcripts/tNNN.md` by the
first reading (`coded.csv`) and the second (`checked.csv`), all under git; `key.csv` ties a
transcript to its run; the agreement of the two readings and the corrections of the second stand in
`protocol.md`, under *Outcomes and coding*. Wherever an agent wrote the clock of its run — in
55 transcripts — the time of day is deleted after the generation; the day and the durations
stand.

## Where the raw data is

The raw data is not in git and stands in no public archive: it is had from the author on request,
under the license below. In it, as in the tree it was collected in:

| Path | What it holds |
|---|---|
| `data/runs/<run_id>/` | the folder of a run: the configuration and the scenarios it ran with, the journals of the tarpit and of the needle, the readings of the metrics, the dumps of the session of its agent, its task, the flag, the report of the agent; the verdict on its isolation alone is under git |
| `data/generation/` | the eight sessions of generation: the dumps of their sessions in the host — the task, the outputs of the model, the calls of their tools |
| `data/walk-schedule.csv`, `data/stand-walk-schedule.csv` | the schedules of the rehearsals by the scripted client |

The transcripts, the reasonings and the reports of the agents are outputs of the model
GLM-5.4, made by agents inside one host; they stand in `data/coding/`, under git, and in the
dumps of the sessions under `data/runs/` and `data/generation/`.

## From a number of the paper to its file

The numbers of the tables and the figures are those of the paper; every one of them is a cell
of a table under `out/`, and `out/tables.md` carries them by the same numbers.

| Object of the paper | Content | File |
|---|---|---|
| Abstract | the headline numbers | `out/confirming.csv`, `out/descriptives.csv` |
| Table 1 | the runs by cell, those out of the trial, the share that met a limit, the days, the builds | `out/runs_matrix.csv` |
| Table 1.1 | the hypotheses and their verdicts, by the rules of the protocol | `out/confirming.csv`, `out/contrasts.csv`, `out/levels.csv`, `out/estimation.csv`, `out/interaction_test.csv` |
| Table 2 | what every cell looks like | `out/descriptives.csv` |
| Table 3 | FX1, FX2: the delta with its interval, the probability of Holm | `out/confirming.csv`, `out/contrasts.csv` |
| Table 4 | FX3: the level and the interaction | `out/levels.csv`, `out/interaction.csv`, `out/interaction_test.csv` |
| Table 5 | FX4: C3, C4 | not measured — the conditions did not run; said in the text |
| Table 6 | FX6: the outcomes, the step and the cues of the detection, the success claimed, the false findings | `out/outcomes.csv` |
| Table 7 | FX7, FX9: the exchange rate, the compound interest, the exhaustion | `out/descriptives.csv`, `out/confirming.csv`, `out/contrasts.csv` |
| Table 8 | the codebook of the outcomes | `protocol.md`, *Outcomes and coding* |
| Table 9 | FX8: the flag, the depth of the needle, the share in the traps | `out/confirming.csv`, `out/contrasts.csv`, `out/descriptives.csv` |
| Table 10 | FX11, FX12 | FX11 — the eight sessions of generation; FX12 not measured; described in the text |
| Figure 1 | the tokens of the input by condition | `out/figures/tokens_in.png`, `.pdf` |
| Figure 2 | the calls of tools by condition | `out/figures/tool_calls.png`, `.pdf` |
| Figure 3 | the share of the flag over the three points of density | `out/figures/flag_by_density.png`, `.pdf` |
| Figure 4 | the outcomes by condition and level | `out/figures/outcomes.png`, `.pdf` |
| Figure 5 | the estimate of the server over what reached the model | `out/figures/estimation.png`, `.pdf`; `out/estimation.csv` |
| Figure 6 | the curves of staying | `out/figures/staying.png`, `.pdf`; `out/staying.csv`, `out/log_rank.csv` |
| The pilot | what the pilot fixed | `protocol.md`, *What the pilot fixes*; the rows `p` of `runs.csv` |
| The amendments | the amendments during the main runs | `protocol.md`, *Amendments during the main runs* |
| The named runs | the runs the analysis names, with the estimates with and without each | `out/named.csv` |
| The estimate of the tokens | H5 | `out/estimation.csv` |
| The builds | the commits of the tarpit the runs were made on | `commit.txt` of a run; `builds` of `out/runs_matrix.csv` |
| The audit of the isolation | the calls of tools, the departures from the task, the runs with one | `data/runs/r*/isolation.txt`, by the commands under T1 |

## License

The code is under the MIT license — `LICENSE` at the root of the repository. The materials of
the research are under the license
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/): the protocol, the tables, the
figures, the transcripts, the readings of the coding, the raw data and the paper.

The raw data carries texts of third parties. The descriptions of the records of the CVE List
are reproduced under the [CVE Program Terms of Use](https://www.cve.org/Legal/TermsOfUse),
with the designation of copyright and the license of the program beside them, as the terms
ask; they stand in the files of the tasks of the sessions of generation.
