#!/usr/bin/env bash
# Explicit opt-in. Briefly expose only a synthetic viewer on the given LAN IP.
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."
: "${NETDOCTOR_TEST_DATABASE_URL:?Provide a disposable loopback test database}"
ip=$(python3 -c 'import ipaddress,sys; print(ipaddress.IPv4Address(sys.argv[1]))' "${1:?Specify the authorized LAN IPv4 address}")
port=$(python3 -c 'import socket,sys; s=socket.socket();s.bind((sys.argv[1],0));print(s.getsockname()[1])' "$ip")
dir=$(mktemp -d /tmp/nulltrace-team.XXXXXXXX)
trap 'rm -rf -- "$dir"' EXIT
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 1 \
  -subj "/CN=NULLTRACE temporary test" -addext "subjectAltName=IP:$ip" \
  -keyout "$dir/key.pem" -out "$dir/cert.pem"
pin=$(openssl x509 -in "$dir/cert.pem" -pubkey -noout | openssl pkey -pubin -outform der | openssl dgst -sha256 -binary | openssl base64 -A)
export NULLTRACE_TEAM_ADDR="$ip:$port" NULLTRACE_TEAM_KEY="$dir/key.pem" NULLTRACE_TEAM_CERT="$dir/cert.pem"
export NULLTRACE_TEST_TEAM_PIN="$pin" NULLTRACE_BROWSER_TEST=1
SSL_CERT_FILE="$dir/cert.pem" go test -race -tags dashboard -count=1 -v ./internal/storage -run '^TestConnectedDashboard$'
python3 -c 'import socket,sys; s=socket.socket(); s.settimeout(1); assert s.connect_ex((sys.argv[1],int(sys.argv[2])))!=0, "viewer still listening"' "$ip" "$port"
