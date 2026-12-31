#!/bin/sh
# GitHub runs this same script on each pull request, and golangci-lint next to it.
set -eu

echo "format"
unformatted=$(gofmt -l cmd internal)
if [ -n "$unformatted" ]; then
	echo "Run gofmt -w on these files:"
	echo "$unformatted"
	exit 1
fi

echo "vet"
go vet ./...

echo "tests"
go test -race ./...

# deadcode lists functions that the program never calls, also when a test does.
# It succeeds even when it finds some, so look at what it prints. Only fakeweb
# may be there, because it exists for the tests.
echo "dead code"
unused=$(go tool deadcode ./...)
unused=$(echo "$unused" | grep -v '^internal/fakeweb/' || true)
if [ -n "$unused" ]; then
	echo "Nothing uses these functions, so remove them:"
	echo "$unused"
	exit 1
fi
echo "all good"
