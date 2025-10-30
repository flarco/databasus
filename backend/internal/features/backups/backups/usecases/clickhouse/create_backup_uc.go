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
	"strconv"
	"strings"
	"time"

	"databasus-backend/internal/config"
	backups_config "databasus-backend/internal/features/backups/config"
	"databasus-backend/internal/features/databases"
	chtypes "databasus-backend/internal/features/databases/databases/clickhouse"
	"databasus-backend/internal/features/storages"
	"databasus-backend/internal/util/tools"

	"github.com/google/uuid"
)

type CreateClickHouseBackupUsecase struct {
	logger *slog.Logger
}

// Execute creates a backup of the ClickHouse database
func (uc *CreateClickHouseBackupUsecase) Execute(
	backupID uuid.UUID,
	backupConfig *backups_config.BackupConfig,
	db *databases.Database,
	storage *storages.Storage,
	backupProgressListener func(
		completedMBs float64,
	),
) error {
	uc.logger.Info(
		"Creating ClickHouse backup via native BACKUP command",
		"databaseId",
		db.ID,
		"storageId",
		storage.ID,
	)

	if !backupConfig.IsBackupsEnabled {
		return fmt.Errorf("backups are not enabled for this database: \"%s\"", db.Name)
	}

	ch := db.ClickHouse

	if ch == nil {
		return fmt.Errorf("clickhouse database configuration is required for backups")
	}

	if ch.Database == nil || *ch.Database == "" {
		return fmt.Errorf("database name is required for clickhouse backups")
	}

	// Create backup using native BACKUP command and stream to storage
	return uc.createAndStreamBackup(
		backupID,
		backupConfig,
		ch,
		storage,
		db,
		backupProgressListener,
	)
}

// createAndStreamBackup creates a backup using BACKUP command, compresses it, and streams to storage
func (uc *CreateClickHouseBackupUsecase) createAndStreamBackup(
	backupID uuid.UUID,
	backupConfig *backups_config.BackupConfig,
	ch *chtypes.ClickHouseDatabase,
	storage *storages.Storage,
	db *databases.Database,
	backupProgressListener func(completedMBs float64),
) error {
	uc.logger.Info("Creating ClickHouse backup and streaming to storage")

	// if backup not fit into 23 hours, Databasus
	// seems not to work for such database size
	ctx, cancel := context.WithTimeout(context.Background(), 23*time.Hour)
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

	// Create temporary directory for backup
	tempDir, err := os.MkdirTemp(config.GetEnv().TempFolder, "clickhouse-backup-")
	if err != nil {
		return fmt.Errorf("failed to create temporary directory: %w", err)
	}
	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			uc.logger.Error("Failed to remove temporary backup directory", "error", err, "path", tempDir)
		}
	}()

	backupPath := filepath.Join(tempDir, "backup")

	// Execute BACKUP command
	if err := uc.executeBackupCommand(ctx, ch, backupPath); err != nil {
		return err
	}

	// Check for shutdown after backup command
	if config.IsShouldShutdown() {
		return fmt.Errorf("backup cancelled due to shutdown")
	}

	// Create a pipe for streaming compressed data
	storageReader, storageWriter := io.Pipe()

	// Start streaming into storage in its own goroutine
	saveErrCh := make(chan error, 1)
	go func() {
		saveErrCh <- storage.SaveFile(uc.logger, backupID, storageReader)
	}()

	// Compress and stream to storage with progress tracking
	compressErrCh := make(chan error, 1)
	go func() {
		compressErrCh <- uc.compressAndStream(
			ctx,
			backupPath,
			storageWriter,
			backupProgressListener,
		)
	}()

	// Wait for compression to finish
	compressErr := <-compressErrCh

	// Close the pipe writer to signal end of data
	if err := storageWriter.Close(); err != nil {
		uc.logger.Error("Failed to close storage writer", "error", err)
	}

	// Check for shutdown before finalizing
	if config.IsShouldShutdown() {
		<-saveErrCh // Wait for storage to finish
		return fmt.Errorf("backup cancelled due to shutdown")
	}

	// Wait for storage to finish
	saveErr := <-saveErrCh

	switch {
	case compressErr != nil:
		if config.IsShouldShutdown() {
			return fmt.Errorf("backup cancelled due to shutdown")
		}
		return fmt.Errorf("compress and stream: %w", compressErr)
	case saveErr != nil:
		if config.IsShouldShutdown() {
			return fmt.Errorf("backup cancelled due to shutdown")
		}
		return fmt.Errorf("save to storage: %w", saveErr)
	}

	return nil
}

// executeBackupCommand executes the ClickHouse BACKUP command
func (uc *CreateClickHouseBackupUsecase) executeBackupCommand(
	ctx context.Context,
	ch *chtypes.ClickHouseDatabase,
	backupPath string,
) error {
	uc.logger.Info("Executing ClickHouse BACKUP command", "database", *ch.Database, "backupPath", backupPath)

	// Build BACKUP SQL command
	// BACKUP DATABASE {db_name} TO Disk('backups', '{path}')
	// Since we're using File() instead of Disk(), we need to use absolute path
	backupSQL := fmt.Sprintf("BACKUP DATABASE `%s` TO File('%s')", *ch.Database, backupPath)

	// Get clickhouse-client executable
	clickhouseBin := tools.GetClickHouseExecutable(
		ch.Version,
		tools.ClickHouseExecutableClient,
		config.GetEnv().EnvMode,
		config.GetEnv().ClickhouseInstallDir,
	)

	// Build clickhouse-client command arguments
	args := []string{
		"--host", ch.Host,
		"--port", strconv.Itoa(ch.Port),
		"--user", ch.Username,
		"--password", ch.Password,
		"--query", backupSQL,
	}

	if ch.Database != nil && *ch.Database != "" {
		args = append(args, "--database", *ch.Database)
	}

	// Add secure flag if enabled
	if ch.IsSecure {
		args = append(args, "--secure")
	}

	cmd := exec.CommandContext(ctx, clickhouseBin, args...)
	uc.logger.Info("Executing ClickHouse backup command", "command", clickhouseBin, "args", args)

	// Capture stderr for error reporting
	var stderrBuf strings.Builder
	cmd.Stderr = &stderrBuf

	// Run the command
	if err := cmd.Run(); err != nil {
		stderrOutput := stderrBuf.String()

		if config.IsShouldShutdown() {
			return fmt.Errorf("backup cancelled due to shutdown")
		}

		// Enhanced error handling
		errorMsg := fmt.Sprintf(
			"clickhouse-client BACKUP command failed: %v – stderr: %s",
			err,
			stderrOutput,
		)

		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode := exitErr.ExitCode()

			if exitCode == 1 && strings.TrimSpace(stderrOutput) == "" {
				errorMsg = fmt.Sprintf(
					"clickhouse-client failed with exit status 1 but provided no error details. "+
						"This often indicates: "+
						"1) Connection timeout or refused connection, "+
						"2) Authentication failure with incorrect credentials, "+
						"3) Database does not exist, "+
						"4) Insufficient permissions to create backup, "+
						"5) ClickHouse server not running. "+
						"Command executed: %s %s",
					clickhouseBin,
					strings.Join(args, " "),
				)
			} else if containsIgnoreCase(stderrOutput, "authentication") || containsIgnoreCase(stderrOutput, "password") {
				errorMsg = fmt.Sprintf(
					"ClickHouse authentication failed. Check username and password. stderr: %s",
					stderrOutput,
				)
			} else if containsIgnoreCase(stderrOutput, "connection") && containsIgnoreCase(stderrOutput, "refused") {
				errorMsg = fmt.Sprintf(
					"ClickHouse connection refused. Check if the server is running and accessible. stderr: %s",
					stderrOutput,
				)
			} else if containsIgnoreCase(stderrOutput, "database") && containsIgnoreCase(stderrOutput, "doesn't exist") {
				errorMsg = fmt.Sprintf(
					"ClickHouse database '%s' does not exist. stderr: %s",
					*ch.Database,
					stderrOutput,
				)
			} else if containsIgnoreCase(stderrOutput, "permission") || containsIgnoreCase(stderrOutput, "access denied") {
				errorMsg = fmt.Sprintf(
					"ClickHouse insufficient permissions for backup operation. stderr: %s",
					stderrOutput,
				)
			}
		}

		return errors.New(errorMsg)
	}

	// Verify backup was created
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return fmt.Errorf("backup directory was not created at %s", backupPath)
	}

	uc.logger.Info("ClickHouse BACKUP command completed successfully", "backupPath", backupPath)
	return nil
}

// compressAndStream compresses the backup directory to tar.gz and streams it
func (uc *CreateClickHouseBackupUsecase) compressAndStream(
	ctx context.Context,
	backupPath string,
	writer io.Writer,
	backupProgressListener func(completedMBs float64),
) error {
	uc.logger.Info("Compressing and streaming backup", "backupPath", backupPath)

	// Create counting writer for progress tracking
	countingWriter := &CountingWriter{writer: writer}

	// Create gzip writer
	gzipWriter := gzip.NewWriter(countingWriter)
	defer gzipWriter.Close()

	// Create tar writer
	tarWriter := tar.NewWriter(gzipWriter)
	defer tarWriter.Close()

	// Progress reporting
	var lastReportedMB float64
	const reportIntervalMB = 1.0

	// Track total bytes for progress reporting
	progressTicker := time.NewTicker(500 * time.Millisecond)
	defer progressTicker.Stop()

	go func() {
		for range progressTicker.C {
			if backupProgressListener != nil {
				currentSizeMB := float64(countingWriter.bytesWritten) / (1024 * 1024)
				if currentSizeMB >= lastReportedMB+reportIntervalMB {
					backupProgressListener(currentSizeMB)
					lastReportedMB = currentSizeMB
				}
			}
		}
	}()

	// Walk through backup directory and add files to tar
	err := filepath.Walk(backupPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Check for shutdown
		select {
		case <-ctx.Done():
			return fmt.Errorf("compression cancelled: %w", ctx.Err())
		default:
		}

		if config.IsShouldShutdown() {
			return fmt.Errorf("compression cancelled due to shutdown")
		}

		// Create tar header
		header, err := tar.FileInfoHeader(info, info.Name())
		if err != nil {
			return fmt.Errorf("failed to create tar header: %w", err)
		}

		// Update header name to be relative to backup path
		relPath, err := filepath.Rel(backupPath, path)
		if err != nil {
			return fmt.Errorf("failed to get relative path: %w", err)
		}
		header.Name = relPath

		// Write header
		if err := tarWriter.WriteHeader(header); err != nil {
			return fmt.Errorf("failed to write tar header: %w", err)
		}

		// If it's a file, write its content
		if !info.IsDir() {
			file, err := os.Open(path)
			if err != nil {
				return fmt.Errorf("failed to open file: %w", err)
			}
			defer file.Close()

			if _, err := io.Copy(tarWriter, file); err != nil {
				return fmt.Errorf("failed to copy file to tar: %w", err)
			}
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("failed to compress backup: %w", err)
	}

	// Close tar and gzip writers to flush
	if err := tarWriter.Close(); err != nil {
		return fmt.Errorf("failed to close tar writer: %w", err)
	}

	if err := gzipWriter.Close(); err != nil {
		return fmt.Errorf("failed to close gzip writer: %w", err)
	}

	// Send final progress report
	if backupProgressListener != nil {
		finalSizeMB := float64(countingWriter.bytesWritten) / (1024 * 1024)
		backupProgressListener(finalSizeMB)
	}

	uc.logger.Info("Compression and streaming completed", "totalBytes", countingWriter.bytesWritten)
	return nil
}

// containsIgnoreCase checks if a string contains a substring, ignoring case
func containsIgnoreCase(str, substr string) bool {
	return strings.Contains(strings.ToLower(str), strings.ToLower(substr))
}

// CountingWriter wraps an io.Writer and counts bytes written
type CountingWriter struct {
	writer       io.Writer
	bytesWritten int64
}

func (cw *CountingWriter) Write(p []byte) (n int, err error) {
	n, err = cw.writer.Write(p)
	cw.bytesWritten += int64(n)
	return n, err
}
