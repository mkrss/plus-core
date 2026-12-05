#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
go test -C core ./... -count=1
tests/puller/run-integration.sh
tests/redis-sentinel/run-integration.sh
