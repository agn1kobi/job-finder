#!/bin/sh
# Asks a running app for one public and one private page. Neither wakes the database.
set -eu
address=$1

expect() {
	got=$(curl --silent --output /dev/null --max-time 20 --retry 5 --retry-connrefused --retry-delay 2 --write-out '%{http_code}' "$address$1") || true
	echo "$1 answers $got, expected $2"
	[ "$got" = "$2" ]
}

expect /privacy 200
expect / 401
