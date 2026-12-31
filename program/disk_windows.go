package main

import (
	"os/exec"
	"syscall"
	"unsafe"
)

func volnoNaDisku(slozka string) int64 {
	p, err := syscall.UTF16PtrFromString(slozka)
	if err != nil {
		return -1
	}
	var volno uint64
	r, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetDiskFreeSpaceExW").Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&volno)), 0, 0)
	if r == 0 {
		return -1
	}
	return int64(volno)
}

// 0x8 = DETACHED_PROCESS: server běží dál bez okna, i když se spouštěč zavře.
func oddel(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x8, HideWindow: true} }

func otevri(adresa string) error {
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", adresa).Start()
}
