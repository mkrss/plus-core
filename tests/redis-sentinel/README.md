# Local Redis Sentinel integration fixture

This fixture starts one Redis primary, two replicas, and three Sentinel nodes.
It binds ports only on `127.0.0.1`; its fixed passwords are disposable test credentials.

From the `plus-core` repository root:

```sh
set -e
docker compose -f tests/redis-sentinel/compose.yaml up -d --wait
export PLUS_CORE_REDIS_TEST_SENTINEL_ADDRS=127.0.0.1:26379,127.0.0.1:26380,127.0.0.1:26381
export PLUS_CORE_REDIS_TEST_MASTER_NAME=plus-core-test
export PLUS_CORE_REDIS_TEST_USERNAME=default
export PLUS_CORE_REDIS_TEST_PASSWORD=redis-local-pass
export PLUS_CORE_REDIS_TEST_SENTINEL_PASSWORD=sentinel-local-pass
export PLUS_CORE_REDIS_TEST_DB=7
export PLUS_CORE_REDIS_TEST_ADDR=127.0.0.1:26379
cd core && go test ./... -count=1
cd ../pkg && go test ./... -count=1
cd ../sdk && go test ./... -count=1
cd ..
docker compose -f tests/redis-sentinel/compose.yaml down -v
```

`PLUS_CORE_REDIS_TEST_ADDR` is retained as the opt-in switch for the existing
bucket integration tests. When Sentinel addresses are present, those tests also
use Sentinel discovery. The integration suite covers both SDK cache parsers,
the Redis locker, data and Sentinel authentication, DB selection, the bucket
operations, the `HashDel` regression, and a forced Sentinel failover with a
write acknowledged by a replica before promotion. It also checks that cache and
locker wrappers can share a client without closing the caller-owned pool, and
that native go-redis applies the default/configured `MaxActive` connection cap.

Do not use this fixture's passwords or configuration outside local tests.
