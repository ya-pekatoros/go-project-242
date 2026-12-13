package code

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetPathSize_File(t *testing.T) {
	size, err := GetPathSize(filepath.Join("testdata", "test.txt"))
	require.NoError(t, err)
	require.Equal(t, int64(6), size)
}

func TestGetPathSize_Directory(t *testing.T) {
	size, err := GetPathSize(filepath.Join("testdata", "directory"))
	require.NoError(t, err)
	require.Equal(t, int64(6+7), size)
}

func TestGetPathSize_EmptyDirectory(t *testing.T) {
	size, err := GetPathSize(t.TempDir())
	require.NoError(t, err)
	require.Equal(t, int64(0), size)
}
