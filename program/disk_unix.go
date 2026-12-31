//go:build !windows

package main

import (
	"os/exec"
	"runtime"
	"syscall"
)

func volnoNaDisku(slozka string) int64 {
	var s syscall.Statfs_t
	if syscall.Statfs(slozka, &s) != nil {
		return -1
	}
	return int64(s.Bavail) * int64(s.Bsize)
}

func oddel(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

func otevri(adresa string) error {
	if runtime.GOOS == "darwin" {
		return exec.Command("/usr/bin/open", adresa).Start()
	}
	return exec.Command("xdg-open", adresa).Start()
}
