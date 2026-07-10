//go:build windows

package backup

import "golang.org/x/sys/windows"

func replaceArchiveFile(stagedPath, destinationPath string) error {
	from, err := windows.UTF16PtrFromString(stagedPath)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(destinationPath)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(
		from,
		to,
		windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH,
	)
}
