# ClickHouse Testing Guide

This document describes the ClickHouse testing infrastructure and how to run tests.

## Overview

The ClickHouse testing suite includes comprehensive integration tests for:
- Connection testing (successful and failure scenarios)
- Backup creation across multiple ClickHouse versions
- Restore operations with version compatibility checks
- Error handling and edge cases

## Test Coverage

### 1. Connection Tests (`clickhouse_connection_test.go`)

Tests basic connectivity and error scenarios:
- ✅ Successful connections to all supported versions (22.3, 23.8, 24.3)
- ✅ Authentication failures (wrong password)
- ✅ Network failures (wrong host, wrong port)
- ✅ Version detection and validation
- ✅ Non-existent database handling
- ✅ Field validation (missing host, port, username, password, version)
- ✅ Basic CRUD operations
- ✅ Secure connection flag handling

### 2. Backup & Restore Tests (`clickhouse_backup_restore_test.go`)

Tests end-to-end backup and restore workflows:
- ✅ Backup creation for ClickHouse 22.3, 23.8, 24.3
- ✅ Backup compression and streaming to storage
- ✅ Restore from backup to new database
- ✅ Data integrity verification after restore
- ✅ Cleanup of temporary files and databases

### 3. Version Compatibility Tests (`clickhouse_version_compatibility_test.go`)

Tests version compatibility logic:
- ✅ Version comparison for restore compatibility
- ✅ Ensuring backups can only be restored to same or higher versions
- ✅ Version enum parsing
- ✅ Invalid version handling

## Prerequisites

### 1. Environment Setup

Copy `.env.development.example` to `.env`:
```bash
cd backend
cp .env.development.example .env
```

Ensure these ClickHouse test ports are configured in your `.env`:
```bash
TEST_CLICKHOUSE_22_3_PORT=9100
TEST_CLICKHOUSE_23_8_PORT=9101
TEST_CLICKHOUSE_24_3_PORT=9102
```

### 2. Start Test Containers

Start the ClickHouse test containers using Docker Compose:
```bash
docker compose -f docker-compose.yml.example up -d test-clickhouse-22-3 test-clickhouse-23-8 test-clickhouse-24-3
```

Verify containers are running:
```bash
docker ps | grep clickhouse
```

You should see three containers:
- `test-clickhouse-22-3` on port 9100
- `test-clickhouse-23-8` on port 9101
- `test-clickhouse-24-3` on port 9102

### 3. Install ClickHouse Client Tools

For development, you need ClickHouse client binaries for each version:

**macOS:**
```bash
cd backend/tools
./download_macos.sh
```

**Linux:**
```bash
cd backend/tools
./download_linux.sh
```

**Windows:**
```bash
cd backend/tools
./download_windows.bat
```

This will download and install ClickHouse clients to `backend/tools/clickhouse/`.

## Running Tests

### Run All Tests
```bash
cd backend
make test
```

### Run Only ClickHouse Tests
```bash
cd backend
go test -v -count=1 ./internal/features/tests -run ClickHouse
```

### Run Specific Test Suites

**Connection tests only:**
```bash
go test -v -count=1 ./internal/features/tests -run Test_ClickHouseConnection
```

**Backup and restore tests only:**
```bash
go test -v -count=1 ./internal/features/tests -run Test_BackupAndRestoreClickHouse
```

**Version compatibility tests only:**
```bash
go test -v -count=1 ./internal/features/tests -run Test_ClickHouseVersionCompatibility
```

### Run Tests for Specific Version

**ClickHouse 22.3 only:**
```bash
go test -v -count=1 ./internal/features/tests -run "ClickHouse.*22.3"
```

**ClickHouse 23.8 only:**
```bash
go test -v -count=1 ./internal/features/tests -run "ClickHouse.*23.8"
```

**ClickHouse 24.3 only:**
```bash
go test -v -count=1 ./internal/features/tests -run "ClickHouse.*24.3"
```

## Test Isolation

Tests are designed to be isolated and can run in parallel:
- Each test uses its own test database (`testdb`)
- Restore operations create new databases with unique names
- Cleanup functions ensure temporary files and databases are removed
- Tests use `t.Parallel()` for concurrent execution

## Troubleshooting

### Test Failures

**Connection timeout:**
- Check if containers are running: `docker ps | grep clickhouse`
- Verify port mappings match your `.env` configuration
- Check container logs: `docker logs test-clickhouse-22-3`

**Version mismatch errors:**
- Ensure Docker images match the expected versions
- Restart containers if they were recently updated

**Backup/restore failures:**
- Check ClickHouse client tools are installed correctly
- Verify paths in `backend/tools/clickhouse/`
- Check disk space for temporary backup files

**Permission errors:**
- Ensure `backend/databasus-data` directory exists and is writable
- Check Docker container has necessary permissions

### Container Health Check

Verify ClickHouse containers are healthy:
```bash
# Check container 22.3
docker exec test-clickhouse-22-3 clickhouse-client --query "SELECT version()"

# Check container 23.8
docker exec test-clickhouse-23-8 clickhouse-client --query "SELECT version()"

# Check container 24.3
docker exec test-clickhouse-24-3 clickhouse-client --query "SELECT version()"
```

### Clean Start

If tests are consistently failing, try a clean start:
```bash
# Stop and remove containers
docker compose -f docker-compose.yml.example down

# Remove volumes (if any)
docker volume prune -f

# Start containers fresh
docker compose -f docker-compose.yml.example up -d test-clickhouse-22-3 test-clickhouse-23-8 test-clickhouse-24-3

# Wait for containers to be ready (30 seconds)
sleep 30

# Run tests
make test
```

## CI/CD Integration

These tests are designed to run in CI/CD pipelines:

```yaml
# Example GitHub Actions workflow
- name: Start ClickHouse test containers
  run: |
    docker compose -f backend/docker-compose.yml.example up -d test-clickhouse-22-3 test-clickhouse-23-8 test-clickhouse-24-3
    sleep 30  # Wait for containers to be ready

- name: Run ClickHouse tests
  run: |
    cd backend
    make test
```

## Test Data

Tests use a simple table structure:
```sql
CREATE TABLE test_data (
    id UInt32,
    name String,
    value Int32,
    created_at DateTime
) ENGINE = MergeTree()
ORDER BY id;
```

Sample data:
- `(1, 'test1', 100, now())`
- `(2, 'test2', 200, now())`
- `(3, 'test3', 300, now())`

## Performance

Test execution times (approximate):
- Connection tests: ~5-10 seconds (parallel execution)
- Backup & restore tests: ~30-60 seconds per version (parallel execution)
- Version compatibility tests: <1 second

Total test suite: ~2-3 minutes with parallel execution

## Contributing

When adding new ClickHouse tests:
1. Follow the existing naming convention: `Test_WhatWeDo_WhatWeExpect`
2. Use `t.Parallel()` for independent tests
3. Always clean up resources in `defer` statements
4. Use `assert.NoError(t, err)` for clear error messages
5. Add descriptive test names and comments

## Related Documentation

- [CLAUDE.md](../../../../CLAUDE.md) - Project development guide
- [PostgreSQL Testing](./postgresql_backup_restore_test.go) - Similar test patterns for PostgreSQL
- [ClickHouse Documentation](https://clickhouse.com/docs) - Official ClickHouse docs
