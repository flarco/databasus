package tests

import (
	"databasus-backend/internal/util/tools"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Test_ClickHouseVersionCompatibility_BackupVersionHigherThanRestore tests version compatibility checks
func Test_ClickHouseVersionCompatibility_BackupVersionHigherThanRestore(t *testing.T) {
	cases := []struct {
		name           string
		backupVersion  tools.ClickHouseVersion
		restoreVersion tools.ClickHouseVersion
		expectedHigher bool
	}{
		{
			name:           "Backup 24.3, Restore 22.3 - Should be higher",
			backupVersion:  tools.ClickHouseVersion24_3,
			restoreVersion: tools.ClickHouseVersion22_3,
			expectedHigher: true,
		},
		{
			name:           "Backup 23.8, Restore 22.3 - Should be higher",
			backupVersion:  tools.ClickHouseVersion23_8,
			restoreVersion: tools.ClickHouseVersion22_3,
			expectedHigher: true,
		},
		{
			name:           "Backup 22.8, Restore 22.3 - Should be higher",
			backupVersion:  tools.ClickHouseVersion22_8,
			restoreVersion: tools.ClickHouseVersion22_3,
			expectedHigher: true,
		},
		{
			name:           "Backup 22.3, Restore 22.3 - Should NOT be higher",
			backupVersion:  tools.ClickHouseVersion22_3,
			restoreVersion: tools.ClickHouseVersion22_3,
			expectedHigher: false,
		},
		{
			name:           "Backup 22.3, Restore 23.8 - Should NOT be higher",
			backupVersion:  tools.ClickHouseVersion22_3,
			restoreVersion: tools.ClickHouseVersion23_8,
			expectedHigher: false,
		},
		{
			name:           "Backup 22.3, Restore 24.3 - Should NOT be higher",
			backupVersion:  tools.ClickHouseVersion22_3,
			restoreVersion: tools.ClickHouseVersion24_3,
			expectedHigher: false,
		},
		{
			name:           "Backup 23.3, Restore 23.8 - Should NOT be higher",
			backupVersion:  tools.ClickHouseVersion23_3,
			restoreVersion: tools.ClickHouseVersion23_8,
			expectedHigher: false,
		},
		{
			name:           "Backup 23.8, Restore 23.3 - Should be higher",
			backupVersion:  tools.ClickHouseVersion23_8,
			restoreVersion: tools.ClickHouseVersion23_3,
			expectedHigher: true,
		},
		{
			name:           "Backup 24.3, Restore 24.3 - Should NOT be higher",
			backupVersion:  tools.ClickHouseVersion24_3,
			restoreVersion: tools.ClickHouseVersion24_3,
			expectedHigher: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := tools.IsBackupClickHouseVersionHigherThanRestoreVersion(tc.backupVersion, tc.restoreVersion)
			assert.Equal(t, tc.expectedHigher, result, "Version comparison result should match expected")
		})
	}
}

// Test_ClickHouseVersionEnum_GetVersion tests version enum parsing
func Test_ClickHouseVersionEnum_GetVersion(t *testing.T) {
	cases := []struct {
		versionStr string
		expected   tools.ClickHouseVersion
	}{
		{"22.3", tools.ClickHouseVersion22_3},
		{"22.8", tools.ClickHouseVersion22_8},
		{"23.3", tools.ClickHouseVersion23_3},
		{"23.8", tools.ClickHouseVersion23_8},
		{"24.3", tools.ClickHouseVersion24_3},
	}

	for _, tc := range cases {
		t.Run("Parse "+tc.versionStr, func(t *testing.T) {
			result := tools.GetClickHouseVersionEnum(tc.versionStr)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// Test_ClickHouseVersionEnum_InvalidVersion tests invalid version handling
func Test_ClickHouseVersionEnum_InvalidVersion(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			// Expected panic for invalid version
			assert.Contains(t, r, "invalid clickhouse version")
		}
	}()

	// This should panic
	tools.GetClickHouseVersionEnum("99.9")
	t.Error("Should have panicked with invalid version")
}
