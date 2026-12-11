.PHONY: test test-race test-wasm hooks prepush ci ci-test

test:
	go test ./...

test-race:
	go test -race ./...

# The filesystem packages as wasm under Node, with Go's wasm exec helpers on PATH.
# wasm_exec.js copies the environment into the wasm program and fails past 12 KB, so the test
# gets only HOME, TMPDIR and PATH.
test-wasm:
	env -i HOME="$$HOME" TMPDIR="$${TMPDIR:-/tmp}" PATH="$$(go env GOROOT)/lib/wasm:$$PATH" GOOS=js GOARCH=wasm go test ./memfs ./mountfs

# local-ci's pre-push hook (scripts/local-ci). It runs make prepush, or make ci when the repo's
# CI_MODE is local.
hooks:
	scripts/local-ci install-hook

prepush: test

# CI lives in scripts/ci.sh. Each GitHub job runs one make ci-<group>.
ci:
	scripts/ci.sh all
ci-test:
	scripts/ci.sh $(@:ci-%=%)

# devci runs this after a green run on master, in a worktree detached at that commit. It tags
# the next patch version without a GitHub release; `dagbump publish` makes the release later.
# The flags are in dagbump's README, "Staged releases".
tag-next:
	go run github.com/panyam/devloop/cmd/dagbump@v0.8.1 release --next-patch --no-github-release --allow-lagging --branch $(LOCAL_CI_BRANCH)
