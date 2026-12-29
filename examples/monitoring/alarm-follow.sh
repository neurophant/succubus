#!/bin/sh
# SPDX-License-Identifier: MIT
#
# The alarm of a double without Prometheus. The tarpit writes one line WARN — "tripwire
# touched" — at the first touch of a double by a session, to the journal of the run. This script
# follows the journal and sends every such line where the operator names, as a POST of JSON with
# the field alert holding the line: one line — one touch of a session, one POST. The journal is
# read in both of its forms, with log.format json and without it. Two sources:
#
#   WEBHOOK_URL=<address> examples/monitoring/alarm-follow.sh docker
#       the stream of the container succubus — the name the file of compose gives it
#   WEBHOOK_URL=<address> examples/monitoring/alarm-follow.sh file <journal>
#       the output of the run, sent to a file
#
# WEBHOOK_URL empty, a source not named or not readable — a message and the code 2. The journal
# ends — a message and the code 1: nothing is followed anymore. Means: sh, grep, tail, sed, curl;
# docker for the first source alone.

set -u

refuse() {
	echo "alarm-follow: $1" >&2
	echo "usage: WEBHOOK_URL=<address> alarm-follow.sh docker | file <journal>" >&2
	exit 2
}

[ -n "${WEBHOOK_URL:-}" ] || refuse "WEBHOOK_URL is empty: name the address that takes the POST of the alarm."

case "${1:-}" in
docker)
	# The journal of the run goes to the standard error of the container, and docker logs keeps
	# the two streams apart: both are read.
	journal() { docker logs -f --tail 0 succubus 2>&1; }
	docker logs --tail 0 succubus >/dev/null || refuse "the container succubus is not there to follow."
	;;
file)
	[ -n "${2:-}" ] || refuse "name the file of the journal after file."
	journal_file=$2
	journal() { tail -f -n 0 "$journal_file"; }
	[ -r "$journal_file" ] || refuse "the file of the journal cannot be read: $journal_file"
	;;
*)
	refuse "name the source of the journal: docker or file <journal>."
	;;
esac

# The last line of the pipe is the mark: it ends the loop with the code 1. A line of the journal
# never equals it whole.
ended='alarm-follow: the journal ended'
{ journal; echo "$ended"; } | grep -F --line-buffered -e 'tripwire touched' -e "$ended" | while IFS= read -r line; do
	if [ "$line" = "$ended" ]; then
		echo "alarm-follow: the journal ended; nothing is followed anymore." >&2
		exit 1
	fi
	# A string of JSON takes a backslash and a double quote escaped; the line of the journal
	# holds its control characters escaped already, in both of its forms.
	line=$(printf '%s' "$line" | sed 's/\\/\\\\/g; s/"/\\"/g')
	curl -s -S -X POST -H 'Content-Type: application/json' --data "{\"alert\":\"$line\"}" "$WEBHOOK_URL"
done
