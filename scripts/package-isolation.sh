#!/usr/bin/env bash
# Run the native commands in an empty Linux filesystem with no network.
set -euo pipefail
stage=$(realpath "${1:?Pass a trusted staging directory}")
version=$(cat "$(dirname "$0")/package-version.txt")
archive=nulltrace-$version-linux-amd64.tar.gz
dir=$(mktemp -d)
trap 'rm -rf -- "$dir"' EXIT
cd "$stage"
sha256sum --check --strict SHA256SUMS
tar -xzf "$archive" -C "$dir"
cd "$dir"
sha256sum --check --strict SHA256SUMS
chmod 700 nulltrace-linux-amd64
isolated_nulltrace() {
  bwrap --unshare-all --die-with-parent --clearenv --ro-bind "$dir" /app \
    --dev /dev --proc /proc --tmpfs /tmp --chdir /app /app/nulltrace-linux-amd64 "$@"
}
test "$(isolated_nulltrace version)" = "nulltrace $version"
for scenario in matching mismatch exception incomplete; do
  isolated_nulltrace audit --offline "$scenario" --json | cmp - "synthetic-$scenario.json"
done
echo "Verified Linux archive without host programs, libraries or network access."
