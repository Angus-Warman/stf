package stf

import (
	"os"
	"path/filepath"
)

// This could return false for a file that exists but is otherwise invalid
func FileExists(filePath string) bool {
	_, err := os.Stat(filePath)

	return err == nil
}

func FileCreateParentFolders(filePath string) error {
	folder := filepath.Dir(filePath)

	return os.MkdirAll(folder, 0755)
}
