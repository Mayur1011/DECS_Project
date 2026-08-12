#!/usr/bin/env bash
# Promote a read replica to primary and repoint the backend servers' write
# connection to it (no external consensus tool - deterministic manual failover).
#
# Usage:
#   ./scripts/promote.sh [replica_name] [host_port]
#     replica_name - which replica to promote (default: replica1)
#     host_port    - host-visible port of that replica (default: 5432)
#
# Assumes:
#   - Postgres runs under docker compose with containers db_primary/db_replica1/db_replica2
#   - Backend servers run on localhost:8081-8083 (override with BACKEND_URLS)
set -euo pipefail

REPLICA_NAME="${1:-replica1}"
HOST_PORT="${2:-5432}"
BACKEND_URLS="${BACKEND_URLS:-http://localhost:8081,http://localhost:8082,http://localhost:8083}"
CONTAINER="db_${REPLICA_NAME}"

echo "=== Promoting ${CONTAINER} (host port ${HOST_PORT}) ==="

docker exec "${CONTAINER}" psql -U postgres -d kvstore -tAc "SELECT pg_promote();" >/dev/null
echo "pg_promote() issued."

echo "Waiting for ${REPLICA_NAME} to leave recovery..."
for _ in $(seq 1 30); do
  READY=$(docker exec "${CONTAINER}" psql -U postgres -d kvstore -tAc "SELECT NOT pg_is_in_recovery();")
  if [ "${READY}" = "t" ]; then
    echo "Promoted successfully: ${REPLICA_NAME} is now the primary."
    break
  fi
  sleep 1
done

for url in ${BACKEND_URLS//,/ }; do
  echo "Repointing writer on ${url}"
  curl -s -X POST "${url}/admin/switch-primary" \
    -H "Content-Type: application/json" \
    -d "{\"host\": \"localhost\", \"port\": ${HOST_PORT}}" || echo "  (${url} unreachable)"
done

echo "=== Failover complete. New primary: ${REPLICA_NAME} (port ${HOST_PORT}) ==="
echo "Note: the old primary and any remaining standby must be re-pointed to the"
echo "new primary before it can be used again."
