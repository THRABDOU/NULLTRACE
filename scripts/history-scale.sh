#!/usr/bin/env bash
# Linux only. Start an isolated, short-lived database for TestHistoryScale.
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."
if [[ -n ${NULLTRACE_PG_BIN:-} ]]; then
  export PATH="$NULLTRACE_PG_BIN:$PATH"
fi
dir=$(mktemp -d /tmp/nulltrace-scale.XXXXXXXX)
cleanup_scale_database() {
  if [[ -f "$dir/data/postmaster.pid" ]]; then
    pg_ctl -D "$dir/data" -m fast -w stop || return 1
  fi
  rm -rf -- "$dir"
}
trap cleanup_scale_database EXIT
port=$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1])')
initdb -D "$dir/data" --auth-local=peer --auth-host=scram-sha-256 --locale=C.UTF-8 > "$dir/init.log"
pg_ctl -D "$dir/data" -l "$dir/server.log" -o "-k $dir -p $port -h 127.0.0.1" -w start
password=$(openssl rand -hex 24)
query_scale_database() {
  psql -X -q -v ON_ERROR_STOP=1 -h "$dir" -p "$port" "$@"
}
query_scale_database postgres <<SQL
SHOW server_version;
CREATE ROLE scale_owner LOGIN PASSWORD '$password';
CREATE DATABASE nulltrace_scale_test OWNER scale_owner;
SQL
export NETDOCTOR_TEST_DATABASE_URL="postgres://scale_owner:$password@127.0.0.1:$port/nulltrace_scale_test?sslmode=disable"
NULLTRACE_SCALE_TEST=1 go test -count=1 -v ./internal/storage -run '^TestHistoryScale$'
[[ $(query_scale_database nulltrace_scale_test -Atc 'SELECT count(*) FROM sites') == 0 ]]
