#!/bin/sh
# From the generics root, compare two local checkouts without editing go.mod.
set -eu
if [ "$#" -ne 1 ] || [ ! -f "$1/go.mod" ]; then
    echo 'usage: sh testdata/parity/check.sh <non_generic checkout>' >&2
    exit 2
fi
export GOWORK=off GO111MODULE=on
root=$(pwd -P)
legacy=$(cd "$1" && pwd -P)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/fpgo-parity.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
cp testdata/parity/parity_test.go "$tmp/"
cd "$tmp"
go mod init example.org/parity
module=github.com/TeaEntityLab/fpGo
go mod edit -go=1.18 -require="$module@v1.0.0" -replace="$module=$legacy" \
    -require="$module/v2@v2.0.0" -replace="$module/v2=$root"
go test -mod=mod -count=1 .
