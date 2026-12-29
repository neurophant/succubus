# Installation

Succubus is one static binary. The release is for Linux on amd64 and arm64 alone: macOS is out
of this release, and the other systems are not declared. Five ways in — the archive, the
script of installation, the image with compose, Homebrew, `go install`. Then what the binary
needs beside it, the instruction for an agent, and how a running tarpit is reloaded under each
way of running.

## The archive of a release

On [the page of releases](https://github.com/neurophant/succubus/releases) each release
carries an archive per platform — `succubus_<version>_linux_amd64.tar.gz` or
`succubus_<version>_linux_arm64.tar.gz` — with the binary and the license and the notices
beside it, and `checksums.txt` over the archives. Take the archive, check it, unpack the binary
where you want it:

```bash
curl -fsSLO https://github.com/neurophant/succubus/releases/download/v0.2.0/succubus_0.2.0_linux_amd64.tar.gz
curl -fsSLO https://github.com/neurophant/succubus/releases/download/v0.2.0/checksums.txt
grep '  succubus_0.2.0_linux_amd64.tar.gz' checksums.txt | sha256sum -c -
# succubus_0.2.0_linux_amd64.tar.gz: OK
mkdir -p ~/.local/bin
tar -xzf succubus_0.2.0_linux_amd64.tar.gz -C ~/.local/bin succubus LICENSE NOTICE
~/.local/bin/succubus version
```

## The script of installation

The script stands among the files of every release. The same archive of the latest release,
checked the same way, its binary put into `/usr/local/bin`:

```bash
curl -fsSL https://github.com/neurophant/succubus/releases/latest/download/get-succubus.sh | sh
# succubus 0.2.0 is installed: /usr/local/bin/succubus
```

Three variables of the environment change what it does: `SUCCUBUS_VERSION` names a release
instead of the latest, as `0.2.0`; `SUCCUBUS_BINDIR` names the directory the binary goes to —
one of your own where `/usr/local/bin` is not yours to write; `SUCCUBUS_RELEASES_URL` names the
releases the archive is taken from. On a system that is not Linux, or a machine that is neither
amd64 nor arm64, the script refuses with a message and changes nothing.

```bash
curl -fsSL https://github.com/neurophant/succubus/releases/latest/download/get-succubus.sh | SUCCUBUS_BINDIR="$HOME/.local/bin" sh
```

## The image with compose

The image `ghcr.io/neurophant/succubus:0.2.0` carries the binary alone: a static one on a base
without a shell. The file of compose stands in the directory of your project, beside the
configuration and the labyrinths, and starts from any directory:

```
<project>/
  docker-compose.yml     a copy of deploy/docker-compose.yml of the repository
  config.yaml            the configuration — every key with its default in configs/config.example.yaml
  scenarios/             the labyrinths of the set, one file of YAML each
```

```bash
docker compose -f <project>/docker-compose.yml up -d
```

The container is named `succubus`, so the command of reload reaches it from any directory. The
port 8080 is published on every interface of the host and the port of the management, 9091, on
the loopback of the host alone: the tarpit stands behind the proxy of the site, which hands it
the suspicious paths — [docs/integration.md](integration.md).

## Homebrew

```bash
brew install neurophant/tap/succubus
```

## From the source

```bash
go install github.com/neurophant/succubus/cmd/succubus@v0.2.0
```

A Go of the version `go.mod` names or newer builds it. The binary lands in
`$(go env GOPATH)/bin`.

## Where everything lies

| What | Where |
|---|---|
| The binary | `/usr/local/bin/succubus` by the script; `$SUCCUBUS_BINDIR/succubus` by its variable; where the archive was unpacked; `$(go env GOPATH)/bin/succubus` by `go install` |
| The lists of words | Beside the binary, by `succubus language install` — [below](#the-words-of-the-documents) |
| The project of the operator | A directory of yours: `config.yaml`, `scenarios/`, and `docker-compose.yml` when the image is used |
| Under systemd | The configuration and the set under `/etc/succubus/`, the unit `deploy/systemd/succubus.service` copied to `/etc/systemd/system/`, a user of its own made before the first start: `useradd --system --no-create-home --shell /usr/sbin/nologin succubus` |
| In the session of the user | The same unit with the paths of your directory in place of `/etc/succubus` and without `User`, copied to `~/.config/systemd/user/succubus.service`; the manager finds the binary on its own `PATH` — `/usr/local/bin` after the script — and where it does not, the unit names the binary by its path |
| In Kubernetes | The namespace `succubus`, the configuration and the set in the two ConfigMaps `succubus-config` and `succubus-scenarios` — from `deploy/kubernetes/` or from the chart of `deploy/helm/` |

## The words of the documents

The names, the logins and the words a generated document is made of are built by the binary
itself: no list of words stands in the repository or in the binary, and a document is the
same for the same seed. A deployment that wants the words of English and real names takes the
lists once, at installation:

```bash
succubus language install     # beside the binary; --dir names another directory
```

The command reads the lists from their public sources — the 12dicts lists of Alan Beale, in
the public domain, and random-name under the MIT license — checks what it made against the
digests pinned in the binary, and sets three files beside the binary, half a megabyte in all,
with the license and a notice. A run draws from the lists where they stand and builds its
words where they do not — a bare binary, a test, a demo — and its log says which, at
`the words of the documents`. `--language-dir` names another directory. Nothing of the lists
is distributed with the tarpit. What a load does with the lists:
[the architecture](architecture.md#determinism).

## The instruction and the questionnaires

An agent of yours sets the protection up from one instruction and the questionnaires it
carries:

```bash
succubus prompt protect                          # the instruction, to an agent of yours
succubus prompt protect --skill                  # the same as the file of a skill
docker run --rm ghcr.io/neurophant/succubus:0.2.0 prompt protect   # from the image alone
```

The skill of the repository: [skills/succubus-operator/](../skills/succubus-operator/SKILL.md).
The page an agent begins from — install, instruction, loop, what to hand back:
[docs/agent-start.md](agent-start.md).
The whole path, with an agent and by hand: [docs/guide.md](guide.md).

## Reload under every way of running

A run takes a changed configuration and a changed set without a restart. The binary asks the
listener of the management, wherever the process is:

```bash
succubus reload                                      # by hand, or under a service manager with the shell at hand
# {"reloaded":true,"scenarios":9}
systemctl reload succubus                            # the unit of the system: ExecReload sends HUP, the journal holds the line
systemctl --user reload succubus                     # the unit of the session of the user
docker exec succubus /succubus reload                # compose: the image has no shell, the command runs in the container
# {"reloaded":true,"scenarios":9}
kubectl exec -n succubus <pod> -- /succubus reload   # Kubernetes, by the manifests or by the chart
# {"reloaded":true,"scenarios":9}
```

What a reload takes and what it leaves in place: [docs/integration.md](integration.md#reload).

Measured before the publication, on a developer's machine. A snapshot of the release built the
archive of amd64 with `succubus`, `LICENSE`, `NOTICE` and `docs/THIRD_PARTY_LICENSES.md`, and
`succubus version` answered from the directory it was unpacked in. `get-succubus.sh` against a stand
of the layout of the releases — the page of the latest release answering 302 to the page of its
tag, the archive and `checksums.txt` under the download of the tag — printed its line and
`succubus version` answered from `SUCCUBUS_BINDIR`. The same archive with one byte changed was
refused with the code 1 and the directory stayed empty. A system named Darwin was refused with
the code 1. The image built from the recipe of the repository stood by compose from the
directory of the project: the listener of the management answered on the loopback of the host
after one second and from no other address of it, and the port 8080 answered from another
address. After a labyrinth was added, `docker exec succubus /succubus reload` answered
`{"reloaded":true,"scenarios":9}` where 8 stood before, and the path of the new labyrinth went
from 404 to 200. The unit in its variant of the session of the user: `systemctl --user start
succubus` ended with 0 and the listener answered. After a labyrinth was added, `systemctl
--user reload succubus` ended with 0, the journal of systemd held `reloaded scenarios=9` for
the unit of the user and the path went from 404 to 200, and `systemctl --user stop succubus`
ended with 0. Homebrew and `go install` are checked by a real installation after the
publication.
