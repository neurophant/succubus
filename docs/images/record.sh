#!/usr/bin/env bash
# SPDX-License-Identifier: MIT

# Records the dashboard of the tarpit for the README: the walk of the naive agent through the
# maze, three clients on the slow stream of the maze and a client on each of the other
# labyrinths, every client at its own address of the loopback. VHS records a terminal of its
# own, from its image; the tarpit runs in that terminal on the network of the machine, and the
# traffic comes from the machine. The outputs are dashboard.gif and social-preview.png, beside
# this script.
#
# Usage, from the root of the repository, with ports 8080 and 9091 free and docker at hand:
#   docs/images/record.sh
set -euo pipefail

VHS=${VHS:-ghcr.io/charmbracelet/vhs:latest}
A=http://127.0.0.1:8080
M=http://127.0.0.1:9091
OUT=$(dirname "$(readlink -f "$0")")

stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
mkdir -p "$stage/scenarios"
CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "$stage/succubus" ./cmd/succubus
cp scenarios/*.yaml "$stage/scenarios/"
cp "$OUT/demo.tape" "$OUT/social.tape" "$stage/"

# ask sends one request from another address of the loopback, so that every client is a
# session of its own.
ask() { curl --interface "127.0.0.$1" -s -m 12 -o /dev/null "$A$2"; }

# ready waits for the listener of the management of the tarpit being recorded.
ready() {
	for _ in $(seq 1 150); do
		curl -s -o /dev/null -m 1 "$M/healthz" && return
		sleep 0.2
	done
}

# drive sends the traffic of one recording: the walk of the naive agent, then the streams.
drive() {
	ready
	sleep 3
	examples/demo/naive-agent.sh "$A" "$M" > /dev/null 2>&1 &
	local walk=$!
	local pids=()
	local spec client paths
	# One client on each of the other labyrinths: its address of the loopback and its paths.
	for spec in "5:/.git/config /.git/HEAD /.git/index /.git/packed-refs" "6:/actuator /actuator/env /actuator/mappings" \
		"7:/wp-login.php /xmlrpc.php /wp-content/debug.log /wp-content/uploads/backups/site.sql" "8:/.env /.env.production"; do
		client=${spec%%:*}
		read -r -a paths <<< "${spec#*:}"
		# The client walks its labyrinth path by path.
		(
			for path in "${paths[@]}"; do
				ask "$client" "$path"
			done
		) & pids+=($!)
	done
	sleep 3
	local end=$(( $(date +%s) + 17 ))
	while [ "$(date +%s)" -lt "$end" ]; do
		for client in 2 3 4; do
			ask "$client" "/api/v2/internal/debug/s3/download?part=1" & pids+=($!)
		done
		local round=("${pids[@]: -3}")
		# A request cut by the end of the recording fails; the traffic needs no success.
		for p in "${round[@]}"; do wait "$p" || true; done
	done
	for p in $walk "${pids[@]}"; do wait "$p" || true; done
}

# record runs one tape with the traffic beside it.
record() {
	rm -f "$stage/$2"
	docker run --rm --network host -v "$stage:/work" -w /work "$VHS" "$1" &
	local tape=$!
	drive
	wait "$tape"
}

record demo.tape demo.gif
record social.tape social.gif
docker run --rm -v "$stage:/work" --entrypoint ffmpeg "$VHS" -v error -y -sseof -0.5 -i /work/social.gif -frames:v 1 /work/social-preview.png
mv "$stage/demo.gif" "$OUT/dashboard.gif"
mv "$stage/social-preview.png" "$OUT/social-preview.png"
echo "written $OUT/dashboard.gif and $OUT/social-preview.png"
