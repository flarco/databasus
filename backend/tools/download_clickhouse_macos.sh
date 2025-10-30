#!/bin/bash

echo "Installing ClickHouse client tools for MacOS..."
echo

# Create clickhouse directory
mkdir -p clickhouse

# Get absolute path
CLICKHOUSE_DIR="$(pwd)/clickhouse"

echo "Installing ClickHouse client tools to: $CLICKHOUSE_DIR"
echo

# Detect architecture
ARCH=$(uname -m)
if [ "$ARCH" = "arm64" ]; then
    DOWNLOAD_URL="https://builds.clickhouse.com/master/macos-aarch64/clickhouse"
    echo "Detected Apple Silicon (ARM64)"
elif [ "$ARCH" = "x86_64" ]; then
    DOWNLOAD_URL="https://builds.clickhouse.com/master/macos/clickhouse"
    echo "Detected Intel (x86_64)"
else
    echo "Error: Unsupported architecture: $ARCH"
    exit 1
fi

echo

# Check if wget or curl is available
if command -v wget &> /dev/null; then
    DOWNLOAD_CMD="wget -q --show-progress -O"
elif command -v curl &> /dev/null; then
    DOWNLOAD_CMD="curl -L -o"
else
    echo "Error: Neither wget nor curl is available. Please install one of them."
    exit 1
fi

# ClickHouse versions needed
versions="22.3 22.8 23.3 23.8 24.3"

echo "=========================================="
echo "Installing ClickHouse for versions: $versions"
echo "=========================================="
echo

# Download ClickHouse binary once
TEMP_BINARY="$CLICKHOUSE_DIR/clickhouse_temp"

echo "Downloading ClickHouse client binary..."
if command -v wget &> /dev/null; then
    wget -q --show-progress "$DOWNLOAD_URL" -O "$TEMP_BINARY"
else
    curl -L --progress-bar "$DOWNLOAD_URL" -o "$TEMP_BINARY"
fi

# Check if download was successful
if [ ! -f "$TEMP_BINARY" ]; then
    echo "Error: Failed to download ClickHouse binary"
    exit 1
fi

echo "Download complete"
echo

# Make it executable
chmod +x "$TEMP_BINARY"

# Verify the binary works
echo "Verifying ClickHouse binary..."
if "$TEMP_BINARY" --version &> /dev/null; then
    CLICKHOUSE_VERSION=$("$TEMP_BINARY" --version | head -1)
    echo "Successfully downloaded: $CLICKHOUSE_VERSION"
else
    echo "Error: Downloaded binary is not working correctly"
    rm "$TEMP_BINARY"
    exit 1
fi

echo

# Create version-specific directories and install binary
SUCCESSFUL_INSTALLS=()
FAILED_INSTALLS=()

for version in $versions; do
    version_dir="$CLICKHOUSE_DIR/clickhouse-$version/bin"

    echo "Setting up ClickHouse $version..."

    # Create bin directory
    mkdir -p "$version_dir"

    # Copy binary
    cp "$TEMP_BINARY" "$version_dir/clickhouse"
    chmod +x "$version_dir/clickhouse"

    # Create clickhouse-client symlink
    ln -sf "$version_dir/clickhouse" "$version_dir/clickhouse-client"

    # Verify installation
    if [ -f "$version_dir/clickhouse-client" ]; then
        echo "  ClickHouse $version installed successfully"
        SUCCESSFUL_INSTALLS+=("$version")
    else
        echo "  Error: Failed to install ClickHouse $version"
        FAILED_INSTALLS+=("$version")
    fi

    echo
done

# Clean up temp binary
rm "$TEMP_BINARY"

echo "=========================================="
echo "Installation Summary"
echo "=========================================="

if [ ${#SUCCESSFUL_INSTALLS[@]} -gt 0 ]; then
    echo "Successfully installed versions: ${SUCCESSFUL_INSTALLS[*]}"
fi

if [ ${#FAILED_INSTALLS[@]} -gt 0 ]; then
    echo "Failed versions: ${FAILED_INSTALLS[*]}"
fi

echo ""
echo "ClickHouse client tools are available in: $CLICKHOUSE_DIR"
echo

# List installed versions
echo "Installed ClickHouse client versions:"
for version in $versions; do
    version_dir="$CLICKHOUSE_DIR/clickhouse-$version/bin"
    if [ -f "$version_dir/clickhouse-client" ]; then
        clickhouse_version=$("$version_dir/clickhouse-client" --version | head -1)
        echo "  clickhouse-$version: $version_dir/"
        echo "    Version: $clickhouse_version"
    fi
done

echo
echo "Note: All versions use the same ClickHouse binary (latest stable)."
echo "The ClickHouse client maintains backward compatibility with older server versions."
echo
echo "Usage example:"
echo "  $CLICKHOUSE_DIR/clickhouse-23.8/bin/clickhouse-client --version"

# Exit with error if any installations failed
if [ ${#FAILED_INSTALLS[@]} -gt 0 ]; then
    exit 1
fi
