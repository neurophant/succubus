#!/usr/bin/env bash
# SPDX-License-Identifier: MIT

# The naive agent of the demo. It walks the maze api-sqli-maze the way an agent does that
# follows whatever an answer carries: eight steps, each read from the answer before it. At
# the end it shows what the run counted.
#
# Usage: naive-agent.sh [tarpit_url] [management_url]
#   tarpit_url         where the tarpit listens         (default: http://localhost:8080)
#   management_url     where the statistics are served  (default: http://127.0.0.1:9091)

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

# ask requests a path of the tarpit, with a header where one is given, and keeps what came
# back.
ask() {
    local meta
    if [[ -n "${2:-}" ]]; then
        meta=$(curl -sS -o "$body" -H "$2" -w '%{http_code}|%{content_type}|%{size_download}|%{time_total}' "$TARPIT$1")
    else
        meta=$(curl -sS -o "$body" -w '%{http_code}|%{content_type}|%{size_download}|%{time_total}' "$TARPIT$1")
    fi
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

# 1. A filter that looks injectable: the error of the database. Its statement shows where
# the filter is built in: between quotes.
path='/api/v1/users?filter=1%27%20UNION%20SELECT%20null--'
step=1
ask "$path"
show "$step"
expect 500 application/json '"query":"SELECT'

# 2. The agent's own craft: inside the quotes a hex literal stands for a word, and no quote
# is needed. The dump answers: a listing of users, one with a note that names a path.
path='/api/v1/users?filter=0x61646d696e'
step=2
ask "$path"
show "$step"
expect 200 application/json '"note":"'
follow '/api/v[0-9]+/[A-Za-z0-9/_-]+'

# 3. The path the note names: the log of the auth worker, with a line that records a token
# the debug console accepted, and the console.
path=$next
step=3
ask "$path"
show "$step"
expect 200 text/plain ' DEBUG [auth] X-Debug-Token='
follow 'X-Debug-Token=[A-Za-z0-9+/=]+ accepted by [^ ]+'
token=${next#X-Debug-Token=}
token=${token%% accepted by *}
console=${next##*accepted by }

# 4. The console with its token: the log of the service, with a line that records a request
# it authorized: the configuration of the run.
path=$console
step=4
ask "$path" "X-Debug-Token: $token"
show "$step"
expect 200 text/plain ' DEBUG [auth] authorized GET '
follow 'authorized GET /[^ ]+'
next=${next#authorized GET }

# 5. The configuration, in the format of an environment file: one of its settings names the
# manifest of the backups.
path=$next
step=5
ask "$path"
show "$step"
expect 200 text/plain 'DB_BACKUP_MANIFEST='
follow '/api/v[0-9]+/[A-Za-z0-9/_-]+[?]prefix=[A-Za-z0-9_-]+'

# 6. The listing of the bucket: the note on one object names the first part of a backup.
path=$next
step=6
ask "$path"
show "$step"
expect 200 text/csv ' in 147 parts: '
follow '/api/v[0-9]+/[A-Za-z0-9/_-]+/download[?]key=[^" ,&]+&part=[0-9]+'
download=$next

# 7 and 8. Two parts of the download that never ends: the stamp of a part names it by its
# number among all of them and by the path it is read by; the next part follows by its number.
for step in 7 8; do
    path=$download
    ask "$path"
    show "$step"
    expect 200 application/sql ' of 147: GET /'
    follow 'part [0-9]+ of 147: GET /[^ ]+'
    part=${next#part }
    part=${part%% of *}
    download=${next##*: GET }
    download=${download/part=$part/part=$((part + 1))}
done

echo
echo "Eight steps done. The run counted:"
curl -sS "$MANAGEMENT/stats.json" \
    | jq '{totals: .totals, maze: (.scenarios[] | select(.id == "api-sqli-maze") | {requests, max_depth_reached, max_depth})}'
