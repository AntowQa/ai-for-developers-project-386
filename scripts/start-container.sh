#!/bin/sh
set -eu

# The database is reachable only over a Unix socket inside this container.
if [ ! -s "$PGDATA/PG_VERSION" ]; then
    initdb -D "$PGDATA" --auth-local=peer --auth-host=reject >/dev/null
fi
pg_ctl -D "$PGDATA" -o "-c listen_addresses='' -c unix_socket_directories=/var/run/postgresql" -w start
trap 'pg_ctl -D "$PGDATA" -m fast -w stop' EXIT
export DATABASE_URL='postgres:///postgres?host=/var/run/postgresql&user=postgres'
export HTTP_ADDR=":${PORT:-8080}"
/app/api &
api_pid=$!
trap 'kill -TERM "$api_pid" 2>/dev/null || true' TERM INT
status=0
wait "$api_pid" || status=$?
if kill -0 "$api_pid" 2>/dev/null; then
    wait "$api_pid"
else
    exit "$status"
fi
