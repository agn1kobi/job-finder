#!/usr/bin/env bash
# Lets this computer collect your data and show the page by itself, without a
# terminal. Run it again after you change the code: it all uses the program that
# this builds.
set -euo pipefail
cd "$(dirname "$0")/.."

mkdir -p ~/.local/bin ~/.config/systemd/user
# Build next to it and swap, because the page is running the old one.
go build -o ~/.local/bin/job-finder.new ./cmd/job-finder
mv ~/.local/bin/job-finder.new ~/.local/bin/job-finder
for file in automatic/*.service automatic/*.timer; do
	sed "s|PROJECT|$PWD|g" "$file" > ~/.config/systemd/user/"$(basename "$file")"
done
systemctl --user daemon-reload
for timer in automatic/*.timer; do
	systemctl --user enable --now "$(basename "$timer")"
done
systemctl --user enable job-finder-web.service
systemctl --user restart job-finder-web.service
systemctl --user list-timers 'job-finder-*'
echo "The page: http://localhost:8080"
