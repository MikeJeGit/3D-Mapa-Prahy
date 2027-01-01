//go:build !windows

package main

import (
	"errors"
	"os/exec"
	"runtime"
	"strings"
)

// zeptejSe se zeptá macOS bez okna a bez povolení: který program otevírá webové adresy a které prohlížeče tu jsou.
const zeptejSe = `ObjC.import("AppKit");const w=$.NSWorkspace.sharedWorkspace,i=u=>u.isNil()?"":ObjC.unwrap($.NSBundle.bundleWithURL(u).bundleIdentifier)||"";` +
	`[i(w.URLForApplicationToOpenURL($.NSURL.URLWithString("http://127.0.0.1/")))].concat(["com.google.Chrome","com.microsoft.edgemac","com.apple.Safari"].filter(b=>!w.URLForApplicationWithBundleIdentifier(b).isNil())).join("\n")`

func naMacu() []string {
	if runtime.GOOS != "darwin" {
		return nil
	}
	return strings.Split(vystup(exec.Command("/usr/bin/osascript", "-l", "JavaScript", "-e", zeptejSe)), "\n")
}

func vychoziProhlizec() string {
	if v := naMacu(); len(v) > 0 {
		return v[0]
	}
	return ""
}

func jineProhlizece() (p []prohlizec) {
	jmena := map[string]string{"com.google.Chrome": "Chrome", "com.microsoft.edgemac": "Edge", "com.apple.Safari": "Safari"}
	if v := naMacu(); len(v) > 1 {
		for _, b := range v[1:] {
			if jmena[b] != "" {
				p = append(p, prohlizec{jmena[b], b})
			}
		}
	}
	return
}

func spustProhlizec(p prohlizec, adresa string) error {
	return exec.Command("/usr/bin/open", "-b", p.cim, adresa).Run()
}

func spustPresOpenGL(prohlizec, string, string) error { return errors.New("jen na Windows") }
