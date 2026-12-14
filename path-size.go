package code

import (
	"fmt"
	"io/fs"
	"os"
	"strings"
)

const ROOT = "."

// GetPathSize returns the formatted size and path separated by a tab.
func GetPathSize(path string, recursive, human, includeHidden bool) (string, error) {
	size, err := calculatePathSize(path, includeHidden, recursive)
	if err != nil {
		return "", err
	}

	return FormatSize(size, human) + "\t" + path, nil
}

func calculatePathSize(path string, includeHidden, recursive bool) (int64, error) {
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

	var size int64
	err = fs.WalkDir(os.DirFS(path), ROOT, func(entryPath string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		skipHidden := !includeHidden && isHidden(entry.Name())
		if entry.IsDir() {
			if skipHidden || (!recursive && entryPath != ROOT) {
				return fs.SkipDir
			}
			return nil
		}
		if skipHidden {
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}
		size += info.Size()
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("walk %q: %w", path, err)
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
