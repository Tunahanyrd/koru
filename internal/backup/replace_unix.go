//go:build !windows

package backup

import "os"

func replaceArchiveFile(stagedPath, destinationPath string) error {
	return os.Rename(stagedPath, destinationPath)
}
