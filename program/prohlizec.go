package main

// Kterým prohlížečem mapu otevřít. V Opeře mapa lidem padala, proto ji program otevře jinde, když je kde.
// Výchozí prohlížeč v systému zůstává, jak je.

import (
	"net/url"
	"os/exec"
	"strings"
)

// prohlizec je jméno pro člověka a to, čím ho systém spustí (Mac: označení aplikace, Windows: cesta k programu).
type prohlizec struct{ jmeno, cim string }

// jeOpera pozná Operu i Operu GX podle označení od systému: com.operasoftware.OperaGX, OperaStable, Opera GXStable nebo cesta k opera.exe.
func jeOpera(oznaceni string) bool {
	o := strings.ToLower(oznaceni)
	if i := strings.LastIndexAny(o, `\/`); i >= 0 { // cesta: rozhoduje jen program a jeho složka, ne jméno člověka v ní
		slozka := o[:i]
		slozka = slozka[strings.LastIndexAny(slozka, `\/`)+1:]
		return o[i+1:] == "opera.exe" || o[i+1:] == "launcher.exe" && strings.HasPrefix(slozka, "opera")
	}
	return strings.HasPrefix(o, "opera") || strings.HasPrefix(o, "com.operasoftware.")
}

// kamOtevrit vrátí prohlížeč, který má mapu otevřít místo výchozího. Prázdný = nech výchozí.
func kamOtevrit(vychozi string, jine []prohlizec) prohlizec {
	if jeOpera(vychozi) && len(jine) > 0 {
		return jine[0]
	}
	return prohlizec{}
}

// otevriMapu otevře Přehled. Když Opera ustoupila jinému prohlížeči, Přehled to řekne jednou větou.
func otevriMapu(adresa string) error {
	if v := vychoziProhlizec(); jeOpera(v) {
		if p := kamOtevrit(v, jineProhlizece()); p.cim != "" {
			if spustProhlizec(p, adresa+"?misto_opery="+url.QueryEscape(p.jmeno)) == nil {
				return nil
			}
		}
	}
	return otevri(adresa)
}

func vystup(c *exec.Cmd) string { b, _ := c.Output(); return strings.TrimSpace(string(b)) }
