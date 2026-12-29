# Static analysis, tests with the race detector, coverage, vulnerabilities, licenses and headers;
# the checks of the Python under research/.
.PHONY: ci cover e2e headers headers-check licenses licenses-check lint lint-py test test-py test-race typecheck vet vulncheck

# A file a failed recipe produced is removed, not left in the tree.
.DELETE_ON_ERROR:

ci: vet lint cover vulncheck licenses-check headers-check

# The static analysis reaches the module of the product alone: the research under research/
# stands apart from it, as it is.
vet:
	go vet ./...

lint:
	golangci-lint run

test:
	go test ./...

test-race:
	go test -race ./...

# The programs of Python of the repository stand under research/ alone, apart from the module of
# the product, and run under the environment uv makes from their lock: every target below works
# from that directory, makes the environment where it is missing and never touches the lock.
RESEARCH := uv --directory research run --locked

lint-py:
	$(RESEARCH) ruff check .
	$(RESEARCH) ruff format --check .

typecheck:
	$(RESEARCH) mypy

# The tests of the two packages of Python are discovered each from its own directory: a discovery
# from the root of research/ would walk into .venv.
test-py:
	$(RESEARCH) python -m unittest discover --start-directory experiments --top-level-directory .
	$(RESEARCH) python -m unittest discover --start-directory e2e --top-level-directory .

# The suite of end to end, by its one command; what the target takes goes after ARGS:
# make e2e ARGS=--list prints the cases, ARGS=rehearsal runs them without subagents, ARGS=live
# runs the live cells with their subagents.
e2e:
	$(RESEARCH) python -m e2e $(ARGS)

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
# The raw data of the field trial and the raw data of the runs of the suite stand under directories
# of their own, out of the reach of the tool.
HEADER_FLAGS := -l mit -s=only -c '' -y '' -ignore 'research/experiments/data/**' -ignore 'research/e2e/data/**'

# The source roots, named one by one and never the tree root: the zone and the working documents
# stay out of the tool's reach.
HEADER_ROOTS := cmd internal scenarios templates prompts examples research/experiments research/e2e research/tokencheck

headers:
	$(ADDLICENSE) $(HEADER_FLAGS) $(HEADER_ROOTS)

headers-check:
	$(ADDLICENSE) -check $(HEADER_FLAGS) $(HEADER_ROOTS)
