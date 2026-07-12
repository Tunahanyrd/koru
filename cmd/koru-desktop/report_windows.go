//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

const messageBoxIconError = 0x00000010

var messageBoxW = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")

func reportStartupError(err error) {
	title, titleErr := syscall.UTF16PtrFromString("Koru")
	message, messageErr := syscall.UTF16PtrFromString(fmt.Sprintf("Koru could not start.\r\n\r\n%v", err))
	if titleErr != nil || messageErr != nil {
		return
	}
	messageBoxW.Call(
		0,
		uintptr(unsafe.Pointer(message)),
		uintptr(unsafe.Pointer(title)),
		messageBoxIconError,
	)
}
