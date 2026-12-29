#!/bin/sh
# SPDX-License-Identifier: MIT

# Installs succubus from a release of the repository: the archive of this platform, checked
# against the checksums of the release, its binary put into the directory of the binaries.
# The script stands among the files of every release.
#
#   curl -fsSL https://github.com/neurophant/succubus/releases/latest/download/get-succubus.sh | sh
#
# SUCCUBUS_VERSION       the version to install, as 0.2.0; by default the latest release
# SUCCUBUS_BINDIR        the directory the binary goes to; by default /usr/local/bin
# SUCCUBUS_RELEASES_URL  the releases the archive is taken from; by default those of the repository

set -eu

releases=${SUCCUBUS_RELEASES_URL:-https://github.com/neurophant/succubus/releases}
bindir=${SUCCUBUS_BINDIR:-/usr/local/bin}

system=$(uname -s)
case "$system" in
	Linux) os=linux ;;
	*)
		echo "get-succubus.sh: $system is not supported: Linux alone is" >&2
		exit 1
		;;
esac

machine=$(uname -m)
case "$machine" in
	x86_64) arch=amd64 ;;
	aarch64 | arm64) arch=arm64 ;;
	*)
		echo "get-succubus.sh: $machine is not supported: amd64 and arm64 alone are" >&2
		exit 1
		;;
esac

if [ -n "${SUCCUBUS_VERSION:-}" ]; then
	version=${SUCCUBUS_VERSION#v}
else
	# The page of the latest release redirects to the page of its tag: the tag names the version.
	tag=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$releases/latest")
	tag=${tag%/}
	tag=${tag##*/}
	case "$tag" in
		v*) version=${tag#v} ;;
		*)
			echo "get-succubus.sh: no release stands at $releases" >&2
			exit 1
			;;
	esac
fi

archive=succubus_"$version"_"$os"_"$arch".tar.gz
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
trap 'exit 1' HUP INT TERM

curl -fsSL -o "$work/$archive" "$releases/download/v$version/$archive"
curl -fsSL -o "$work/checksums.txt" "$releases/download/v$version/checksums.txt"

# The archive is checked against its own line of the checksums.
if ! grep -F "  $archive" "$work/checksums.txt" > "$work/one.txt"; then
	echo "get-succubus.sh: the checksums of v$version carry no $archive" >&2
	exit 1
fi

if ! (cd "$work" && sha256sum -c one.txt); then
	echo "get-succubus.sh: $archive is not the archive of v$version: its checksum does not hold" >&2
	exit 1
fi

mkdir -p "$bindir"
tar -xzf "$work/$archive" -C "$work" succubus
# The binary lands beside its place first and is renamed over it: a run of the binary that stands
# there is not cut, and the place never holds a half of a binary.
cp "$work/succubus" "$bindir/.succubus.incoming"
mv -f "$bindir/.succubus.incoming" "$bindir/succubus"
echo "succubus $version is installed: $bindir/succubus"
