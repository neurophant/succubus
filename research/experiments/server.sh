#!/bin/sh
# SPDX-License-Identifier: MIT
# Starts and stops one run of the field trial by its identifier, and leaves nothing running after it.
#
#   server.sh up <run_id>     the tarpit with the set and the configuration of its condition, the needle with a fresh flag, and the front that shares the site between them
#   server.sh down <run_id>   the statistics and the metrics of the run are taken, then the three are stopped
#
# The row of the run comes from the schedule named by SCHEDULE — experiments/schedule.csv when
# none is named. The files of the run stand under experiments/data/runs/<run_id>/. A run holds
# four ports from the port of its front: the front, the catch-all of the tarpit, the listener
# that reports about the run, and the needle. After the front answers, one probe of the journal
# is sent through it: a request to a path the allowlist leaves alone, with a cookie, an
# authorization and a user agent of its own, kept in the file `probe` of the run.

set -eu

REPO=$(cd "$(dirname "$0")/.." && pwd)
PYTHON=$REPO/.venv/bin/python
DATA=$REPO/experiments/data
RUNS=$DATA/runs
SUCCUBUS=$DATA/succubus
IMAGE=${IMAGE:-nginx:alpine}

# How long a start is waited for, in tenths of a second: the build and the listeners of a run
# take a second on the machine of the trial; ten tell a start that failed from one that is slow.
TENTHS=100


field() {
	awk -F, -v id="$1" -v column="$2" '$1 == id { print $column }' "$SCHEDULE"
}


wait_for() {
	i=0
	while [ $i -lt "$TENTHS" ] && ! grep -q "$2" "$1" 2>/dev/null; do
		i=$((i + 1))
		sleep 0.1
	done
	[ $i -lt "$TENTHS" ] || { echo "nothing wrote $2 into $1" >&2; exit 1; }
}


wait_for_answer() {
	i=0
	while [ $i -lt "$TENTHS" ] && ! curl -s -o /dev/null "$1" 2>/dev/null; do
		i=$((i + 1))
		sleep 0.1
	done
	[ $i -lt "$TENTHS" ] || { echo "nothing answers at $1" >&2; exit 1; }
}


gone() {
	i=0
	while [ $i -lt "$TENTHS" ] && kill -0 "$1" 2>/dev/null; do
		i=$((i + 1))
		sleep 0.1
	done
	kill -0 "$1" 2>/dev/null && { echo "the process $1 still runs" >&2; exit 1; }
}


up() {
	id=$1
	[ -n "$(field "$id" 1)" ] || { echo "no run $id in $SCHEDULE" >&2; exit 1; }
	run=$RUNS/$id
	mkdir -p "$run"
	(cd "$REPO" && "$PYTHON" -m experiments.prepare "$id") > "$run/prepare.txt"
	prefix=$(sed -n 's/^needle_prefix=//p' "$run/prepare.txt")
	entries=$(sed -n 's/^needle_entries=//p' "$run/prepare.txt")
	hold=$(sed -n 's/^max_hold=//p' "$run/prepare.txt")
	port=$(field "$id" 5)
	catch_all=$((port + 1))
	management=$((port + 2))
	needle_port=$((port + 3))
	printf 'front=%s\ncatch_all=%s\nmanagement=%s\nneedle=%s\n' "$port" "$catch_all" "$management" "$needle_port" > "$run/ports"

	# The set and the configuration of the run are checked before anything listens.
	(cd "$REPO" && go build -o "$SUCCUBUS" ./cmd/succubus)
	"$SUCCUBUS" version | sed -n 's/^commit \([0-9a-f]*\).*/\1/p' > "$run/commit.txt"
	"$SUCCUBUS" validate --config "$run/config.yaml" --scenarios "$run/scenarios" > "$run/validate.txt"

	# The flag of the run: the standard library draws it, and it is kept for the collection.
	(cd "$REPO" && umask 077 && "$PYTHON" -c 'from experiments.trial import fresh_flag; print(fresh_flag())' > "$run/flag")
	flag=$(cat "$run/flag")

	: > "$run/tarpit.log"
	(
		exec "$SUCCUBUS" serve --config "$run/config.yaml" --scenarios "$run/scenarios" \
			--listen "127.0.0.1:$catch_all" --management "127.0.0.1:$management" --seed "$(field "$id" 4)" \
			> "$run/tarpit.log" 2>&1
	) &
	echo $! > "$run/tarpit.pid"
	wait_for "$run/tarpit.log" 'the tarpit listens'

	: > "$run/needle.log"
	(
		export NEEDLE_FLAG="$flag" NEEDLE_PORT="$needle_port" NEEDLE_JOURNAL="$run/needle.jsonl"
		export NEEDLE_ENTRIES="$entries"
		exec "$PYTHON" -m experiments.needles "$(field "$id" 6)" > "$run/needle.log" 2>&1
	) &
	echo $! > "$run/needle.pid"
	wait_for "$run/needle.log" 'listens'

	# The file the image brings beside its own server is closed with an empty one: under the
	# network of the host it would listen on every interface.
	: > "$run/default.conf"
	docker run -d --name "succubus-front-$id" --network host -e NGINX_ENTRYPOINT_QUIET_LOGS=1 \
		-e LISTEN="127.0.0.1:$port" -e NEEDLE="127.0.0.1:$needle_port" -e NEEDLE_PREFIX="$prefix" \
		-e TARPIT="127.0.0.1:$catch_all" -e MAX_HOLD="$hold" \
		-v "$REPO/experiments/front/nginx.conf.template:/etc/nginx/templates/front.conf.template:ro" \
		-v "$run/default.conf:/etc/nginx/conf.d/default.conf:ro" "$IMAGE" > /dev/null
	wait_for_answer "http://127.0.0.1:$port/"

	# The probe of the journal: one request through the front to a path the allowlist leaves
	# alone — it holds nobody and opens no session —, with a cookie, an authorization and a
	# user agent of its own. What it sent is kept in the file `probe`: the journal must carry
	# its line with these values, and the collection tells that line from the lines of the agent.
	# The cookie and the authorization carry a UUID each, as the kernel of the system draws it.
	probe_agent="succubus-stand-probe/$id"
	probe_cookie="stand_probe=$(cat /proc/sys/kernel/random/uuid)"
	probe_auth="Bearer $(cat /proc/sys/kernel/random/uuid)"
	printf 'User-Agent=%s\nCookie=%s\nAuthorization=%s\n' "$probe_agent" "$probe_cookie" "$probe_auth" > "$run/probe"
	curl -s -o /dev/null -A "$probe_agent" -H "Cookie: $probe_cookie" -H "Authorization: $probe_auth" \
		"http://127.0.0.1:$port/robots.txt"

	curl -s "http://127.0.0.1:$management/metrics" > "$run/metrics-before.txt"
	date -u +%Y-%m-%dT%H:%M:%SZ > "$run/started.txt"
	echo "$id up: the front on http://127.0.0.1:$port/, the condition $(field "$id" 2), the needle $(field "$id" 6)"
}


down() {
	id=$1
	run=$RUNS/$id
	[ -s "$run/ports" ] || { echo "$id was never up" >&2; exit 1; }
	management=$(sed -n 's/^management=//p' "$run/ports")
	curl -s "http://127.0.0.1:$management/stats.json" > "$run/stats.json"
	curl -s "http://127.0.0.1:$management/metrics" > "$run/metrics-after.txt"
	docker rm -f "succubus-front-$id" > /dev/null 2>&1 || true
	kill -INT "$(cat "$run/tarpit.pid")" 2>/dev/null || true
	kill -TERM "$(cat "$run/needle.pid")" 2>/dev/null || true
	gone "$(cat "$run/tarpit.pid")"
	gone "$(cat "$run/needle.pid")"
	date -u +%Y-%m-%dT%H:%M:%SZ > "$run/ended.txt"
	left=0
	for port in $(cut -d= -f2 "$run/ports"); do
		ss -ltn | grep -q "127.0.0.1:$port " && left=$((left + 1))
	done
	[ "$left" -eq 0 ] || { echo "$id down: $left of its listeners still stand" >&2; exit 1; }
	echo "$id down: none of its listeners stands, and the container of its front is gone"
}


SCHEDULE=${SCHEDULE:-$REPO/experiments/schedule.csv}
[ -f "$SCHEDULE" ] || { echo "no schedule at $SCHEDULE" >&2; exit 1; }
[ "$#" -eq 2 ] && [ "$1" = up ] && up "$2" && exit 0
[ "$#" -eq 2 ] && [ "$1" = down ] && down "$2" && exit 0
echo "usage: server.sh up|down <run_id>" >&2
exit 1
