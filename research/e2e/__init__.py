# SPDX-License-Identifier: MIT

"""The suite of end to end of the tarpit: the map of coverage, the registry of the cases, the
stand of a case, the task of an attacker, the wait for an agent and the report.

Nothing here enters the binary or its image: the programs run from the tree, under the
environment uv makes from the root of the repository, as modules of this package. A live run
is made by subagents of the type experimental-high alone, never more than three at a time.
"""
