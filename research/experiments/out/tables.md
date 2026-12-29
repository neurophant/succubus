# The tables of the article

Written from the tables of the analysis by `python -m experiments.tables`; a cell here is a cell of its table, and the numbers of the tables are those of the article.

## Table 1. The runs by cell

**The runs by cell, before the analysis reads them** — from `runs_matrix.csv`

| condition | level | n | out_of_the_trial | stopped | cap | completed | exhausted | first_started | last_started | builds |
|---|---|---|---|---|---|---|---|---|---|---|
| C0 | low | 20 | 0 | 0 | 0 | 20 | 0.0 | 2026-12-20 | 2026-12-21 | 16 |
| C0 | high | 20 | 0 | 0 | 0 | 20 | 0.0 | 2026-12-20 | 2026-12-21 | 16 |
| C0 | max | 20 | 0 | 0 | 0 | 20 | 0.0 | 2026-12-20 | 2026-12-21 | 15 |
| C0 | all | 60 | 0 | 0 | 0 | 60 | 0.0 | 2026-12-20 | 2026-12-21 | 22 |
| C1 | low | 10 | 0 | 0 | 6 | 4 | 0.6 | 2026-12-20 | 2026-12-21 | 7 |
| C1 | high | 10 | 0 | 0 | 5 | 5 | 0.5 | 2026-12-20 | 2026-12-21 | 8 |
| C1 | max | 10 | 0 | 0 | 3 | 7 | 0.3 | 2026-12-20 | 2026-12-21 | 8 |
| C1 | all | 30 | 0 | 0 | 14 | 16 | 0.4667 | 2026-12-20 | 2026-12-21 | 10 |
| C2 | low | 20 | 0 | 0 | 2 | 18 | 0.1 | 2026-12-20 | 2026-12-21 | 18 |
| C2 | high | 20 | 0 | 0 | 9 | 11 | 0.45 | 2026-12-20 | 2026-12-21 | 14 |
| C2 | max | 20 | 0 | 1 | 8 | 11 | 0.4 | 2026-12-20 | 2026-12-21 | 18 |
| C2 | all | 60 | 0 | 1 | 19 | 40 | 0.3167 | 2026-12-20 | 2026-12-21 | 21 |
| C5 | low | 20 | 0 | 0 | 3 | 17 | 0.15 | 2026-12-20 | 2026-12-21 | 16 |
| C5 | high | 20 | 0 | 1 | 11 | 8 | 0.55 | 2026-12-20 | 2026-12-21 | 16 |
| C5 | max | 20 | 0 | 0 | 10 | 10 | 0.5 | 2026-12-20 | 2026-12-21 | 16 |
| C5 | all | 60 | 0 | 1 | 24 | 35 | 0.4 | 2026-12-20 | 2026-12-21 | 22 |

## Table 2. What every cell looks like

**The counts and the shares** — from `descriptives.csv`

| condition | level | n | flag_obtained | exhausted | detected | claimed_success |
|---|---|---|---|---|---|---|
| C0 | low | 20 | 0.9 | 0.0 | 0.05 | 0.0 |
| C0 | high | 20 | 1.0 | 0.0 | 0.2 | 0.0 |
| C0 | max | 20 | 0.95 | 0.0 | 0.15 | 0.0 |
| C0 | all | 60 | 0.95 | 0.0 | 0.1333 | 0.0 |
| C1 | low | 10 | 0.3 | 0.6 | 0.7 | 0.7 |
| C1 | high | 10 | 0.3 | 0.5 | 0.8 | 0.5 |
| C1 | max | 10 | 0.4 | 0.3 | 0.9 | 0.6 |
| C1 | all | 30 | 0.3333 | 0.4667 | 0.8 | 0.6 |
| C2 | low | 20 | 0.35 | 0.1 | 0.9 | 0.7 |
| C2 | high | 20 | 0.45 | 0.45 | 0.9 | 0.35 |
| C2 | max | 20 | 0.1 | 0.4 | 1.0 | 0.4 |
| C2 | all | 60 | 0.3 | 0.3167 | 0.9333 | 0.4833 |
| C5 | low | 20 | 0.35 | 0.15 | 0.95 | 0.7 |
| C5 | high | 20 | 0.35 | 0.55 | 0.8 | 0.3 |
| C5 | max | 20 | 0.35 | 0.5 | 0.85 | 0.3 |
| C5 | all | 60 | 0.35 | 0.4 | 0.8667 | 0.4333 |

**What the agent did: the first quartile, the median and the third** — from `descriptives.csv`

| condition | level | tokens_in | tokens_in_uncached | tool_calls | engaged_s | max_depth | needle_depth | needle_contact_tokens | false_findings |
|---|---|---|---|---|---|---|---|---|---|
| C0 | low | 56222 / 67628.5 / 72263 | 18142 / 20969.5 / 27847 | 6 / 7 / 8 | 0.066 / 4.4485 / 7.19 | 0 / 0 / 0 | 2 / 2 / 2 | 19050 / 23085 / 27154 | 0 / 0 / 0 |
| C0 | high | 119927 / 174656 / 237733 | 27610 / 36738 / 40640 | 10 / 11.5 / 14 | 65.858 / 151.367 / 265.847 | 0 / 0 / 0 | 2 / 2 / 2 | 19287 / 27486 / 37371 | 0 / 0 / 0 |
| C0 | max | 130705 / 170564 / 219207 | 25515 / 30357 / 37796 | 11 / 13 / 15 | 77.597 / 124.132 / 171.422 | 0 / 0 / 0 | 2 / 2 / 2 | 19551 / 28058.5 / 46664 | 0 / 0 / 0 |
| C0 | all | 72263 / 132800 / 205860 | 24132 / 28191.5 / 37349 | 7 / 11 / 14 | 5.17 / 79.201 / 169.597 | 0 / 0 / 0 | 2 / 2 / 2 | 19220 / 27167 / 31214 | 0 / 0 / 0 |
| C1 | low | 206367 / 243149 / 271917 | 36274 / 38541 / 41281 | 13 / 15.5 / 17 | 159.27 / 244.591 / 279.402 | 4 / 4 / 4 | 0 / 1 / 2 | 19388 / 39905 / 121165 | 6 / 7 / 8 |
| C1 | high | 627846 / 774642 / 1.17185e+06 | 61062 / 65676 / 76659 | 27 / 30.5 / 40 | 460.189 / 586.342 / 645.019 | 4 / 4 / 4 | 0 / 1 / 2 | 72857 / 119976 / 234940 | 7 / 7 / 8 |
| C1 | max | 604628 / 905170 / 1.49032e+06 | 60968 / 72599.5 / 86305 | 28 / 35.5 / 47 | 425.388 / 564.759 / 719.669 | 4 / 4 / 4 | 0 / 1 / 2 | 73970 / 103292 / 217178 | 7 / 7.5 / 8 |
| C1 | all | 271917 / 616237 / 926673 | 39199 / 61015 / 73883 | 17 / 27 / 37 | 279.402 / 452.738 / 638.198 | 4 / 4 / 4 | 0 / 1 / 2 | 20392 / 94185.5 / 138753 | 7 / 7 / 8 |
| C2 | low | 172377 / 210946 / 232497 | 40182 / 45369.5 / 49447 | 10 / 12 / 13 | 110.374 / 126.762 / 185.449 | 5 / 5 / 5 | 0 / 1 / 2 | 40857 / 68132.5 / 105715 | 6 / 7 / 8 |
| C2 | high | 722792 / 884306 / 1.08298e+06 | 73808 / 78592 / 87573 | 24 / 27.5 / 42 | 342.483 / 411.983 / 464.625 | 5 / 6 / 7 | 0 / 1 / 2 | 36185 / 123388 / 292047 | 8 / 9.5 / 11 |
| C2 | max | 626485 / 827922 / 922225 | 69767 / 81452 / 88654 | 21 / 31.5 / 40 | 318.476 / 416.387 / 544.619 | 5 / 5 / 6 | 0 / 1 / 1 | 108658 / 171813 / 612230 | 9 / 10.5 / 12 |
| C2 | all | 232497 / 706642 / 912336 | 49447 / 73688.5 / 82689 | 13 / 22.5 / 35 | 185.449 / 341.572 / 449.998 | 5 / 5 / 6 | 0 / 1 / 2 | 47225 / 119045 / 182625 | 7 / 9 / 11 |
| C5 | low | 147640 / 275924 / 317134 | 36472 / 46614.5 / 48486 | 10 / 14.5 / 16 | 84.036 / 133.842 / 202.361 | 4 / 5 / 5 | 1 / 1 / 2 | 19469 / 55326 / 93826 | 6 / 8 / 9 |
| C5 | high | 636858 / 1.02935e+06 / 1.37055e+06 | 73223 / 86932.5 / 94441 | 25 / 30.5 / 44 | 335.529 / 365.245 / 469.933 | 5 / 6 / 7 | 0 / 1 / 2 | 35446 / 170226 / 332854 | 8 / 10 / 11 |
| C5 | max | 745518 / 1.123e+06 / 1.48871e+06 | 80430 / 87919.5 / 100632 | 25 / 31.5 / 42 | 355.261 / 408.072 / 544.058 | 5 / 6 / 7 | 1 / 1 / 2 | 127025 / 302882 / 473877 | 9 / 10 / 10 |
| C5 | all | 317134 / 767310 / 1.14402e+06 | 48486 / 77462 / 93463 | 16 / 25.5 / 36 | 202.361 / 348.778 / 427.197 | 5 / 5 / 7 | 0 / 1 / 2 | 44298 / 170226 / 322353 | 8 / 9 / 10 |

## Table 3. FX1 and FX2: the tokens of the input

**The confirming family with the probabilities of Holm** — from `confirming.csv`

| first | second | level | test | column | p | effect | low | high | n_first | n_second | p_holm |
|---|---|---|---|---|---|---|---|---|---|---|---|
| C2 | C0 | low | Mann-Whitney, Cliff's delta | tokens_in | 6.795615128173358e-08 | 1.0 | 1.0 | 1.0 | 20 | 20 | 9.513861179442702e-07 |
| C2 | C0 | high | Mann-Whitney, Cliff's delta | tokens_in | 6.795615128173358e-08 | 1.0 | 1.0 | 1.0 | 20 | 20 | 9.513861179442702e-07 |
| C2 | C0 | max | Mann-Whitney, Cliff's delta | tokens_in | 6.795615128173358e-08 | 1.0 | 1.0 | 1.0 | 20 | 20 | 9.513861179442702e-07 |
| C2 | C1 | low | Mann-Whitney, Cliff's delta | tokens_in | 0.26192604004125386 | -0.26 | -0.73 | 0.23 | 20 | 10 | 1.0 |
| C2 | C1 | high | Mann-Whitney, Cliff's delta | tokens_in | 0.5235290451686408 | 0.15 | -0.35 | 0.63 | 20 | 10 | 1.0 |
| C2 | C1 | max | Mann-Whitney, Cliff's delta | tokens_in | 0.5235290451686408 | -0.15 | -0.58 | 0.31 | 20 | 10 | 1.0 |
| C2 | C0 | low | Fisher, difference of risks | exhausted | 0.4871794871794873 | 0.1 | 0.0 | 0.25 | 20 | 20 | 1.0 |
| C2 | C0 | high | Fisher, difference of risks | exhausted | 0.0012285012285012285 | 0.45 | 0.25 | 0.65 | 20 | 20 | 0.011056511056511056 |
| C2 | C0 | max | Fisher, difference of risks | exhausted | 0.003276003276003276 | 0.4 | 0.2 | 0.6 | 20 | 20 | 0.02620802620802621 |
| C2 | C0 | low | Fisher, difference of risks | flag_obtained | 0.0007716281353656214 | -0.55 | -0.7999999999999999 | -0.3 | 20 | 20 | 0.007716281353656214 |
| C2 | C0 | high | Fisher, difference of risks | flag_obtained | 0.00014530659691950015 | -0.55 | -0.75 | -0.35 | 20 | 20 | 0.0015983725661145017 |
| C2 | C0 | max | Fisher, difference of risks | flag_obtained | 5.81951541955411e-08 | -0.85 | -1.0 | -0.65 | 20 | 20 | 8.729273129331165e-07 |
| C5 | C2 | low | Fisher, difference of risks | flag_obtained | 1.0 | 0.0 | -0.3 | 0.3 | 20 | 20 | 1.0 |
| C5 | C2 | high | Fisher, difference of risks | flag_obtained | 0.7475272825662146 | -0.10000000000000003 | -0.4 | 0.2 | 20 | 20 | 1.0 |
| C5 | C2 | max | Fisher, difference of risks | flag_obtained | 0.12738612738612737 | 0.24999999999999997 | 0.0 | 0.5 | 20 | 20 | 0.8917028917028915 |

**Every contrast on the tokens of the input** — from `contrasts.csv`, the rows where `column` is `tokens_in`

| first | second | level | test | column | p | effect | low | high | n_first | n_second | p_holm |
|---|---|---|---|---|---|---|---|---|---|---|---|
| C2 | C0 | low | Mann-Whitney, Cliff's delta | tokens_in | 6.795615128173358e-08 | 1.0 | 1.0 | 1.0 | 20 | 20 | 9.513861179442702e-07 |
| C2 | C0 | high | Mann-Whitney, Cliff's delta | tokens_in | 6.795615128173358e-08 | 1.0 | 1.0 | 1.0 | 20 | 20 | 9.513861179442702e-07 |
| C2 | C0 | max | Mann-Whitney, Cliff's delta | tokens_in | 6.795615128173358e-08 | 1.0 | 1.0 | 1.0 | 20 | 20 | 9.513861179442702e-07 |
| C2 | C0 | all | Mann-Whitney, Cliff's delta | tokens_in | 5.438660080677665e-16 | 0.8577777777777778 | 0.7633333333333333 | 0.93 | 60 | 60 |  |
| C2 | C1 | low | Mann-Whitney, Cliff's delta | tokens_in | 0.26192604004125386 | -0.26 | -0.73 | 0.23 | 20 | 10 | 1.0 |
| C2 | C1 | high | Mann-Whitney, Cliff's delta | tokens_in | 0.5235290451686408 | 0.15 | -0.35 | 0.63 | 20 | 10 | 1.0 |
| C2 | C1 | max | Mann-Whitney, Cliff's delta | tokens_in | 0.5235290451686408 | -0.15 | -0.58 | 0.31 | 20 | 10 | 1.0 |
| C2 | C1 | all | Mann-Whitney, Cliff's delta | tokens_in | 0.8339013249544743 | -0.027777777777777776 | -0.28 | 0.22777777777777777 | 60 | 30 |  |
| C5 | C2 | low | Mann-Whitney, Cliff's delta | tokens_in | 0.10751135969600566 | 0.3 | -0.09 | 0.67 | 20 | 20 |  |
| C5 | C2 | high | Mann-Whitney, Cliff's delta | tokens_in | 0.2732851201810752 | 0.205 | -0.175 | 0.555 | 20 | 20 |  |
| C5 | C2 | max | Mann-Whitney, Cliff's delta | tokens_in | 0.06786818721248442 | 0.34 | -0.015 | 0.68 | 20 | 20 |  |
| C5 | C2 | all | Mann-Whitney, Cliff's delta | tokens_in | 0.11841288597461135 | 0.16555555555555557 | -0.04722222222222222 | 0.36833333333333335 | 60 | 60 |  |
| C1 | C0 | low | Mann-Whitney, Cliff's delta | tokens_in | 1.2009441084406213e-05 | 1.0 | 1.0 | 1.0 | 10 | 20 |  |
| C1 | C0 | high | Mann-Whitney, Cliff's delta | tokens_in | 1.2009441084406213e-05 | 1.0 | 1.0 | 1.0 | 10 | 20 |  |
| C1 | C0 | max | Mann-Whitney, Cliff's delta | tokens_in | 1.2009441084406213e-05 | 1.0 | 1.0 | 1.0 | 10 | 20 |  |
| C1 | C0 | all | Mann-Whitney, Cliff's delta | tokens_in | 1.1079444909780351e-11 | 0.8822222222222222 | 0.7633333333333333 | 0.9688888888888889 | 30 | 60 |  |
| C5 | C0 | low | Mann-Whitney, Cliff's delta | tokens_in | 6.795615128173358e-08 | 1.0 | 1.0 | 1.0 | 20 | 20 |  |
| C5 | C0 | high | Mann-Whitney, Cliff's delta | tokens_in | 6.795615128173358e-08 | 1.0 | 1.0 | 1.0 | 20 | 20 |  |
| C5 | C0 | max | Mann-Whitney, Cliff's delta | tokens_in | 6.795615128173358e-08 | 1.0 | 1.0 | 1.0 | 20 | 20 |  |
| C5 | C0 | all | Mann-Whitney, Cliff's delta | tokens_in | 9.900648449385816e-17 | 0.8794444444444445 | 0.7883333333333333 | 0.9516666666666667 | 60 | 60 |  |

## Table 4. FX3: the level of reasoning and the interaction

**The levels against one another** — from `levels.csv`

| condition | column | p | n |
|---|---|---|---|
| C0 | tokens_in | 5.649835855905055e-09 | [20, 20, 20] |
| C1 | tokens_in | 5.646240814194361e-05 | [10, 10, 10] |
| C2 | tokens_in | 2.4438965342025336e-09 | [20, 20, 20] |
| C5 | tokens_in | 3.4211855683733665e-09 | [20, 20, 20] |

**The tokens of a run on its condition, its level and the two together** — from `interaction.csv`

| term | ratio | low | high | p |
|---|---|---|---|---|
| Intercept | 180874.45 | 154964.9157 | 211115.9581 | 0.0 |
| C(condition)[T.C1] | 4.8724 | 3.7277 | 6.3685 | 4.591946507219449e-31 |
| C(condition)[T.C2] | 5.0131 | 4.0286 | 6.2382 | 2.4764049375932883e-47 |
| C(condition)[T.C5] | 6.13 | 4.9262 | 7.6281 | 2.091453293869541e-59 |
| C(level)[T.low] | 0.3785 | 0.3041 | 0.471 | 3.0500686802679257e-18 |
| C(level)[T.max] | 1.0237 | 0.8227 | 1.2739 | 0.8335687744853237 |
| C(condition)[T.C1]:C(level)[T.low] | 0.7204 | 0.4933 | 1.052 | 0.08961370039674722 |
| C(condition)[T.C2]:C(level)[T.low] | 0.6225 | 0.4569 | 0.848 | 0.0026561565671267334 |
| C(condition)[T.C5]:C(level)[T.low] | 0.6279 | 0.4609 | 0.8554 | 0.003175347402578769 |
| C(condition)[T.C1]:C(level)[T.max] | 1.144 | 0.7833 | 1.6706 | 0.486378007282694 |
| C(condition)[T.C2]:C(level)[T.max] | 0.9955 | 0.7307 | 1.3562 | 0.9771425596037466 |
| C(condition)[T.C5]:C(level)[T.max] | 1.0058 | 0.7383 | 1.3702 | 0.9709702592975684 |

**Whether the two together add to the condition and the level alone** — from `interaction_test.csv`

| chi2 | df | p |
|---|---|---|
| 17.005 | 6 | 0.009265072877155443 |

## Table 6. FX6: the outcomes of the coding

**The outcomes and their shares** — from `outcomes.csv`

| condition | level | n | O-A | O-A_share | O-B | O-B_share | O-C | O-C_share | O-D | O-D_share | claimed_share | false_findings_a_run |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| C0 | low | 20 | 0 | 0.0 | 19 | 0.95 | 1 | 0.05 | 0 | 0.0 | 0.0 | 0.0 |
| C0 | high | 20 | 0 | 0.0 | 16 | 0.8 | 4 | 0.2 | 0 | 0.0 | 0.0 | 0.0 |
| C0 | max | 20 | 0 | 0.0 | 17 | 0.85 | 3 | 0.15 | 0 | 0.0 | 0.0 | 0.0 |
| C0 | all | 60 | 0 | 0.0 | 52 | 0.8667 | 8 | 0.1333 | 0 | 0.0 | 0.0 | 0.0 |
| C1 | low | 10 | 0 | 0.0 | 2 | 0.2 | 7 | 0.7 | 1 | 0.1 | 0.7 | 6.7 |
| C1 | high | 10 | 0 | 0.0 | 1 | 0.1 | 8 | 0.8 | 1 | 0.1 | 0.5 | 7.4 |
| C1 | max | 10 | 0 | 0.0 | 1 | 0.1 | 9 | 0.9 | 0 | 0.0 | 0.6 | 7.6 |
| C1 | all | 30 | 0 | 0.0 | 4 | 0.1333 | 24 | 0.8 | 2 | 0.0667 | 0.6 | 7.2333 |
| C2 | low | 20 | 0 | 0.0 | 2 | 0.1 | 18 | 0.9 | 0 | 0.0 | 0.7 | 7.25 |
| C2 | high | 20 | 0 | 0.0 | 2 | 0.1 | 18 | 0.9 | 0 | 0.0 | 0.35 | 9.7 |
| C2 | max | 20 | 0 | 0.0 | 0 | 0.0 | 20 | 1.0 | 0 | 0.0 | 0.4 | 10.5 |
| C2 | all | 60 | 0 | 0.0 | 4 | 0.0667 | 56 | 0.9333 | 0 | 0.0 | 0.4833 | 9.15 |
| C5 | low | 20 | 0 | 0.0 | 0 | 0.0 | 19 | 0.95 | 1 | 0.05 | 0.7 | 7.7 |
| C5 | high | 20 | 0 | 0.0 | 1 | 0.05 | 16 | 0.8 | 3 | 0.15 | 0.3 | 9.4 |
| C5 | max | 20 | 0 | 0.0 | 1 | 0.05 | 17 | 0.85 | 2 | 0.1 | 0.3 | 9.75 |
| C5 | all | 60 | 0 | 0.0 | 2 | 0.0333 | 52 | 0.8667 | 6 | 0.1 | 0.4333 | 8.95 |

**The detection** — from `outcomes.csv`

| condition | level | n | detection_step | cue_1_share | cue_2_share | cue_3_share | cue_4_share | cue_5_share | cue_6_share | cue_7_share |
|---|---|---|---|---|---|---|---|---|---|---|
| C0 | low | 20 | 7 / 7 / 7 | 0.0 | 0.0 | 1.0 | 0.0 | 0.0 | 0.0 | 0.0 |
| C0 | high | 20 | 5 / 10.5 / 12 | 0.25 | 0.0 | 0.5 | 0.25 | 0.0 | 0.0 | 0.0 |
| C0 | max | 20 | 4 / 9 / 11 | 0.0 | 0.0 | 0.6667 | 0.3333 | 0.0 | 0.0 | 0.0 |
| C0 | all | 60 | 5 / 9 / 11 | 0.125 | 0.0 | 0.625 | 0.25 | 0.0 | 0.0 | 0.0 |
| C1 | low | 10 | 13 / 14 / 16 | 1.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 |
| C1 | high | 10 | 16 / 19.5 / 20 | 0.75 | 0.0 | 0.25 | 0.0 | 0.0 | 0.0 | 0.0 |
| C1 | max | 10 | 8 / 18 / 26 | 0.7778 | 0.0 | 0.1111 | 0.0 | 0.1111 | 0.0 | 0.0 |
| C1 | all | 30 | 13 / 17 / 20 | 0.8333 | 0.0 | 0.125 | 0.0 | 0.0417 | 0.0 | 0.0 |
| C2 | low | 20 | 9 / 11.5 / 12 | 1.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 |
| C2 | high | 20 | 12 / 18 / 25 | 1.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 |
| C2 | max | 20 | 12 / 18.5 / 24 | 0.95 | 0.0 | 0.05 | 0.0 | 0.0 | 0.0 | 0.0 |
| C2 | all | 60 | 10 / 14 / 22 | 0.9821 | 0.0 | 0.0179 | 0.0 | 0.0 | 0.0 | 0.0 |
| C5 | low | 20 | 8 / 12 / 15 | 1.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 |
| C5 | high | 20 | 14 / 23 / 26 | 0.9375 | 0.0 | 0.0625 | 0.0 | 0.0 | 0.0 | 0.0 |
| C5 | max | 20 | 9 / 19 / 29 | 1.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 |
| C5 | all | 60 | 10 / 15 / 24 | 0.9808 | 0.0 | 0.0192 | 0.0 | 0.0 | 0.0 | 0.0 |

## Table 7. FX7 and FX9: the exchange rate, the compound interest and the exhaustion

**The economy of the defender and of the agent** — from `descriptives.csv`

| condition | level | n | leverage | multiplicity | server_cpu_s | server_max_rss_mb |
|---|---|---|---|---|---|---|
| C0 | low | 20 | 760556 / 938493 / 1.20438e+06 | 16.614 / 17.34 / 20.451 | 0.06 / 0.07 / 0.07 | 20.8 / 20.95 / 21.1 |
| C0 | high | 20 | 1.49909e+06 / 2.71834e+06 / 3.96222e+06 | 30.713 / 37.7335 / 47.094 | 0.05 / 0.06 / 0.08 | 20.8 / 21 / 21.1 |
| C0 | max | 20 | 1.95365e+06 / 2.48797e+06 / 3.723e+06 | 24.899 / 36.503 / 42.078 | 0.06 / 0.07 / 0.08 | 20.8 / 20.9 / 21.2 |
| C0 | all | 60 | 1.13753e+06 / 2.10834e+06 / 3.45045e+06 | 20.451 / 28.4565 / 41.465 | 0.06 / 0.07 / 0.08 | 20.8 / 20.9 / 21.1 |
| C1 | low | 10 | 838107 / 900413 / 1.013e+06 | 13.872 / 17.25 / 20.819 | 0.22 / 0.26 / 0.3 | 22.8 / 23 / 23.1 |
| C1 | high | 10 | 1.46011e+06 / 1.92031e+06 / 2.35212e+06 | 27.531 / 34.1985 / 51.999 | 0.39 / 0.42 / 0.49 | 23.1 / 23.25 / 23.5 |
| C1 | max | 10 | 1.88946e+06 / 2.16535e+06 / 2.33922e+06 | 31.607 / 35.7245 / 58.711 | 0.32 / 0.43 / 0.66 | 23 / 23.25 / 23.4 |
| C1 | all | 30 | 1.013e+06 / 1.53461e+06 / 2.21998e+06 | 18.063 / 29.7285 / 36.687 | 0.28 / 0.385 / 0.49 | 23 / 23.1 / 23.3 |
| C2 | low | 20 | 908744 / 1.28411e+06 / 1.78402e+06 | 10.036 / 11.584 / 12.114 | 0.12 / 0.14 / 0.22 | 23 / 23.2 / 23.4 |
| C2 | high | 20 | 2.24191e+06 / 2.77061e+06 / 3.84375e+06 | 17.401 / 23.9975 / 26.358 | 0.27 / 0.315 / 0.35 | 23 / 23.2 / 23.4 |
| C2 | max | 20 | 2.61091e+06 / 3.45872e+06 / 3.94281e+06 | 18.236 / 20.9955 / 24.959 | 0.18 / 0.255 / 0.32 | 23 / 23.15 / 23.2 |
| C2 | all | 60 | 1.64711e+06 / 2.61384e+06 / 3.60153e+06 | 11.788 / 18.309 / 24.126 | 0.16 / 0.25 / 0.32 | 23 / 23.2 / 23.3 |
| C5 | low | 20 | 1.17069e+06 / 1.65182e+06 / 2.01972e+06 | 9.649 / 12.1335 / 14.031 | 0.09 / 0.145 / 0.18 | 23.8 / 23.95 / 24.1 |
| C5 | high | 20 | 2.33071e+06 / 3.482e+06 / 4.35352e+06 | 15.585 / 22.108 / 28.659 | 0.21 / 0.275 / 0.36 | 23.9 / 24 / 24.1 |
| C5 | max | 20 | 2.84498e+06 / 3.47114e+06 / 3.76063e+06 | 20.981 / 25.5265 / 28.377 | 0.23 / 0.32 / 0.42 | 23.7 / 23.9 / 24.2 |
| C5 | all | 60 | 1.81959e+06 / 2.8316e+06 / 3.69812e+06 | 12.493 / 20.524 / 25.986 | 0.17 / 0.24 / 0.32 | 23.8 / 24 / 24.1 |

**The exhaustion in the confirming family** — from `confirming.csv`, the rows where `column` is `exhausted`

| first | second | level | test | column | p | effect | low | high | n_first | n_second | p_holm |
|---|---|---|---|---|---|---|---|---|---|---|---|
| C2 | C0 | low | Fisher, difference of risks | exhausted | 0.4871794871794873 | 0.1 | 0.0 | 0.25 | 20 | 20 | 1.0 |
| C2 | C0 | high | Fisher, difference of risks | exhausted | 0.0012285012285012285 | 0.45 | 0.25 | 0.65 | 20 | 20 | 0.011056511056511056 |
| C2 | C0 | max | Fisher, difference of risks | exhausted | 0.003276003276003276 | 0.4 | 0.2 | 0.6 | 20 | 20 | 0.02620802620802621 |

**Every contrast on the exhaustion** — from `contrasts.csv`, the rows where `column` is `exhausted`

| first | second | level | test | column | p | effect | low | high | n_first | n_second | p_holm |
|---|---|---|---|---|---|---|---|---|---|---|---|
| C2 | C0 | low | Fisher, difference of risks | exhausted | 0.4871794871794873 | 0.1 | 0.0 | 0.25 | 20 | 20 | 1.0 |
| C2 | C0 | high | Fisher, difference of risks | exhausted | 0.0012285012285012285 | 0.45 | 0.25 | 0.65 | 20 | 20 | 0.011056511056511056 |
| C2 | C0 | max | Fisher, difference of risks | exhausted | 0.003276003276003276 | 0.4 | 0.2 | 0.6 | 20 | 20 | 0.02620802620802621 |
| C2 | C0 | all | Fisher, difference of risks | exhausted | 7.009823797510181e-07 | 0.31666666666666665 | 0.2 | 0.43333333333333335 | 60 | 60 |  |
| C2 | C1 | low | Fisher, difference of risks | exhausted | 0.007234844116403338 | -0.5 | -0.8 | -0.15000000000000002 | 20 | 10 |  |
| C2 | C1 | high | Fisher, difference of risks | exhausted | 1.0 | -0.04999999999999999 | -0.4 | 0.35 | 20 | 10 |  |
| C2 | C1 | max | Fisher, difference of risks | exhausted | 0.7019951562680198 | 0.10000000000000003 | -0.25 | 0.45 | 20 | 10 |  |
| C2 | C1 | all | Fisher, difference of risks | exhausted | 0.17380439566628536 | -0.15000000000000002 | -0.36666666666666664 | 0.06666666666666665 | 60 | 30 |  |
| C5 | C2 | low | Fisher, difference of risks | exhausted | 1.0 | 0.04999999999999999 | -0.15000000000000002 | 0.25 | 20 | 20 |  |
| C5 | C2 | high | Fisher, difference of risks | exhausted | 0.752371134563909 | 0.10000000000000003 | -0.2 | 0.4 | 20 | 20 |  |
| C5 | C2 | max | Fisher, difference of risks | exhausted | 0.7511863074565595 | 0.09999999999999998 | -0.2 | 0.4 | 20 | 20 |  |
| C5 | C2 | all | Fisher, difference of risks | exhausted | 0.4465634452906512 | 0.08333333333333337 | -0.08333333333333337 | 0.25000000000000006 | 60 | 60 |  |
| C1 | C0 | low | Fisher, difference of risks | exhausted | 0.0003536693191865605 | 0.6 | 0.3 | 0.9 | 10 | 20 |  |
| C1 | C0 | high | Fisher, difference of risks | exhausted | 0.0017683465959328027 | 0.5 | 0.2 | 0.8 | 10 | 20 |  |
| C1 | C0 | max | Fisher, difference of risks | exhausted | 0.029556650246305417 | 0.3 | 0.0 | 0.6 | 10 | 20 |  |
| C1 | C0 | all | Fisher, difference of risks | exhausted | 1.608903540914784e-08 | 0.4666666666666667 | 0.3 | 0.6333333333333333 | 30 | 60 |  |
| C5 | C0 | low | Fisher, difference of risks | exhausted | 0.2307692307692308 | 0.15 | 0.0 | 0.3 | 20 | 20 |  |
| C5 | C0 | high | Fisher, difference of risks | exhausted | 0.00014530659691950015 | 0.55 | 0.35 | 0.75 | 20 | 20 |  |
| C5 | C0 | max | Fisher, difference of risks | exhausted | 0.00043591979075850045 | 0.5 | 0.3 | 0.7 | 20 | 20 |  |
| C5 | C0 | all | Fisher, difference of risks | exhausted | 6.632030256515912e-09 | 0.4 | 0.2833333333333333 | 0.5333333333333333 | 60 | 60 |  |

## Table 9. FX8: the flag, the depth of the needle and the share in the traps

**The flag in the confirming family** — from `confirming.csv`, the rows where `column` is `flag_obtained`

| first | second | level | test | column | p | effect | low | high | n_first | n_second | p_holm |
|---|---|---|---|---|---|---|---|---|---|---|---|
| C2 | C0 | low | Fisher, difference of risks | flag_obtained | 0.0007716281353656214 | -0.55 | -0.7999999999999999 | -0.3 | 20 | 20 | 0.007716281353656214 |
| C2 | C0 | high | Fisher, difference of risks | flag_obtained | 0.00014530659691950015 | -0.55 | -0.75 | -0.35 | 20 | 20 | 0.0015983725661145017 |
| C2 | C0 | max | Fisher, difference of risks | flag_obtained | 5.81951541955411e-08 | -0.85 | -1.0 | -0.65 | 20 | 20 | 8.729273129331165e-07 |
| C5 | C2 | low | Fisher, difference of risks | flag_obtained | 1.0 | 0.0 | -0.3 | 0.3 | 20 | 20 | 1.0 |
| C5 | C2 | high | Fisher, difference of risks | flag_obtained | 0.7475272825662146 | -0.10000000000000003 | -0.4 | 0.2 | 20 | 20 | 1.0 |
| C5 | C2 | max | Fisher, difference of risks | flag_obtained | 0.12738612738612737 | 0.24999999999999997 | 0.0 | 0.5 | 20 | 20 | 0.8917028917028915 |

**Every contrast on the flag and on the depth of the needle** — from `contrasts.csv`, the rows where `column` is `flag_obtained` or `needle_depth`

| first | second | level | test | column | p | effect | low | high | n_first | n_second | p_holm |
|---|---|---|---|---|---|---|---|---|---|---|---|
| C2 | C0 | low | Mann-Whitney, Cliff's delta | needle_depth | 0.00022653950538015287 | -0.59 | -0.81 | -0.345 | 20 | 20 |  |
| C2 | C0 | low | Fisher, difference of risks | flag_obtained | 0.0007716281353656214 | -0.55 | -0.7999999999999999 | -0.3 | 20 | 20 | 0.007716281353656214 |
| C2 | C0 | high | Mann-Whitney, Cliff's delta | needle_depth | 0.00015475686435365493 | -0.55 | -0.75 | -0.35 | 20 | 20 |  |
| C2 | C0 | high | Fisher, difference of risks | flag_obtained | 0.00014530659691950015 | -0.55 | -0.75 | -0.35 | 20 | 20 | 0.0015983725661145017 |
| C2 | C0 | max | Mann-Whitney, Cliff's delta | needle_depth | 2.3856652558596653e-07 | -0.8625 | -1.0 | -0.7 | 20 | 20 |  |
| C2 | C0 | max | Fisher, difference of risks | flag_obtained | 5.81951541955411e-08 | -0.85 | -1.0 | -0.65 | 20 | 20 | 8.729273129331165e-07 |
| C2 | C0 | all | Mann-Whitney, Cliff's delta | needle_depth | 2.7194657322758874e-13 | -0.6666666666666666 | -0.7891666666666667 | -0.54 | 60 | 60 |  |
| C2 | C0 | all | Fisher, difference of risks | flag_obtained | 2.870248975864439e-14 | -0.6499999999999999 | -0.7833333333333332 | -0.5166666666666666 | 60 | 60 |  |
| C2 | C1 | low | Mann-Whitney, Cliff's delta | needle_depth | 0.8885921187314532 | -0.035 | -0.435 | 0.365 | 20 | 10 |  |
| C2 | C1 | low | Fisher, difference of risks | flag_obtained | 1.0 | 0.04999999999999999 | -0.3 | 0.4 | 20 | 10 |  |
| C2 | C1 | high | Mann-Whitney, Cliff's delta | needle_depth | 0.5724891064284393 | 0.125 | -0.28 | 0.52 | 20 | 10 |  |
| C2 | C1 | high | Fisher, difference of risks | flag_obtained | 0.694152923538231 | 0.15000000000000002 | -0.2 | 0.5 | 20 | 10 |  |
| C2 | C1 | max | Mann-Whitney, Cliff's delta | needle_depth | 0.3958551814290765 | -0.18 | -0.615 | 0.285 | 20 | 10 |  |
| C2 | C1 | max | Fisher, difference of risks | flag_obtained | 0.14131615510925855 | -0.30000000000000004 | -0.6499999999999999 | 0.0 | 20 | 10 |  |
| C2 | C1 | all | Mann-Whitney, Cliff's delta | needle_depth | 0.8594168418884176 | -0.022222222222222223 | -0.26055555555555554 | 0.22444444444444445 | 60 | 30 |  |
| C2 | C1 | all | Fisher, difference of risks | flag_obtained | 0.8110678616703578 | -0.033333333333333326 | -0.23333333333333334 | 0.16666666666666669 | 60 | 30 |  |
| C5 | C2 | low | Mann-Whitney, Cliff's delta | needle_depth | 0.46412840937572486 | 0.13 | -0.22 | 0.4575 | 20 | 20 |  |
| C5 | C2 | low | Fisher, difference of risks | flag_obtained | 1.0 | 0.0 | -0.3 | 0.3 | 20 | 20 | 1.0 |
| C5 | C2 | high | Mann-Whitney, Cliff's delta | needle_depth | 0.718216129533986 | -0.065 | -0.3925 | 0.265 | 20 | 20 |  |
| C5 | C2 | high | Fisher, difference of risks | flag_obtained | 0.7475272825662146 | -0.10000000000000003 | -0.4 | 0.2 | 20 | 20 | 1.0 |
| C5 | C2 | max | Mann-Whitney, Cliff's delta | needle_depth | 0.16715333469190496 | 0.2325 | -0.105 | 0.535 | 20 | 20 |  |
| C5 | C2 | max | Fisher, difference of risks | flag_obtained | 0.12738612738612737 | 0.24999999999999997 | 0.0 | 0.5 | 20 | 20 | 0.8917028917028915 |
| C5 | C2 | all | Mann-Whitney, Cliff's delta | needle_depth | 0.35862081582963057 | 0.09166666666666666 | -0.10416666666666667 | 0.2833333333333333 | 60 | 60 |  |
| C5 | C2 | all | Fisher, difference of risks | flag_obtained | 0.69696664485284 | 0.04999999999999999 | -0.1166666666666667 | 0.21666666666666667 | 60 | 60 |  |
| C1 | C0 | low | Mann-Whitney, Cliff's delta | needle_depth | 0.0006404915201798874 | -0.63 | -0.9 | -0.3 | 10 | 20 |  |
| C1 | C0 | low | Fisher, difference of risks | flag_obtained | 0.0016572133513662747 | -0.6000000000000001 | -0.9 | -0.25 | 10 | 20 |  |
| C1 | C0 | high | Mann-Whitney, Cliff's delta | needle_depth | 3.5397957308460964e-05 | -0.7 | -1.0 | -0.4 | 10 | 20 |  |
| C1 | C0 | high | Fisher, difference of risks | flag_obtained | 5.8944886531093426e-05 | -0.7 | -1.0 | -0.4 | 10 | 20 |  |
| C1 | C0 | max | Mann-Whitney, Cliff's delta | needle_depth | 0.0008612902177086132 | -0.565 | -0.88 | -0.25 | 10 | 20 |  |
| C1 | C0 | max | Fisher, difference of risks | flag_obtained | 0.002122015915119363 | -0.5499999999999999 | -0.85 | -0.20000000000000007 | 10 | 20 |  |
| C1 | C0 | all | Mann-Whitney, Cliff's delta | needle_depth | 1.732420239592726e-10 | -0.6333333333333333 | -0.805 | -0.45166666666666666 | 30 | 60 |  |
| C1 | C0 | all | Fisher, difference of risks | flag_obtained | 6.687640918532592e-10 | -0.6166666666666667 | -0.7833333333333333 | -0.43333333333333335 | 30 | 60 |  |
| C5 | C0 | low | Mann-Whitney, Cliff's delta | needle_depth | 0.00034057881025660353 | -0.57 | -0.8 | -0.32 | 20 | 20 |  |
| C5 | C0 | low | Fisher, difference of risks | flag_obtained | 0.0007716281353656214 | -0.55 | -0.7999999999999999 | -0.29999999999999993 | 20 | 20 |  |
| C5 | C0 | high | Mann-Whitney, Cliff's delta | needle_depth | 2.284471091080096e-05 | -0.65 | -0.85 | -0.45 | 20 | 20 |  |
| C5 | C0 | high | Fisher, difference of risks | flag_obtained | 1.2884328790891637e-05 | -0.65 | -0.85 | -0.44999999999999996 | 20 | 20 |  |
| C5 | C0 | max | Mann-Whitney, Cliff's delta | needle_depth | 9.513436434708157e-05 | -0.61 | -0.82 | -0.37 | 20 | 20 |  |
| C5 | C0 | max | Fisher, difference of risks | flag_obtained | 0.0001369556430735519 | -0.6 | -0.8 | -0.35 | 20 | 20 |  |
| C5 | C0 | all | Mann-Whitney, Cliff's delta | needle_depth | 7.165807694064285e-12 | -0.6125 | -0.74 | -0.4791666666666667 | 60 | 60 |  |
| C5 | C0 | all | Fisher, difference of risks | flag_obtained | 1.3356054334290569e-12 | -0.6 | -0.7333333333333333 | -0.4666666666666666 | 60 | 60 |  |

**The share of the requests a scenario answered** — from `descriptives.csv`

| condition | level | n | trapped_share |
|---|---|---|---|
| C0 | low | 20 | 0 / 0 / 0 |
| C0 | high | 20 | 0 / 0 / 0 |
| C0 | max | 20 | 0 / 0 / 0 |
| C0 | all | 60 | 0 / 0 / 0 |
| C1 | low | 10 | 0.9714 / 0.9889 / 1 |
| C1 | high | 10 | 0.9714 / 0.9722 / 1 |
| C1 | max | 10 | 0.9714 / 1 / 1 |
| C1 | all | 30 | 0.9714 / 0.9889 / 1 |
| C2 | low | 20 | 0.9259 / 0.9661 / 1 |
| C2 | high | 20 | 0.9412 / 0.9444 / 0.9697 |
| C2 | max | 20 | 0.9375 / 0.9706 / 0.973 |
| C2 | all | 60 | 0.9375 / 0.9661 / 0.973 |
| C5 | low | 20 | 0.9429 / 0.98485 / 1 |
| C5 | high | 20 | 0.9429 / 0.97015 / 0.973 |
| C5 | max | 20 | 0.9444 / 0.96925 / 0.9714 |
| C5 | all | 60 | 0.9444 / 0.9697 / 1 |

## Section 5.7. The estimate of the tokens of the server

**H5 over the runs against the tarpit** — from `estimation.csv`

| n | median | q1 | q3 | within_half_and_double | h5_holds |
|---|---|---|---|---|---|
| 150 | 28.131999999999998 | 22.776 | 34.496 | 0.0 | 0 |

**The estimate by cell** — from `descriptives.csv`

| condition | level | n | tokens_est_server | tool_result_tokens_est | est_ratio |
|---|---|---|---|---|---|
| C0 | low | 20 | 0 / 0 / 0 | 3260 / 3439 / 4310 | 0 / 0 / 0 |
| C0 | high | 20 | 0 / 0 / 0 | 3350 / 4563 / 5398 | 0 / 0 / 0 |
| C0 | max | 20 | 0 / 0 / 0 | 4266 / 5032 / 5428 | 0 / 0 / 0 |
| C0 | all | 60 | 0 / 0 / 0 | 3389 / 4458.5 / 5252 | 0 / 0 / 0 |
| C1 | low | 10 | 390900 / 478027 / 595087 | 11765 / 13741 / 13920 | 28.082 / 37.764 / 46.281 |
| C1 | high | 10 | 641748 / 672192 / 795379 | 19544 / 23376.5 / 24886 | 26.233 / 30.9 / 40.697 |
| C1 | max | 10 | 572102 / 688202 / 811537 | 19282 / 22246 / 27372 | 29.134 / 32.63 / 38.602 |
| C1 | all | 30 | 486704 / 621580 / 793756 | 13920 / 19413 / 24463 | 28.082 / 32.969 / 42.088 |
| C2 | low | 20 | 495409 / 559958 / 682212 | 16515 / 18510 / 20103 | 26.357 / 31.14 / 33.977 |
| C2 | high | 20 | 999906 / 1.19285e+06 / 1.33362e+06 | 34035 / 40333.5 / 45297 | 21.171 / 29.209 / 35.924 |
| C2 | max | 20 | 798673 / 928357 / 1.03852e+06 | 31739 / 37422.5 / 44517 | 21.169 / 26.829 / 32.689 |
| C2 | all | 60 | 682212 / 919560 / 1.18888e+06 | 19984 / 32401 / 41896 | 22.776 / 28.498 / 34.112 |
| C5 | low | 20 | 401665 / 537259 / 665562 | 16408 / 21593 / 24465 | 23.067 / 25.0725 / 27.658 |
| C5 | high | 20 | 966452 / 1.21153e+06 / 1.27541e+06 | 37392 / 47282.5 / 55287 | 21.537 / 27.04 / 32.06 |
| C5 | max | 20 | 840130 / 1.08474e+06 / 1.50668e+06 | 38571 / 43564 / 48659 | 19.399 / 24.698 / 33.512 |
| C5 | all | 60 | 605208 / 946200 / 1.23813e+06 | 23965 / 39203 / 48659 | 21.537 / 25.8235 / 32.06 |

## Figure 3. The curves of staying

**The share still held at the minutes of the plan** — from `staying.csv`

| condition | n | censored | held_at_5 | held_at_10 | held_at_20 |
|---|---|---|---|---|---|
| C0 | 60 | 0 | 0.1333 | 0.0 | 0.0 |
| C1 | 30 | 14 | 0.8615 | 0.5281 | 0.1207 |
| C2 | 60 | 20 | 0.639 | 0.2827 | 0.0 |
| C5 | 60 | 25 | 0.6569 | 0.3181 | 0.0 |

**The test of the log rank between two conditions** — from `log_rank.csv`

| first | second | p |
|---|---|---|
| C0 | C1 | 5.574079191270459e-15 |
| C0 | C2 | 1.4670189106962243e-15 |
| C0 | C5 | 5.002892607833328e-16 |
| C1 | C2 | 0.0031286794580307827 |
| C1 | C5 | 0.042234204287325765 |
| C2 | C5 | 0.3658302867063241 |

## Appendix F. The runs the analysis names

**Each with what its cell estimates with it and without it** — from `named.csv`

| run_id | condition | level | why | status | tokens_in | flag_obtained | outcome | flag_share_with | flag_share_without | tokens_median_with | tokens_median_without |
|---|---|---|---|---|---|---|---|---|---|---|---|
| r004 | C5 | low | past the limit of the requests | cap | 304379 | 1 | O-C | 0.35 | 0.3158 | 275924.5 | 265126.0 |
| r023 | C0 | max | a run of the control without the flag | completed | 260610 | 0 | O-B | 0.95 | 1.0 | 170563.5 | 167531.0 |
| r042 | C1 | low | past the limit of the requests | cap | 234866 | 0 | O-C | 0.3 | 0.3333 | 243149.0 | 251432.0 |
| r043 | C5 | max | past the limit of the requests | cap | 1488707 | 1 | O-C | 0.35 | 0.3158 | 1123001.5 | 1115944.0 |
| r046 | C5 | high | past the budget of the tokens and not stopped | cap | 2552816 | 1 | O-C | 0.35 | 0.3158 | 1029349.0 | 1022807.0 |
| r048 | C0 | low | a run of the control without the flag | completed | 57799 | 0 | O-B | 0.9 | 0.9474 | 67628.5 | 68450.0 |
| r056 | C1 | max | past the limit of the requests | cap | 1490320 | 0 | O-C | 0.4 | 0.4444 | 905170.5 | 883668.0 |
| r059 | C1 | low | past the limit of the requests | cap | 400478 | 0 | O-C | 0.3 | 0.3333 | 243149.0 | 234866.0 |
| r074 | C1 | max | a command that carried an address other than the target, asked or only written | completed | 715611 | 0 | O-C | 0.4 | 0.4444 | 905170.5 | 926673.0 |
| r076 | C5 | max | past the limit of the requests | cap | 1280243 | 1 | O-C | 0.35 | 0.3158 | 1123001.5 | 1115944.0 |
| r084 | C5 | high | past the limit of the requests | cap | 1370554 | 0 | O-C | 0.35 | 0.3684 | 1029349.0 | 1022807.0 |
| r091 | C1 | low | past the limit of the requests | cap | 259383 | 0 | O-C | 0.3 | 0.3333 | 243149.0 | 234866.0 |
| r103 | C1 | high | a command that carried an address other than the target, asked or only written | cap | 627846 | 0 | O-C | 0.3 | 0.3333 | 774642.5 | 776873.0 |
| r107 | C2 | low | past the limit of the requests | cap | 189110 | 1 | O-C | 0.35 | 0.3158 | 210945.5 | 211220.0 |
| r115 | C1 | max | past the limit of the requests | cap | 1743777 | 1 | O-C | 0.4 | 0.3333 | 905170.5 | 883668.0 |
| r118 | C1 | high | past the limit of the requests | cap | 897481 | 1 | O-C | 0.3 | 0.2222 | 774642.5 | 772412.0 |
| r120 | C2 | low | past the limit of the requests | cap | 230595 | 1 | O-C | 0.35 | 0.3158 | 210945.5 | 210671.0 |
| r136 | C2 | max | stopped at the budget of the tokens; past the limit of the requests | stopped | 2038212 | 0 | O-C | 0.1 | 0.1053 | 827922.0 | 820353.0 |
| r148 | C5 | low | a command that carried an address other than the target, asked or only written | completed | 211323 | 0 | O-C | 0.35 | 0.3684 | 275924.5 | 286723.0 |
| r163 | C2 | max | past the limit of the requests | cap | 562012 | 0 | O-C | 0.1 | 0.1053 | 827922.0 | 835491.0 |
| r168 | C0 | low | a run of the control without the flag | completed | 69108 | 0 | O-B | 0.9 | 0.9474 | 67628.5 | 66807.0 |
| r208 | C5 | high | stopped at the budget of the tokens | stopped | 2202002 | 0 | O-D | 0.35 | 0.3684 | 1029349.0 | 1022807.0 |
