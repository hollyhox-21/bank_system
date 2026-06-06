package api

import (
	"os"
	"path/filepath"
)

func frontendDir() string {
	candidates := []string{"frontend", "../../frontend", "../../../frontend"}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}
	return "frontend"
}

func frontendFile(name string) string {
	return filepath.Join(frontendDir(), name)
}
