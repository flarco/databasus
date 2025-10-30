This directory is needed only for development and CI\CD.

## PostgreSQL Client Tools

We have to download and install all the PostgreSQL versions from 13 to 18 locally.
This is needed so we can call pg_dump, pg_dumpall, etc. on each version of the PostgreSQL database.

You do not need to install PostgreSQL fully with all the components.
We only need the client tools (pg_dump, pg_dumpall, psql, etc.) for each version.

We have to install the following:

- PostgreSQL 13
- PostgreSQL 14
- PostgreSQL 15
- PostgreSQL 16
- PostgreSQL 17
- PostgreSQL 18

## ClickHouse Client Tools

We also need to install ClickHouse client tools for backup and restore operations.
The following LTS versions are required:

- ClickHouse 22.3
- ClickHouse 22.8
- ClickHouse 23.3
- ClickHouse 23.8
- ClickHouse 24.3

**Note for macOS:** Since ClickHouse doesn't provide pre-built binaries for older versions on macOS,
the install script downloads the latest stable ClickHouse binary and creates version-specific directories.
The ClickHouse client maintains backward compatibility with older server versions.

## Installation

Run the appropriate download script for your platform:

### Windows

```cmd
download_windows.bat
```

### Linux (Debian/Ubuntu)

```bash
chmod +x download_linux.sh
./download_linux.sh
```

### MacOS

```bash
chmod +x download_macos.sh
./download_macos.sh
```

## Platform-Specific Notes

### Windows

- Downloads official PostgreSQL installers from EnterpriseDB
- Installs client tools only (no server components)
- May require administrator privileges during installation

### Linux (Debian/Ubuntu)

- Uses the official PostgreSQL APT repository
- Requires sudo privileges to install packages
- Creates symlinks in version-specific directories for consistency

### MacOS

- Requires Homebrew to be installed
- Compiles PostgreSQL from source (client tools only)
- Takes longer than other platforms due to compilation

## Manual Installation

If something goes wrong with the automated scripts, install manually.

### PostgreSQL Directory Structure

The final directory structure should match:

```
./tools/postgresql/postgresql-{version}/bin/pg_dump
./tools/postgresql/postgresql-{version}/bin/pg_dumpall
./tools/postgresql/postgresql-{version}/bin/psql
```

For example:

- `./tools/postgresql/postgresql-13/bin/pg_dump`
- `./tools/postgresql/postgresql-14/bin/pg_dump`
- `./tools/postgresql/postgresql-15/bin/pg_dump`
- `./tools/postgresql/postgresql-16/bin/pg_dump`
- `./tools/postgresql/postgresql-17/bin/pg_dump`
- `./tools/postgresql/postgresql-18/bin/pg_dump`

### ClickHouse Directory Structure

The final directory structure should match:

```
./tools/clickhouse/clickhouse-{version}/bin/clickhouse-client
```

For example:

- `./tools/clickhouse/clickhouse-22.3/bin/clickhouse-client`
- `./tools/clickhouse/clickhouse-22.8/bin/clickhouse-client`
- `./tools/clickhouse/clickhouse-23.3/bin/clickhouse-client`
- `./tools/clickhouse/clickhouse-23.8/bin/clickhouse-client`
- `./tools/clickhouse/clickhouse-24.3/bin/clickhouse-client`

## Usage

After installation, you can use version-specific tools:

### PostgreSQL

```bash
# Windows
./postgresql/postgresql-15/bin/pg_dump.exe --version

# Linux/MacOS
./postgresql/postgresql-15/bin/pg_dump --version
```

### ClickHouse

```bash
# Windows
./clickhouse/clickhouse-23.8/bin/clickhouse-client.exe --version

# Linux/MacOS
./clickhouse/clickhouse-23.8/bin/clickhouse-client --version
```
