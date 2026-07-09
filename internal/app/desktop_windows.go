//go:build windows

package app

import "os/exec"

func configureDetachedCommand(cmd *exec.Cmd) {}
