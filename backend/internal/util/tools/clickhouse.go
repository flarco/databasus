package tools

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"

	env_utils "databasus-backend/internal/util/env"
)

// GetClickHouseExecutable returns the full path to a specific ClickHouse executable
// for the given version. Common executables include: clickhouse-client, etc.
// On Windows, automatically appends .exe extension.
func GetClickHouseExecutable(
	version ClickHouseVersion,
	executable ClickHouseExecutable,
	envMode env_utils.EnvMode,
	clickhouseInstallDir string,
) string {
	basePath := getClickHouseBasePath(version, envMode, clickhouseInstallDir)
	executableName := string(executable)

	// Add .exe extension on Windows
	if runtime.GOOS == "windows" {
		executableName += ".exe"
	}

	return filepath.Join(basePath, executableName)
}

// VerifyClickHouseInstallation verifies that ClickHouse versions 22.3-24.3 are installed
// in the current environment. Each version should be installed with the required
// client tools (clickhouse-client) available.
// In development: ./tools/clickhouse/clickhouse-{VERSION}/bin
// In production: /usr/bin (ClickHouse installs to system path)
func VerifyClickHouseInstallation(
	logger *slog.Logger,
	envMode env_utils.EnvMode,
	clickhouseInstallDir string,
) {
	versions := []ClickHouseVersion{
		ClickHouseVersion22_3,
		ClickHouseVersion22_8,
		ClickHouseVersion23_3,
		ClickHouseVersion23_8,
		ClickHouseVersion24_3,
	}

	requiredCommands := []ClickHouseExecutable{
		ClickHouseExecutableClient,
	}

	for _, version := range versions {
		binDir := getClickHouseBasePath(version, envMode, clickhouseInstallDir)

		logger.Info(
			"Verifying ClickHouse installation",
			"version",
			string(version),
			"path",
			binDir,
		)

		if _, err := os.Stat(binDir); os.IsNotExist(err) {
			if envMode == env_utils.EnvModeDevelopment {
				logger.Error(
					"ClickHouse bin directory not found. Make sure ClickHouse is installed. Read ./tools/readme.md for details",
					"version",
					string(version),
					"path",
					binDir,
				)
			} else {
				logger.Error(
					"ClickHouse bin directory not found. Please ensure ClickHouse client tools are installed.",
					"version",
					string(version),
					"path",
					binDir,
				)
			}
			os.Exit(1)
		}

		for _, cmd := range requiredCommands {
			cmdPath := GetClickHouseExecutable(
				version,
				cmd,
				envMode,
				clickhouseInstallDir,
			)

			logger.Info(
				"Checking for ClickHouse command",
				"command",
				cmd,
				"version",
				string(version),
				"path",
				cmdPath,
			)

			if _, err := os.Stat(cmdPath); os.IsNotExist(err) {
				if envMode == env_utils.EnvModeDevelopment {
					logger.Error(
						"ClickHouse command not found. Make sure ClickHouse is installed. Read ./tools/readme.md for details",
						"command",
						cmd,
						"version",
						string(version),
						"path",
						cmdPath,
					)
				} else {
					logger.Error(
						"ClickHouse command not found. Please ensure ClickHouse client tools are properly installed.",
						"command",
						cmd,
						"version",
						string(version),
						"path",
						cmdPath,
					)
				}
				os.Exit(1)
			}

			logger.Info(
				"ClickHouse command found",
				"command",
				cmd,
				"version",
				string(version),
			)
		}

		logger.Info(
			"Installation of ClickHouse verified",
			"version",
			string(version),
			"path",
			binDir,
		)
	}

	logger.Info("All ClickHouse version-specific client tools verification completed successfully!")
}

func getClickHouseBasePath(
	version ClickHouseVersion,
	envMode env_utils.EnvMode,
	clickhouseInstallDir string,
) string {
	if envMode == env_utils.EnvModeDevelopment {
		return filepath.Join(
			clickhouseInstallDir,
			fmt.Sprintf("clickhouse-%s", string(version)),
			"bin",
		)
	} else {
		// In production, ClickHouse is typically installed in /usr/bin
		return "/usr/bin"
	}
}
