#!/usr/bin/env bash
# Copies the records of the last play test on this install into the play test archive, before
# `./playtest.sh reset` removes them. Reads the install; writes only the new archive folder.
#
#   scripts/playtest-archive.sh            # <today>-ptN, the next free N
#   scripts/playtest-archive.sh my-name
#
# Run it once the play test has ended. The server's shared key (civquest-server-meta.json) is
# not copied.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CONFIG="${XDG_CONFIG_HOME:-$HOME/.config}/civquest"
DATA="${XDG_DATA_HOME:-$HOME/.local/share}/civquest"
STATE="${XDG_STATE_HOME:-$HOME/.local/state}/civquest"
ARCHIVES="${XDG_DATA_HOME:-$HOME/.local/share}/civquest-playtests"

name="${1:-}"
if [ -z "$name" ]; then
  n=1
  while [ -e "$ARCHIVES/$(date +%F)-pt$n" ]; do n=$((n + 1)); done
  name="$(date +%F)-pt$n"
fi
dest="$ARCHIVES/$name"
[ ! -e "$dest" ] || { echo "already exists: $dest" >&2; exit 1; }
[ -f "$STATE/logs/playtest-events.jsonl" ] || { echo "no play test events in $STATE/logs" >&2; exit 1; }
mkdir -p "$dest/share" "$dest/server" "$dest/state"

# copy <destination folder> <source>...: copies what exists
copy() {
  local to="$1" src
  shift
  for src in "$@"; do
    if [ -e "$src" ]; then cp -a "$src" "$to/"; fi
  done
}
[ ! -d "$CONFIG" ] || cp -a "$CONFIG" "$dest/config"
copy "$dest/share" "$DATA/agents" "$DATA/blueprints" "$DATA/civquest.agents.json" "$DATA/clans" "$DATA/graveyard" "$DATA/servers"
copy "$dest/server" "$DATA/server/civquest.server.json" "$DATA/server/config" "$DATA/server/logs" "$DATA/server/server.properties" "$DATA/server/world"
copy "$dest/state" "$STATE/agents" "$STATE/logs" "$STATE/server.log" "$STATE/servers"

# The commit checked out now: run this before changing branch or pulling.
git -C "$ROOT" rev-parse HEAD >"$dest/deployed-commit.txt"
git -C "$ROOT" diff >"$dest/uncommitted.diff"
echo "archived: $dest"
