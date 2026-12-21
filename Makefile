# Static analysis, tests with the race detector, coverage, vulnerabilities, licenses, headers —
# and for the programs of Python the environment they run under, the linter, the formatter, the
# checker of types and the tests.
.PHONY: ci cover headers headers-check licenses licenses-check lint lint-py test test-py test-race typecheck venv vet vulncheck

# A file a failed recipe produced is removed, not left in the tree.
.DELETE_ON_ERROR:

ci: vet lint cover vulncheck licenses-check headers-check lint-py typecheck test-py

# The static analysis reaches the module of the product and the module of the tool of
# calibration, which stands apart from it.
vet:
	go vet ./...
	cd tools/tokencheck && go vet ./...

lint:
	golangci-lint run
	cd tools/tokencheck && golangci-lint run

test:
	go test ./...

test-race:
	go test -race ./...

# The programs of Python run from the root of the repository, under the environment uv makes
# from pyproject.toml and uv.lock; the directories and the files of the configuration name
# what is reached.
venv:
	uv sync

lint-py: venv
	.venv/bin/ruff check .
	.venv/bin/ruff format --check .

typecheck: venv
	.venv/bin/mypy

test-py: venv
	.venv/bin/python -m unittest discover --start-directory experiments --top-level-directory .

# Coverage is measured and shown as a number; it carries no threshold. The profile serves the
# table and leaves the tree with it.
cover: coverage.out
	go tool cover -func=coverage.out
	rm coverage.out

coverage.out:
	go test -race -coverprofile=coverage.out -covermode=atomic ./...

vulncheck:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

# The license tools, at the releases the module proxy served as latest when they were pinned.
GO_LICENSES := go run github.com/google/go-licenses/v2@v2.0.1
ADDLICENSE := go run github.com/google/addlicense@v1.2.0

# Every package of the module, test-only imports included; the module's own packages are left out.
LICENSE_SCOPE := ./... --include_tests --ignore github.com/neurophant/succubus

# The licenses a dependency may carry to be linked into the binary.
ALLOWED_LICENSES := MIT,BSD-2-Clause,BSD-3-Clause,ISC,Apache-2.0

licenses:
	$(GO_LICENSES) report $(LICENSE_SCOPE) --template docs/THIRD_PARTY_LICENSES.tmpl > docs/THIRD_PARTY_LICENSES.md

licenses-check:
	$(GO_LICENSES) check $(LICENSE_SCOPE) --allowed_licenses=$(ALLOWED_LICENSES)

# The SPDX identifier alone: no holder and no year are passed, so the tool writes no copyright line.
# The raw data of the field trial stands under a directory of its own, out of the reach of the tool.
HEADER_FLAGS := -l mit -s=only -c '' -y '' -ignore 'experiments/data/**'

# The source roots, named one by one and never the tree root: the zone and the working documents
# stay out of the tool's reach.
HEADER_ROOTS := cmd internal scenarios templates prompts tools examples experiments

headers:
	$(ADDLICENSE) $(HEADER_FLAGS) $(HEADER_ROOTS)

headers-check:
	$(ADDLICENSE) -check $(HEADER_FLAGS) $(HEADER_ROOTS)
