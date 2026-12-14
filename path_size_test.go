package code

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetPathSize_File(t *testing.T) {
	path := filepath.Join("testdata", "test.txt")
	line, err := GetPathSize(path, false, false, false)
	require.NoError(t, err)
	require.Equal(t, "6B\t"+path, line)
}

func TestGetPathSize_Directory(t *testing.T) {
	path := filepath.Join("testdata", "directory")
	line, err := GetPathSize(path, false, false, false)
	require.NoError(t, err)
	require.Equal(t, "13B\t"+path, line)
}

func TestGetPathSize_IncludeHidden(t *testing.T) {
	path := filepath.Join("testdata", "directory")
	line, err := GetPathSize(path, false, false, true)
	require.NoError(t, err)
	require.Equal(t, "20B\t"+path, line)
}

func TestGetPathSize_Recursive(t *testing.T) {
	line, err := GetPathSize("testdata", true, false, false)
	require.NoError(t, err)
	require.Equal(t, "27B\ttestdata", line)

	line, err = GetPathSize("testdata", true, false, true)
	require.NoError(t, err)
	require.Equal(t, "41B\ttestdata", line)
}

func TestGetPathSize_HiddenPath(t *testing.T) {
	for _, name := range []string{".hidden.txt", ".hidden-directory"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join("testdata", "directory", name)
			line, err := GetPathSize(path, false, false, false)
			require.NoError(t, err)
			require.Equal(t, "0B\t"+path, line)

			line, err = GetPathSize(path, false, false, true)
			require.NoError(t, err)
			require.Equal(t, "7B\t"+path, line)
		})
	}
}

func TestGetPathSize_EmptyDirectory(t *testing.T) {
	path := t.TempDir()
	line, err := GetPathSize(path, false, false, false)
	require.NoError(t, err)
	require.Equal(t, "0B\t"+path, line)
}

func TestGetPathSize_Human(t *testing.T) {
	path := filepath.Join(t.TempDir(), "output.dat")
	require.NoError(t, os.WriteFile(path, make([]byte, 1536), 0o600))

	line, err := GetPathSize(path, false, true, false)
	require.NoError(t, err)
	require.Equal(t, "1.5KB\t"+path, line)
}

func TestFormatSize_Bytes(t *testing.T) {
	require.Equal(t, "25165824B", FormatSize(24*1024*1024, false))
}

func TestFormatSize_Human(t *testing.T) {
	tests := []struct {
		name string
		size int64
		want string
	}{
		{name: "zero", size: 0, want: "0B"},
		{name: "bytes", size: 1023, want: "1023B"},
		{name: "kilobytes", size: 1 << 10, want: "1.0KB"},
		{name: "fractional kilobytes", size: 1536, want: "1.5KB"},
		{name: "megabytes", size: 24 << 20, want: "24.0MB"},
		{name: "gigabytes", size: 1 << 30, want: "1.0GB"},
		{name: "terabytes", size: 1 << 40, want: "1.0TB"},
		{name: "petabyte in terabytes", size: 1 << 50, want: "1024.0TB"},
		{name: "exabyte in terabytes", size: 1 << 60, want: "1048576.0TB"},
		{name: "maximum size in terabytes", size: math.MaxInt64, want: "8388608.0TB"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, FormatSize(tc.size, true))
		})
	}
}
