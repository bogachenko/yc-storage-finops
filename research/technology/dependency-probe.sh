#!/usr/bin/env bash
set -euo pipefail
work="$(mktemp -d "${RUNNER_TEMP}/grace-deps.XXXXXX")"
trap 'rm -rf -- "$work"' EXIT
cp go.mod *_test.go "$work/"
cp dependency_probe.go.txt rational_bridge_test.go.txt "$work/"
cd "$work"
mv dependency_probe.go.txt dependency_probe_test.go
mv rational_bridge_test.go.txt rational_bridge_test.go
GOTOOLCHAIN=local go get github.com/yandex-cloud/go-genproto@v0.157.0 github.com/aws/aws-sdk-go-v2@v1.49.0 github.com/dafny-lang/DafnyRuntimeGo/v4@v4.11.0
GOTOOLCHAIN=local go mod tidy
GOTOOLCHAIN=local go list -m all
GOTOOLCHAIN=local go test -race -v -count=1 ./...
mkdir -p "$work/bin"
GOBIN="$work/bin" GOTOOLCHAIN=local go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
"$work/bin/govulncheck" -version
"$work/bin/govulncheck" -test ./...
