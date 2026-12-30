#!/bin/sh
# Run from the repository root. Only local mode may use the checkout.
set -eu
export GO111MODULE=on GOWORK=off
root=$(pwd -P)
module=github.com/TeaEntityLab/fpGo/v2
case ${1-} in
    local) version=v2.0.0 ;;
    v2.*) version=$1 ;;
    *) echo "usage: sh testdata/release/check.sh local|v2.x.y" >&2; exit 2 ;;
esac

tmp=$(mktemp -d "${TMPDIR:-/tmp}/fpgo-consumer.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
cp testdata/release/consumer_test.go "$tmp/"
cd "$tmp"
go mod init example.org/consumer
go mod edit -go=1.18 -require="$module@$version"
if [ "$1" = local ]; then
    go mod edit -replace="$module=$root"
fi
go test -mod=mod -count=1 .
go build -mod=mod "$module/worker" "$module/network"
selected=$(go list -mod=mod -m -f '{{.Version}}' "$module")
if [ "$selected" != "$version" ]; then
    echo "expected $version, resolved $selected" >&2
    exit 1
fi
