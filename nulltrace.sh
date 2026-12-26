#!/bin/sh
set -eu
if ! command -v node >/dev/null 2>&1 || ! node -e 'process.exit(Number(process.versions.node.split(".")[0]) >= 24 ? 0 : 1)'; then
  echo "Install Node.js 24 or newer with npm from https://nodejs.org/en/download/, then reopen your terminal." >&2
  exit 1
fi
exec node "$(dirname "$0")/scripts/launcher.mjs" "$@"
