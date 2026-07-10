//go:build !windows

package document

import "os"

func replaceFile(stagedPath, destinationPath string) error {
	return os.Rename(stagedPath, destinationPath)
}
