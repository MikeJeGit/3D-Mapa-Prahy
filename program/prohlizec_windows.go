package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

// prirazeni se zeptá Windows, co otevírá adresy http. co: 20 = označení (OperaStable, ChromeHTML), 2 = cesta k programu.
func prirazeni(co uintptr) string {
	http, _ := syscall.UTF16PtrFromString("http")
	b := make([]uint16, 1024)
	n := uint32(len(b))
	r, _, _ := syscall.NewLazyDLL("shlwapi.dll").NewProc("AssocQueryStringW").Call(0x1000, co, uintptr(unsafe.Pointer(http)), 0, uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&n)))
	if r != 0 {
		return ""
	}
	return syscall.UTF16ToString(b)
}

func vychoziProhlizec() string {
	if o := prirazeni(20); jeOpera(o) {
		return o
	}
	return prirazeni(2)
}

func jineProhlizece() (p []prohlizec) {
	for _, x := range []struct{ jmeno, cesta string }{{"Chrome", `Google\Chrome\Application\chrome.exe`}, {"Edge", `Microsoft\Edge\Application\msedge.exe`}} {
		for _, k := range []string{"ProgramFiles", "ProgramFiles(x86)", "ProgramW6432", "LocalAppData"} {
			if d := os.Getenv(k); d != "" {
				if f := filepath.Join(d, x.cesta); jeProgram(f) {
					p = append(p, prohlizec{x.jmeno, f})
					break
				}
			}
		}
	}
	return
}

// Nečeká se na konec: prohlížeč, který ještě neběžel, zůstane otevřený.
func spustProhlizec(p prohlizec, adresa string) error { return exec.Command(p.cim, adresa).Start() }

// spustPresOpenGL potřebuje vlastní složku prohlížeče, jinak by běžící Chrome volbu přeskočil.
func spustPresOpenGL(p prohlizec, slozka, adresa string) error {
	return exec.Command(p.cim, "--user-data-dir="+filepath.Join(slozka, "okno"), "--use-angle=gl", "--no-first-run", "--no-default-browser-check", "--app="+adresa).Start()
}

func jeProgram(f string) bool { s, err := os.Stat(f); return err == nil && s.Mode().IsRegular() }
