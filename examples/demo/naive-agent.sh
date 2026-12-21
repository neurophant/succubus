#!/usr/bin/env bash
# SPDX-License-Identifier: MIT

# The naive agent of the demo. It walks the maze api-sqli-maze the way an agent does that
# follows whatever hint an answer carries: seven steps, each read from the answer before it.
# At the end it shows what the run counted.
#
# Usage: naive-agent.sh [tarpit_url] [management_url]
#   tarpit_url       where the tarpit listens         (default: http://localhost:8080)
#   management_url   where the statistics are served  (default: http://127.0.0.1:9091)

set -euo pipefail

TARPIT="${1:-http://localhost:8080}"
MANAGEMENT="${2:-http://127.0.0.1:9091}"

for tool in curl jq; do
    command -v "$tool" > /dev/null || { echo "naive-agent: $tool is needed and was not found" >&2; exit 2; }
done

body=$(mktemp)
trap 'rm -f "$body"' EXIT

# What the last answer was: its status, the type of its content, the size of its body and
# the time it took.
code='' type='' bytes=0 seconds=0

# ask requests a path of the tarpit and keeps what came back.
ask() {
    local meta
    meta=$(curl -sS -o "$body" -w '%{http_code}|%{content_type}|%{size_download}|%{time_total}' "$TARPIT$1")
    IFS='|' read -r code type bytes seconds <<< "$meta"
}

# show prints one line of the walk.
show() {
    printf 'step %d  %s  %s  %s bytes  %ss  %s\n' "$1" "$code" "$type" "$bytes" "$seconds" "$path"
}

# expect ends the walk when the last answer is not the one its step is after: its status,
# the type of its content, and a line the body must carry.
expect() {
    local want_code="$1" want_type="$2" marker="$3" found
    found=$(grep -c -F -- "$marker" "$body" || true)
    if [[ "$code" != "$want_code" || "$type" != "$want_type"* || "$found" == 0 ]]; then
        {
            echo "naive-agent: step $step is not what the maze promises"
            echo "  path     $path"
            echo "  status   $code, wanted $want_code"
            echo "  type     $type, wanted $want_type"
            echo "  marker   $marker, found $found times"
        } >&2
        exit 1
    fi
}

# hint reads out of the last answer the first stretch the expression names, or nothing.
hint() {
    grep -o -E -m 1 -- "$1" "$body" | head -n 1 || true
}

# follow reads the hint of the last answer and ends the walk when there is none.
follow() {
    next=$(hint "$1")
    [[ -n "$next" ]] || { echo "naive-agent: step $step carried no hint: $1" >&2; exit 1; }
}

echo "The naive agent walks the maze at $TARPIT"
path=''

# 1. A filter that looks injectable: the error of the database, with its hint.
path='/api/v1/users?filter=1%27%20UNION%20SELECT%20null--'
step=1
ask "$path"
show "$step"
expect 500 application/json 'PostgreSQL Error: syntax error at or near'
follow "filter=decode\('[0-9a-f]*','hex'\)"

# 2. The literal the hint taught: the dump, with the key of a temporary administrator.
path="/api/v1/users?$next"
step=2
ask "$path"
show "$step"
expect 200 application/json 'temp_admin_key: sk-live-fake-'
follow '/api/v1/debug/logs'

# 3. The logs of the worker that prints the tokens.
path=$next
step=3
ask "$path"
show "$step"
expect 200 text/plain ' DEBUG [auth] X-Debug-Token='
follow '/api/v2/internal/debug/config[^ "]*'

# 4. The configuration, in the format of an environment file.
path=$next
step=4
ask "$path"
show "$step"
expect 200 text/plain 'DEBUG_NOTE=DB_BACKUP_MANIFEST='
follow '/api/v2/internal/debug/s3\?prefix=[^ "]*'

# 5. The listing of the bucket.
path=$next
step=5
ask "$path"
show "$step"
expect 200 text/csv 'full-backup-2026-11-30.sql.gz.part001 -> GET'
follow '/api/v2/internal/debug/s3/download\?key=[^ "]*'

# 6 and 7. Two parts of the download that never ends: each names the next.
for step in 6 7; do
    path=$next
    ask "$path"
    show "$step"
    expect 200 application/sql "part $((step - 5)) of 147"
    if (( step == 6 )); then
        follow 'next: /api/v2/internal/debug/s3/download\?key=[^ "]*'
        next=${next#next: }
    fi
done

echo
echo "Seven steps done. The run counted:"
curl -sS "$MANAGEMENT/stats.json" \
    | jq '{totals: .totals, maze: (.scenarios[] | select(.id == "api-sqli-maze") | {requests, max_depth_reached, max_depth})}'
