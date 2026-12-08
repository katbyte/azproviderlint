# recipes use bash for pipefail support (ubuntu's default sh is dash)
SHELL := /bin/bash

GIT_COMMIT=$(shell git describe --always --long --dirty)
GIT_VERSION=$(shell git describe --tags --dirty 2>/dev/null | sed 's/-\([0-9]*\)-g/+\1@g/' || echo dev)
TEST_TIMEOUT?=15m

# dev tool binaries are built into .tools/bin (gitignored) from the versions pinned in
# .tools/go.mod - the single source of truth for make and CI; dependabot keeps them updated
TOOLS_BIN=.tools/bin
ACTIONLINT=$(TOOLS_BIN)/actionlint
GOFUMPT=$(TOOLS_BIN)/gofumpt
GOVULNCHECK=$(TOOLS_BIN)/govulncheck
GOLANGCI_LINT=$(TOOLS_BIN)/golangci-lint

# non-Go tools also live in .tools/bin at pinned versions (dependabot cannot bump them): goreleaser, shellcheck, trivy, typos and zizmor are static
# binaries downloaded from their github releases at the versions here, yamllint is python installed into a repo-local venv from
# .tools/checksums-python.txt. every download is checked against a hash kept in the repo and is not used when it differs. to upgrade one: change
# its version, run `make tool-checksums`, commit both - without the second step the next build stops. all rebuild when this makefile changes.
GORELEASER_VERSION=v2.20.3
SHELLCHECK_VERSION=v0.11.0
TRIVY_VERSION=v0.76.2
TYPOS_VERSION=v1.50.1
ZIZMOR_VERSION=v1.30.1
GORELEASER=$(TOOLS_BIN)/goreleaser
SHELLCHECK=$(TOOLS_BIN)/shellcheck
TRIVY=$(TOOLS_BIN)/trivy
TYPOS=$(TOOLS_BIN)/typos
YAMLLINT=$(TOOLS_BIN)/yamllint
ZIZMOR=$(TOOLS_BIN)/zizmor

# golangci-lint with this repo's own module plugin compiled in (.tools/.custom-gcl.yml), so the
# AZG rules lint azproviderlint itself; the plain go.mod one exists to bootstrap `golangci-lint custom`
GOLANGCI_LINT_MODULES=$(TOOLS_BIN)/golangci-with-modules

# one rule builds any Go tool: the import path comes from the tool directives in .tools/go.mod
# (via go list tool), so the makefile never repeats it - add a tool there and a variable above
$(TOOLS_BIN)/%: .tools/go.mod .tools/go.sum
	@echo "==> building $* (version pinned in .tools/go.mod)..."
	@cd .tools && go build -o bin/$* $$(go list tool | grep "/$*$$")

# explicit rules take precedence over the pattern rule above for the non-Go tools
$(GOLANGCI_LINT_MODULES): .tools/.custom-gcl.yml $(GOLANGCI_LINT) $(shell find checks lib plugin -name '*.go' -not -path '*/testdata/*')
	@echo "==> building golangci-lint with plugins (versions pinned in .tools/.custom-gcl.yml)..."
	@cd .tools && bin/golangci-lint custom

$(GORELEASER): makefile
	@echo "==> downloading goreleaser $(GORELEASER_VERSION)..."
	@mkdir -p $(TOOLS_BIN)
	@arch=$$(uname -m); [ "$$arch" = "aarch64" ] && arch=arm64; \
		bash .scripts/tool-download.sh goreleaser/goreleaser $(GORELEASER_VERSION) "goreleaser_$$(uname)_$$arch.tar.gz" goreleaser $@

$(SHELLCHECK): makefile
	@echo "==> downloading shellcheck $(SHELLCHECK_VERSION)..."
	@mkdir -p $(TOOLS_BIN)
	@os=$$(uname | tr 'A-Z' 'a-z'); arch=$$(uname -m); [ "$$arch" = "arm64" ] && arch=aarch64; \
		bash .scripts/tool-download.sh koalaman/shellcheck $(SHELLCHECK_VERSION) "shellcheck-$(SHELLCHECK_VERSION).$$os.$$arch.tar.xz" shellcheck-$(SHELLCHECK_VERSION)/shellcheck $@

$(TRIVY): makefile
	@echo "==> downloading trivy $(TRIVY_VERSION)..."
	@mkdir -p $(TOOLS_BIN)
	@case "$$(uname)" in Darwin) os=macOS;; *) os=Linux;; esac; \
		case "$$(uname -m)" in x86_64) arch=64bit;; *) arch=ARM64;; esac; \
		bash .scripts/tool-download.sh aquasecurity/trivy $(TRIVY_VERSION) "trivy_$(TRIVY_VERSION:v%=%)_$$os-$$arch.tar.gz" trivy $@

$(TYPOS): makefile
	@echo "==> downloading typos $(TYPOS_VERSION)..."
	@mkdir -p $(TOOLS_BIN)
	@case "$$(uname)" in Darwin) target=apple-darwin;; *) target=unknown-linux-musl;; esac; \
		arch=$$(uname -m); [ "$$arch" = "arm64" ] && arch=aarch64; \
		bash .scripts/tool-download.sh crate-ci/typos $(TYPOS_VERSION) "typos-$(TYPOS_VERSION)-$$arch-$$target.tar.gz" ./typos $@

$(YAMLLINT): makefile .tools/checksums-python.txt
	@command -v python3 >/dev/null || (echo "python3 is required to install yamllint (macOS: xcode CLT; Debian/Ubuntu: apt install python3-venv)" && exit 1)
	@echo "==> installing yamllint into .tools/venv (versions pinned in .tools/checksums-python.txt)..."
	@mkdir -p $(TOOLS_BIN)
	@python3 -m venv .tools/venv && .tools/venv/bin/pip install -q --require-hashes -r .tools/checksums-python.txt && ln -sf ../venv/bin/yamllint $@

$(ZIZMOR): makefile
	@echo "==> downloading zizmor $(ZIZMOR_VERSION)..."
	@mkdir -p $(TOOLS_BIN)
	@case "$$(uname)" in Darwin) target=apple-darwin;; *) target=unknown-linux-gnu;; esac; \
		arch=$$(uname -m); [ "$$arch" = "arm64" ] && arch=aarch64; \
		bash .scripts/tool-download.sh zizmorcore/zizmor $(ZIZMOR_VERSION) "zizmor-$$arch-$$target.tar.gz" zizmor $@

default: fmt build

all: fmt build

help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"; printf "Usage: make \033[36m<target>\033[0m\n"} /^[a-zA-Z0-9_-]+:.*?##/ { printf "  \033[36m%-24s\033[0m%s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) }' $(MAKEFILE_LIST)

##@ Build
build: ## Compile azproviderlint with version info from git
	@echo "==> building..."
	go build -ldflags "-X github.com/katbyte/azproviderlint/version.GitCommit=${GIT_COMMIT} -X github.com/katbyte/azproviderlint/version.Version=${GIT_VERSION}"

install: ## Install azproviderlint into GOPATH/bin with version info from git
	@echo "==> installing..."
	go install -ldflags "-X github.com/katbyte/azproviderlint/version.GitCommit=${GIT_COMMIT} -X github.com/katbyte/azproviderlint/version.Version=${GIT_VERSION}" .

tools: $(ACTIONLINT) $(GOFUMPT) $(GOLANGCI_LINT) $(GOLANGCI_LINT_MODULES) $(GORELEASER) $(GOVULNCHECK) $(SHELLCHECK) $(TRIVY) $(TYPOS) $(YAMLLINT) $(ZIZMOR) ## Install all pinned dev tools into .tools/bin

##@ Formatting
fmt: $(GOFUMPT) $(GOLANGCI_LINT) ## Fix Go formatting (gofmt, gofumpt, goimports)
	@echo "==> Fixing source code with gofmt..."
	find . -name '*.go' | grep -vE 'vendor|testdata' | xargs gofmt -s -w
	@echo "==> Fixing source code with gofumpt..."
	find . -name '*.go' | grep -vE 'vendor|testdata' | xargs $(GOFUMPT) -w
	@echo "==> Fixing imports with golangci-lint (goimports)..."
	$(GOLANGCI_LINT) fmt -E goimports ./...

goimports: $(GOLANGCI_LINT) ## Fix imports with golangci-lint (goimports)
	@echo "==> Fixing imports with golangci-lint (goimports)..."
	$(GOLANGCI_LINT) fmt -E goimports ./...

##@ Linting & Dependencies
lint: $(GOLANGCI_LINT_MODULES) ## Check source code with the golangci linters (incl. this repo's own AZG rules)
	@echo "==> Checking source code against linters..."
	$(GOLANGCI_LINT_MODULES) run ./...

lint-fix: $(GOLANGCI_LINT_MODULES) ## Fix source code with all golangci linters
	@echo "==> Checking source code against linters (applying autofixes)..."
	$(GOLANGCI_LINT_MODULES) run --fix ./...

actionlint: $(ACTIONLINT) $(SHELLCHECK) ## Check GitHub workflows with actionlint (incl. shellcheck on run blocks)
	@echo "==> Checking workflows with actionlint..."
	@$(ACTIONLINT) -shellcheck=$(SHELLCHECK)

yamllint: $(YAMLLINT) ## Check YAML files with yamllint (config in .yamllint.yml)
	@echo "==> Checking YAML files with yamllint..."
	@$(YAMLLINT) -s .

shellcheck: $(SHELLCHECK) ## Check shell scripts with shellcheck
	@echo "==> Checking shell scripts with shellcheck..."
	@files=$$(find . -name '*.sh' -not -path './vendor/*' -not -path './.tools/*'); \
		if [ -z "$$files" ]; then echo "no shell scripts"; else $(SHELLCHECK) $$files; fi

typos: $(TYPOS) ## Check all files for spelling mistakes with typos (config in .typos.toml)
	@echo "==> Checking for typos..."
	@$(TYPOS)

typos-fix: $(TYPOS) ## Fix spelling mistakes found by typos
	@echo "==> Fixing typos..."
	@$(TYPOS) --write-changes

zizmor: $(ZIZMOR) ## Audit GitHub workflows for security issues with zizmor
	@echo "==> Auditing workflows with zizmor..."
	@$(ZIZMOR) .

govulncheck: $(GOVULNCHECK) ## Check the code for known vulnerabilities it can reach, with govulncheck
	@echo "==> Checking for known vulnerabilities with govulncheck..."
	@$(GOVULNCHECK) ./...

# rootfs, not fs: fs mode does not read go binaries. unfixed findings are skipped because nothing can clear them; anything else triaged out goes
# in .github/trivyignore with a reason
trivy: $(TRIVY) ## Scan the binaries in DIR for known vulnerabilities with trivy, e.g. make trivy DIR=out
	@echo "==> Scanning $(DIR) for known vulnerabilities with trivy..."
	@$(TRIVY) rootfs --scanners vuln --severity HIGH,CRITICAL --ignore-unfixed --ignorefile .github/trivyignore --exit-code 1 $(DIR)

tool-checksums: ## Rewrite the hashes that tool downloads are checked against, after changing a pinned version (needs gh)
	@echo "==> Rewriting .tools/checksums.txt and .tools/checksums-python.txt..."
	@bash .scripts/tool-checksums.sh goreleaser/goreleaser $(GORELEASER_VERSION) 'goreleaser_(Darwin|Linux)_(arm64|x86_64)\.tar\.gz' koalaman/shellcheck $(SHELLCHECK_VERSION) 'shellcheck-$(SHELLCHECK_VERSION)\.(darwin|linux)\.(aarch64|x86_64)\.tar\.xz' aquasecurity/trivy $(TRIVY_VERSION) 'trivy_$(TRIVY_VERSION:v%=%)_(Linux|macOS)-(64bit|ARM64)\.tar\.gz' crate-ci/typos $(TYPOS_VERSION) 'typos-$(TYPOS_VERSION)-(aarch64|x86_64)-(apple-darwin|unknown-linux-musl)\.tar\.gz' zizmorcore/zizmor $(ZIZMOR_VERSION) 'zizmor-(aarch64|x86_64)-(apple-darwin|unknown-linux-gnu)\.tar\.gz'

tool-checksums-show: ## Show the hashes that tool downloads are checked against, changing nothing
	@bash .scripts/tool-checksums.sh show

depscheck: ## Check that go.mod/go.sum and vendor/ are in sync
	@echo "==> Checking source code with go mod tidy..."
	@go mod tidy
	@git diff --exit-code -- go.mod go.sum || \
		(echo; echo "Unexpected difference in go.mod/go.sum files. Run 'go mod tidy' command or revert any go.mod/go.sum changes and commit."; exit 1)
	@echo "==> Checking source code with go mod vendor..."
	@go mod vendor
	@git diff --compact-summary --exit-code -- vendor || \
		(echo; echo "Unexpected difference in vendor/ directory. Run 'go mod vendor' command or revert any go.mod/go.sum/vendor changes and commit."; exit 1)
	@echo "==> Checking .tools/go.mod with go mod tidy..."
	@cd .tools && go mod tidy
	@git diff --exit-code -- .tools/go.mod .tools/go.sum || \
		(echo; echo "Unexpected difference in .tools/go.mod/go.sum. Run 'cd .tools && go mod tidy' and commit."; exit 1)
	@echo "==> Checking .tools/.custom-gcl.yml golangci-lint version matches .tools/go.mod..."
	@modv=$$(cd .tools && go list -m -f '{{.Version}}' github.com/golangci/golangci-lint/v2); \
		gclv=$$(grep '^version:' .tools/.custom-gcl.yml | awk '{print $$2}'); \
		[ "$$modv" = "$$gclv" ] || \
		(echo; echo "golangci-lint version mismatch: .tools/go.mod has $$modv but .tools/.custom-gcl.yml has $$gclv - update .custom-gcl.yml to match."; exit 1)

##@ Testing
test: build ## Run the unit tests (with -race)
	go test -race ./... -timeout ${TEST_TIMEOUT}

COVERDIR?=.coverage
cover: ## Run the unit tests with coverage across every package and report the total
	@rm -rf $(COVERDIR) && mkdir -p $(COVERDIR)
	@go test -count=1 -coverpkg=./... -coverprofile=$(COVERDIR)/coverage.out ./... -timeout ${TEST_TIMEOUT} >/dev/null
	@go tool cover -func=$(COVERDIR)/coverage.out | tail -1

cover-html: cover ## Run the unit tests with coverage and open the HTML report
	@go tool cover -html=$(COVERDIR)/coverage.out

check-all: build test lint actionlint yamllint shellcheck typos depscheck ## Run build + test + all linters + depscheck

.PHONY: default all help fmt goimports build lint lint-fix actionlint yamllint shellcheck typos typos-fix zizmor govulncheck trivy tool-checksums tool-checksums-show depscheck check-all install tools test
