#!/bin/sh
# Says which kinds of files changed since a commit, so that GitHub only checks those.
set -eu
files=$(git diff --name-only "$1" HEAD)

changed() {
	if echo "$files" | grep -qE "$2"; then echo "$1=true"; else echo "$1=false"; fi
}

go='^main\.go$|^internal/|^frontend/embed\.go$|^go\.(mod|sum)$'
changed code "$go|^(scripts/check\.sh|compose\.yaml|\.golangci\.yml)$"
changed readers '^internal/(domain/(mail|vacancy)|infrastructure/(gmail|jobsite|webpage))/|^go\.(mod|sum)$'
changed frontend '^frontend/'
changed container "$go|^frontend/|^(Dockerfile|\.dockerignore|scripts/check-online\.sh)$"
changed online "$go|^frontend/|^(Dockerfile|\.dockerignore|scripts/(deploy|check-online)\.sh|\.github/workflows/deploy\.yml)$"
