#!/bin/sh
set -eu
cd "$(dirname "$0")/../.."
compose_file=tests/redis-sentinel/compose.yaml
cleanup() { docker compose -f "$compose_file" down -v; }
trap cleanup EXIT INT TERM
export PLUS_CORE_REDIS_PRIMARY_PORT=${PLUS_CORE_REDIS_PRIMARY_PORT:-16379}
export PLUS_CORE_REDIS_REPLICA_1_PORT=${PLUS_CORE_REDIS_REPLICA_1_PORT:-16380}
export PLUS_CORE_REDIS_REPLICA_2_PORT=${PLUS_CORE_REDIS_REPLICA_2_PORT:-16381}
docker compose -f "$compose_file" up -d --wait
docker run --rm --network plus-core-redis-sentinel -v "$PWD:/workspace" -w /workspace/sdk \
  -e PLUS_CORE_REDIS_TEST_SENTINEL_ADDRS=sentinel-1:26379,sentinel-2:26379,sentinel-3:26379 \
  -e PLUS_CORE_REDIS_TEST_MASTER_NAME=plus-core-test \
  -e PLUS_CORE_REDIS_TEST_USERNAME=default \
  -e PLUS_CORE_REDIS_TEST_PASSWORD=redis-local-pass \
  -e PLUS_CORE_REDIS_TEST_SENTINEL_PASSWORD=sentinel-local-pass \
  -e PLUS_CORE_REDIS_TEST_DB=7 \
  -e PLUS_CORE_REDIS_TEST_ADDR=redis-primary:6379 \
  -e PLUS_CORE_RABBITMQ_TEST_URL=amqp://puller:puller-local-pass@rabbitmq:5672/ \
  golang:1.27.4 go test ./... -count=1 -timeout=180s
docker run --rm --network plus-core-redis-sentinel -v "$PWD:/workspace" -w /workspace/sdk \
  -e PLUS_CORE_RABBITMQ_TEST_URL=amqp://puller:puller-local-pass@rabbitmq:5672/ \
  golang:1.27.4 go test -race ./queue/rabbitmq -run '^TestRabbitMQAdapterIntegration$' -count=1 -timeout=180s
