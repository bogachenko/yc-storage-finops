#!/usr/bin/env bash
set -euo pipefail
work="$(mktemp -d "${RUNNER_TEMP}/grace-formal.XXXXXX")"
trap 'rm -rf -- "$work"' EXIT
fetch() {
  curl --fail --location --silent --show-error --retry 2 --max-time 180 "$1" -o "$work/$2"
  printf '%s  %s\n' "$3" "$work/$2" | sha256sum -c -
}
fetch https://github.com/dafny-lang/dafny/releases/download/v4.11.0/dafny-4.11.0-x64-ubuntu-22.04.zip dafny.zip a46a9ff7cdd720f7955854c78e95df13f4cfe6b80691b05f8654fe19e8267179
fetch https://github.com/tlaplus/tlaplus/releases/download/v1.8.0/tla2tools.jar tla2tools.jar 660e7b331afbf57249801377f8352d12d953c838bf94e1dedd6b4c42bc6766c8
fetch https://github.com/adoptium/temurin21-binaries/releases/download/jdk-21.0.13.1%2B2/OpenJDK21U-jre_x64_linux_hotspot_21.0.13.1_2.tar.gz java.tar.gz 18f44fab9065217f3ba61d0eef8a7b5f3c3713aa7293001b0d4ac10ede3850f0
unzip -q "$work/dafny.zip" -d "$work"
mkdir "$work/java"
tar -xzf "$work/java.tar.gz" -C "$work/java" --strip-components=1
cp RationalProbe.dfy ToolchainProbe.tla ToolchainProbe.cfg "$work/"
cd "$work"
mkdir -p "$work/bin"
GOBIN="$work/bin" GOTOOLCHAIN=local go install golang.org/x/tools/cmd/goimports@v0.30.0
export PATH="$work/bin:$PATH"
go version -m "$work/bin/goimports"
"$work/dafny/dafny" --version
find "$work/dafny" -type f -iname "*z3*" -print
find "$work/dafny" -type f -name "z3*" -executable -exec {} --version \;
"$work/java/bin/java" -version
"$work/dafny/dafny" verify --solver-path "$work/dafny/z3/bin/z3-4.12.1" RationalProbe.dfy
"$work/dafny/dafny" run --solver-path "$work/dafny/z3/bin/z3-4.12.1" --target:go RationalProbe.dfy
"$work/java/bin/java" -cp "$work/tla2tools.jar" tlc2.TLC -workers 1 -config ToolchainProbe.cfg ToolchainProbe.tla
