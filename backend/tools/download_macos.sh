#!/bin/bash

echo "Installing PostgreSQL client tools versions 13-18 for MacOS..."
echo

# Check if Homebrew is installed
if ! command -v brew &> /dev/null; then
    echo "Error: This script requires Homebrew to be installed."
    echo "Install Homebrew from: https://brew.sh/"
    exit 1
fi

# Create postgresql directory
mkdir -p postgresql

# Get absolute path
POSTGRES_DIR="$(pwd)/postgresql"

echo "Installing PostgreSQL client tools to: $POSTGRES_DIR"
echo

# Install build dependencies
echo "Installing build dependencies..."
brew install wget openssl readline zlib

# Get Homebrew paths once (for performance)
OPENSSL_PREFIX=$(brew --prefix openssl@3)
READLINE_PREFIX=$(brew --prefix readline)

# PostgreSQL source URLs (version:url pairs)
get_pg_url() {
    case "$1" in
        13) echo "https://ftp.postgresql.org/pub/source/v13.16/postgresql-13.16.tar.gz" ;;
        14) echo "https://ftp.postgresql.org/pub/source/v14.13/postgresql-14.13.tar.gz" ;;
        15) echo "https://ftp.postgresql.org/pub/source/v15.8/postgresql-15.8.tar.gz" ;;
        16) echo "https://ftp.postgresql.org/pub/source/v16.4/postgresql-16.4.tar.gz" ;;
        17) echo "https://ftp.postgresql.org/pub/source/v17.0/postgresql-17.0.tar.gz" ;;
        18) echo "https://ftp.postgresql.org/pub/source/v18.0/postgresql-18.0.tar.gz" ;;
        *) echo "" ;;
    esac
}

# Create temporary build directory
BUILD_DIR="/tmp/postgresql_build_$$"
mkdir -p "$BUILD_DIR"

# Cleanup function
cleanup() {
    echo "Cleaning up build directory..."
    rm -rf "$BUILD_DIR"
}

# Set trap to cleanup on exit
trap cleanup EXIT

echo "Using temporary build directory: $BUILD_DIR"
echo

# Track build results
SUCCESSFUL_BUILDS=()
FAILED_BUILDS=()

# Function to build PostgreSQL client tools
build_postgresql_client() {
    local version=$1
    local url=$2
    local version_dir="$POSTGRES_DIR/postgresql-$version"

    echo "Building PostgreSQL $version client tools..."

    # Skip if already exists
    if [ -f "$version_dir/bin/pg_dump" ]; then
        echo "  PostgreSQL $version already installed, skipping..."
        SUCCESSFUL_BUILDS+=("$version")
        echo
        return 0
    fi

    # Create a subshell for error handling - continue even if one version fails
    (
        set -e  # Exit subshell on error

        cd "$BUILD_DIR"

        # Download source
        echo "  Downloading PostgreSQL $version source..."
        wget -q "$url" -O "postgresql-$version.tar.gz"

        # Extract
        echo "  Extracting source..."
        tar -xzf "postgresql-$version.tar.gz"
        cd "postgresql-$version"*

        # Configure (client tools only)
        echo "  Configuring build..."
        ./configure \
            --prefix="$version_dir" \
            --with-openssl \
            --with-includes="$OPENSSL_PREFIX/include:$READLINE_PREFIX/include" \
            --with-libraries="$OPENSSL_PREFIX/lib:$READLINE_PREFIX/lib" \
            --without-zlib \
            --without-icu \
            --quiet > /dev/null

        # Build client tools only
        echo "  Building client tools (this may take a few minutes)..."
        # Add flags to prevent macOS 15 compatibility errors and suppress warnings for cleaner output
        make -s -C src/bin install CFLAGS="-Wno-error=unguarded-availability-new -w"
        make -s -C src/include install CFLAGS="-Wno-error=unguarded-availability-new -w"
        make -s -C src/interfaces install CFLAGS="-Wno-error=unguarded-availability-new -w"

        # Verify installation
        if [ -f "$version_dir/bin/pg_dump" ]; then
            local pg_version=$("$version_dir/bin/pg_dump" --version | cut -d' ' -f3)
            echo "  PostgreSQL $version client tools installed successfully"
            echo "  Verified version: $pg_version"
        else
            echo "  Error: PostgreSQL $version did not install correctly"
            exit 1
        fi
    )

    # Check if subshell succeeded
    if [ $? -eq 0 ]; then
        SUCCESSFUL_BUILDS+=("$version")
    else
        echo "  Failed to build PostgreSQL $version"
        FAILED_BUILDS+=("$version")
    fi

    # Clean up source files
    rm -rf "$BUILD_DIR/postgresql-$version"*

    echo
}

# Build each version
versions="13 14 15 16 17 18"

echo "=========================================="
echo "Building PostgreSQL versions: $versions"
echo "=========================================="
echo

for version in $versions; do
    url=$(get_pg_url "$version")
    if [ -n "$url" ]; then
        build_postgresql_client "$version" "$url"
    else
        echo "Warning: No URL defined for PostgreSQL $version"
    fi
done

echo "=========================================="
echo "Build Summary"
echo "=========================================="

if [ ${#SUCCESSFUL_BUILDS[@]} -gt 0 ]; then
    echo "Successfully built versions: ${SUCCESSFUL_BUILDS[*]}"
fi

if [ ${#FAILED_BUILDS[@]} -gt 0 ]; then
    echo "Failed versions: ${FAILED_BUILDS[*]}"
    echo ""
    echo "You can retry failed versions by running this script again."
fi

echo ""
echo "PostgreSQL client tools are available in: $POSTGRES_DIR"
echo

# List installed versions
echo "Installed PostgreSQL client versions:"
for version in $versions; do
    version_dir="$POSTGRES_DIR/postgresql-$version"
    if [ -f "$version_dir/bin/pg_dump" ]; then
        pg_version=$("$version_dir/bin/pg_dump" --version | cut -d' ' -f3)
        echo "  postgresql-$version ($pg_version): $version_dir/bin/"
    fi
done

echo
echo "Usage example:"
echo "  $POSTGRES_DIR/postgresql-15/bin/pg_dump --version"
echo
echo "To add a specific version to your PATH temporarily:"
echo "  export PATH=\"$POSTGRES_DIR/postgresql-15/bin:\$PATH\""
echo
echo "=========================================="
echo "PostgreSQL installation complete!"
echo "=========================================="
echo

# Exit with error if any PostgreSQL builds failed
if [ ${#FAILED_BUILDS[@]} -gt 0 ]; then
    echo "Some PostgreSQL versions failed to build. Please fix them before continuing."
    exit 1
fi

# Now install ClickHouse
echo
echo "=========================================="
echo "Installing ClickHouse client tools..."
echo "=========================================="
echo

# Check if the ClickHouse download script exists
CLICKHOUSE_SCRIPT="$(dirname "$0")/download_clickhouse_macos.sh"

if [ -f "$CLICKHOUSE_SCRIPT" ]; then
    bash "$CLICKHOUSE_SCRIPT"
    CLICKHOUSE_EXIT_CODE=$?

    if [ $CLICKHOUSE_EXIT_CODE -ne 0 ]; then
        echo ""
        echo "Error: ClickHouse installation failed"
        exit 1
    fi
else
    echo "Warning: ClickHouse download script not found at: $CLICKHOUSE_SCRIPT"
    echo "Please run download_clickhouse_macos.sh manually to install ClickHouse client tools."
fi

echo
echo "=========================================="
echo "All installations complete!"
echo "==========================================" 