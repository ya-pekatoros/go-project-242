package code

import (
	"fmt"
	"os"
	"strings"
)

// GetPathSize returns a file's size or sums the files directly in a directory.
func GetPathSize(path string, includeHidden bool) (int64, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return 0, err
	}
	if !includeHidden && isHidden(info.Name()) {
		return 0, nil
	}
	if !info.IsDir() {
		return info.Size(), nil
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return 0, err
	}

	var size int64
	for _, entry := range entries {
		if entry.IsDir() || (!includeHidden && isHidden(entry.Name())) {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			return 0, err
		}
		size += info.Size()
	}

	return size, nil
}

func isHidden(name string) bool {
	return name != "." && name != ".." && strings.HasPrefix(name, ".")
}

// FormatSize formats a byte count using binary multiples up to TB when human is true.
func FormatSize(size int64, human bool) string {
	const unitSize = 1024
	if !human || size < unitSize {
		return fmt.Sprintf("%dB", size)
	}

	units := [...]string{"B", "KB", "MB", "GB", "TB"}
	divisor := int64(1)
	unit := 0
	for unit+1 < len(units) && size/divisor >= unitSize {
		divisor *= unitSize
		unit++
	}

	return fmt.Sprintf("%.1f%s", float64(size)/float64(divisor), units[unit])
}
