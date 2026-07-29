#!/usr/bin/env bash
# Exports .env into the real process environment before exec'ing the server,
# so any package reading env vars in init() (before main()'s godotenv.Load()
# runs) still sees the correct values.
set -euo pipefail
cd "$(dirname "$0")"

set -a
source .env
set +a

exec ./bin/server-linux-amd64 "$@"
