package usecases_clickhouse

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"databasus-backend/internal/config"
	"databasus-backend/internal/features/backups/backups"
	backups_config "databasus-backend/internal/features/backups/config"
	"databasus-backend/internal/features/databases"
	chtypes "databasus-backend/internal/features/databases/databases/clickhouse"
	"databasus-backend/internal/features/restores/models"
	"databasus-backend/internal/features/storages"
	files_utils "databasus-backend/internal/util/files"
	"databasus-backend/internal/util/tools"

	"github.com/google/uuid"
)

type RestoreClickHouseBackupUsecase struct {
	logger *slog.Logger
}

func (uc *RestoreClickHouseBackupUsecase) Execute(
	backupConfig *backups_config.BackupConfig,
	restore models.Restore,
	backup *backups.Backup,
	storage *storages.Storage,
) error {
	if backup.Database.Type != databases.DatabaseTypeClickHouse {
		return errors.New("database type not supported")
	}

	uc.logger.Info(
		"Restoring ClickHouse backup via RESTORE command",
		"restoreId",
		restore.ID,
		"backupId",
		backup.ID,
	)

	ch := restore.ClickHouse
	if ch == nil {
		return fmt.Errorf("clickhouse configuration is required for restore")
	}

	if ch.Database == nil || *ch.Database == "" {
		return fmt.Errorf("target database name is required for ClickHouse restore")
	}

	return uc.restoreFromStorage(
		tools.GetClickHouseExecutable(
			ch.Version,
			tools.ClickHouseExecutableClient,
			config.GetEnv().EnvMode,
			config.GetEnv().ClickhouseInstallDir,
		),
		backup,
		storage,
		ch,
	)
}

// restoreFromStorage restores backup data from storage using ClickHouse RESTORE command
func (uc *RestoreClickHouseBackupUsecase) restoreFromStorage(
	chBin string,
	backup *backups.Backup,
	storage *storages.Storage,
	chConfig *chtypes.ClickHouseDatabase,
) error {
	uc.logger.Info(
		"Restoring ClickHouse backup from storage via temporary file",
		"chBin",
		chBin,
	)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	defer cancel()

	// Monitor for shutdown and cancel context if needed
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if config.IsShouldShutdown() {
					cancel()
					return
				}
			}
		}
	}()

	// Download and extract backup to temporary directory
	backupDir, cleanupFunc, err := uc.downloadAndExtractBackup(ctx, backup, storage)
	if err != nil {
		return fmt.Errorf("failed to download and extract backup: %w", err)
	}
	defer cleanupFunc()

	return uc.executeClickHouseRestore(ctx, chBin, backupDir, chConfig, backup)
}

// downloadAndExtractBackup downloads backup from storage and extracts tar.gz to temporary directory
func (uc *RestoreClickHouseBackupUsecase) downloadAndExtractBackup(
	ctx context.Context,
	backup *backups.Backup,
	storage *storages.Storage,
) (string, func(), error) {
	err := files_utils.EnsureDirectories([]string{
		config.GetEnv().TempFolder,
	})
	if err != nil {
		return "", nil, fmt.Errorf("failed to ensure directories: %w", err)
	}

	// Create temporary directory for backup data
	tempDir, err := os.MkdirTemp(config.GetEnv().TempFolder, "restore_"+uuid.New().String())
	if err != nil {
		return "", nil, fmt.Errorf("failed to create temporary directory: %w", err)
	}

	cleanupFunc := func() {
		_ = os.RemoveAll(tempDir)
	}

	// Download tar.gz backup file
	tempBackupFile := filepath.Join(tempDir, "backup.tar.gz")
	uc.logger.Info(
		"Downloading backup file from storage to temporary file",
		"backupId",
		backup.ID,
		"tempFile",
		tempBackupFile,
	)

	backupReader, err := storage.GetFile(backup.ID)
	if err != nil {
		cleanupFunc()
		return "", nil, fmt.Errorf("failed to get backup file from storage: %w", err)
	}
	defer func() {
		if err := backupReader.Close(); err != nil {
			uc.logger.Error("Failed to close backup reader", "error", err)
		}
	}()

	// Create temporary backup file
	tempFile, err := os.Create(tempBackupFile)
	if err != nil {
		cleanupFunc()
		return "", nil, fmt.Errorf("failed to create temporary backup file: %w", err)
	}
	defer func() {
		if err := tempFile.Close(); err != nil {
			uc.logger.Error("Failed to close temporary file", "error", err)
		}
	}()

	// Copy backup data to temporary file with shutdown checks
	_, err = uc.copyWithShutdownCheck(ctx, tempFile, backupReader)
	if err != nil {
		cleanupFunc()
		return "", nil, fmt.Errorf("failed to write backup to temporary file: %w", err)
	}

	uc.logger.Info("Backup file written to temporary location", "tempFile", tempBackupFile)

	// Extract tar.gz
	extractDir := filepath.Join(tempDir, "extracted")
	err = os.MkdirAll(extractDir, 0755)
	if err != nil {
		cleanupFunc()
		return "", nil, fmt.Errorf("failed to create extraction directory: %w", err)
	}

	err = uc.extractTarGz(ctx, tempBackupFile, extractDir)
	if err != nil {
		cleanupFunc()
		return "", nil, fmt.Errorf("failed to extract backup: %w", err)
	}

	uc.logger.Info("Backup extracted successfully", "extractDir", extractDir)
	return extractDir, cleanupFunc, nil
}

// extractTarGz extracts a tar.gz file to the specified directory
func (uc *RestoreClickHouseBackupUsecase) extractTarGz(ctx context.Context, tarGzPath, destDir string) error {
	file, err := os.Open(tarGzPath)
	if err != nil {
		return fmt.Errorf("failed to open tar.gz file: %w", err)
	}
	defer file.Close()

	gzReader, err := gzip.NewReader(file)
	if err != nil {
		return fmt.Errorf("failed to create gzip reader: %w", err)
	}
	defer gzReader.Close()

	tarReader := tar.NewReader(gzReader)

	for {
		// Check for shutdown
		select {
		case <-ctx.Done():
			return fmt.Errorf("extraction cancelled: %w", ctx.Err())
		default:
		}

		if config.IsShouldShutdown() {
			return fmt.Errorf("extraction cancelled due to shutdown")
		}

		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("failed to read tar header: %w", err)
		}

		target := filepath.Join(destDir, header.Name)

		// Security check: prevent path traversal
		if !strings.HasPrefix(target, filepath.Clean(destDir)+string(os.PathSeparator)) {
			return fmt.Errorf("invalid file path in archive: %s", header.Name)
		}

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0755); err != nil {
				return fmt.Errorf("failed to create directory: %w", err)
			}
		case tar.TypeReg:
			// Ensure parent directory exists
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return fmt.Errorf("failed to create parent directory: %w", err)
			}

			outFile, err := os.OpenFile(target, os.O_CREATE|os.O_RDWR, os.FileMode(header.Mode))
			if err != nil {
				return fmt.Errorf("failed to create file: %w", err)
			}

			if _, err := io.Copy(outFile, tarReader); err != nil {
				outFile.Close()
				return fmt.Errorf("failed to write file: %w", err)
			}

			outFile.Close()
		}
	}

	return nil
}

// executeClickHouseRestore executes the ClickHouse RESTORE command
func (uc *RestoreClickHouseBackupUsecase) executeClickHouseRestore(
	ctx context.Context,
	chBin string,
	backupDir string,
	chConfig *chtypes.ClickHouseDatabase,
	backup *backups.Backup,
) error {
	// Verify executable exists and is accessible
	if _, err := exec.LookPath(chBin); err != nil {
		return fmt.Errorf(
			"ClickHouse executable not found or not accessible: %s - %w",
			chBin,
			err,
		)
	}

	// Build RESTORE command using File() since backup was created with File()
	// RESTORE DATABASE {db_name} FROM File('{backup_path}')
	// Use backticks for database name to handle special characters
	restoreQuery := fmt.Sprintf("RESTORE DATABASE `%s` FROM File('%s')",
		*chConfig.Database,
		backupDir,
	)

	// Build connection parameters
	args := []string{
		"--host", chConfig.Host,
		"--port", fmt.Sprintf("%d", chConfig.Port),
		"--user", chConfig.Username,
		"--password", chConfig.Password,
		"--query", restoreQuery,
	}

	// Add database context if specified
	if chConfig.Database != nil && *chConfig.Database != "" {
		args = append(args, "--database", *chConfig.Database)
	}

	if chConfig.IsSecure {
		args = append(args, "--secure")
	}

	cmd := exec.CommandContext(ctx, chBin, args...)
	uc.logger.Info("Executing ClickHouse restore command", "command", cmd.String())

	// Get stderr and stdout to capture any output
	chStderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("stderr pipe: %w", err)
	}

	chStdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("stdout pipe: %w", err)
	}

	// Capture stderr in a separate goroutine
	stderrCh := make(chan []byte, 1)
	go func() {
		stderrOutput, _ := io.ReadAll(chStderr)
		stderrCh <- stderrOutput
	}()

	// Capture stdout in a separate goroutine
	stdoutCh := make(chan []byte, 1)
	go func() {
		stdoutOutput, _ := io.ReadAll(chStdout)
		stdoutCh <- stdoutOutput
	}()

	// Start ClickHouse restore
	if err = cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", filepath.Base(chBin), err)
	}

	// Wait for the restore to finish
	waitErr := cmd.Wait()
	stderrOutput := <-stderrCh
	stdoutOutput := <-stdoutCh

	// Check for shutdown before finalizing
	if config.IsShouldShutdown() {
		return fmt.Errorf("restore cancelled due to shutdown")
	}

	if waitErr != nil {
		if config.IsShouldShutdown() {
			return fmt.Errorf("restore cancelled due to shutdown")
		}

		return uc.handleClickHouseRestoreError(waitErr, stderrOutput, stdoutOutput, chBin, chConfig, backup)
	}

	return nil
}

// handleClickHouseRestoreError processes and formats ClickHouse restore errors
func (uc *RestoreClickHouseBackupUsecase) handleClickHouseRestoreError(
	waitErr error,
	stderrOutput []byte,
	stdoutOutput []byte,
	chBin string,
	chConfig *chtypes.ClickHouseDatabase,
	backup *backups.Backup,
) error {
	stderrStr := string(stderrOutput)
	stdoutStr := string(stdoutOutput)
	combinedOutput := stderrStr + stdoutStr

	errorMsg := fmt.Sprintf(
		"%s failed: %v – stderr: %s, stdout: %s",
		filepath.Base(chBin),
		waitErr,
		stderrStr,
		stdoutStr,
	)

	// Check for specific ClickHouse error patterns
	if exitErr, ok := waitErr.(*exec.ExitError); ok {
		exitCode := exitErr.ExitCode()

		if exitCode == 1 && strings.TrimSpace(combinedOutput) == "" {
			errorMsg = fmt.Sprintf(
				"%s failed with exit status 1 but provided no error details. "+
					"This often indicates: "+
					"1) Connection timeout or refused connection, "+
					"2) Authentication failure with incorrect credentials, "+
					"3) Database does not exist, "+
					"4) Network connectivity issues, "+
					"5) ClickHouse server not running, "+
					"6) Backup file is corrupted or incompatible.",
				filepath.Base(chBin),
			)
		} else if containsIgnoreCase(combinedOutput, "authentication") || containsIgnoreCase(combinedOutput, "password") {
			errorMsg = fmt.Sprintf(
				"ClickHouse authentication failed. Check username and password. stderr: %s, stdout: %s",
				stderrStr,
				stdoutStr,
			)
		} else if containsIgnoreCase(combinedOutput, "connection") && containsIgnoreCase(combinedOutput, "refused") {
			errorMsg = fmt.Sprintf(
				"ClickHouse connection refused. Check if the server is running and accessible. stderr: %s, stdout: %s",
				stderrStr,
				stdoutStr,
			)
		} else if containsIgnoreCase(combinedOutput, "timeout") {
			errorMsg = fmt.Sprintf(
				"ClickHouse connection timeout. stderr: %s, stdout: %s",
				stderrStr,
				stdoutStr,
			)
		} else if containsIgnoreCase(combinedOutput, "database") && containsIgnoreCase(combinedOutput, "not exist") {
			backupDbName := "unknown"
			if backup.Database != nil && backup.Database.ClickHouse != nil && backup.Database.ClickHouse.Database != nil {
				backupDbName = *backup.Database.ClickHouse.Database
			}

			targetDbName := "unknown"
			if chConfig.Database != nil {
				targetDbName = *chConfig.Database
			}

			errorMsg = fmt.Sprintf(
				"Target database does not exist (backup db %s, not found %s). Create the database before restoring. stderr: %s, stdout: %s",
				backupDbName,
				targetDbName,
				stderrStr,
				stdoutStr,
			)
		} else if containsIgnoreCase(combinedOutput, "restore") && containsIgnoreCase(combinedOutput, "failed") {
			errorMsg = fmt.Sprintf(
				"ClickHouse RESTORE command failed. This may indicate incompatible backup format or version mismatch. stderr: %s, stdout: %s",
				stderrStr,
				stdoutStr,
			)
		}
	}

	return errors.New(errorMsg)
}

// copyWithShutdownCheck copies data from src to dst while checking for shutdown
func (uc *RestoreClickHouseBackupUsecase) copyWithShutdownCheck(
	ctx context.Context,
	dst io.Writer,
	src io.Reader,
) (int64, error) {
	buf := make([]byte, 32*1024) // 32KB buffer
	var totalBytesWritten int64

	for {
		select {
		case <-ctx.Done():
			return totalBytesWritten, fmt.Errorf("copy cancelled: %w", ctx.Err())
		default:
		}

		if config.IsShouldShutdown() {
			return totalBytesWritten, fmt.Errorf("copy cancelled due to shutdown")
		}

		bytesRead, readErr := src.Read(buf)
		if bytesRead > 0 {
			bytesWritten, writeErr := dst.Write(buf[0:bytesRead])
			if bytesWritten < 0 || bytesRead < bytesWritten {
				bytesWritten = 0
				if writeErr == nil {
					writeErr = fmt.Errorf("invalid write result")
				}
			}

			if writeErr != nil {
				return totalBytesWritten, writeErr
			}

			if bytesRead != bytesWritten {
				return totalBytesWritten, io.ErrShortWrite
			}

			totalBytesWritten += int64(bytesWritten)
		}

		if readErr != nil {
			if readErr != io.EOF {
				return totalBytesWritten, readErr
			}

			break
		}
	}

	return totalBytesWritten, nil
}

// containsIgnoreCase checks if a string contains a substring, ignoring case
func containsIgnoreCase(str, substr string) bool {
	return strings.Contains(strings.ToLower(str), strings.ToLower(substr))
}
