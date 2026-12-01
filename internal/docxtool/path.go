package docxtool

import (
	"context"
	"os"
)

func resolveReadablePath(_ context.Context, path string) string { return path }

func resolveWritablePath(_ context.Context, path string) string { return path }

func filePerm(path string, def os.FileMode) os.FileMode {
	if info, err := os.Stat(path); err == nil {
		return info.Mode().Perm()
	}
	return def
}
