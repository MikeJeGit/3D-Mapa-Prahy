package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestOperaUstoupi(t *testing.T) {
	for o, chci := range map[string]bool{"com.operasoftware.Opera": true, "com.operasoftware.OperaGX": true, "OperaStable": true, "Opera GXStable": true,
		`C:\Users\nekdo\AppData\Local\Programs\Opera GX\opera.exe`: true, `C:\Program Files\Opera\launcher.exe`: true,
		`C:\Users\opera\AppData\Local\Google\Chrome\Application\chrome.exe`: false, `C:\Hry\launcher.exe`: false, "ChromeHTML": false, "MSEdgeHTM": false, "com.google.Chrome": false, "com.apple.Safari": false, "com.vivaldi.Vivaldi": false, "": false} {
		if jeOpera(o) != chci {
			t.Errorf("%q: čekal jsem %v", o, chci)
		}
	}
	chrome, edge := prohlizec{"Chrome", "c"}, prohlizec{"Edge", "e"}
	if kamOtevrit("OperaStable", []prohlizec{chrome, edge}) != chrome || kamOtevrit("OperaStable", []prohlizec{edge}) != edge {
		t.Error("místo Opery má být první nainstalovaný: Chrome, pak Edge")
	}
	if kamOtevrit("OperaStable", nil) != (prohlizec{}) || kamOtevrit("MSEdgeHTM", []prohlizec{chrome}) != (prohlizec{}) {
		t.Error("bez náhrady a u jiného výchozího prohlížeče se nic nemění")
	}
}

func TestNacitaniPozna(t *testing.T) {
	const ua, a, b = "Prohlizec/1", "aaaaaaaaaaaaaaaa", "bbbbbbbbbbbbbbbb"
	f := filepath.Join(t.TempDir(), "nacitani.json")
	nove := func() *nacitani { n := &nacitani{}; n.nacti(f); return n }
	otevri := func(n *nacitani) func() { _, pryc := n.zije(a); n.zacni(a, ua, nil, false); return pryc }

	n := nove()
	pryc := otevri(n)
	if n.zacni(b, ua, nil, false) {
		t.Error("druhé okno vedle běžícího není pád")
	}
	n.skonci(b)
	pryc()
	if !nove().zacni(b, ua, nil, false) { // i po novém spuštění programu
		t.Error("okno zmizelo bez ohlášení, má to být pád")
	}
	n = nove()
	n.skonci(b)
	otevri(n)()
	n.skonci(a)
	if n.zacni(b, ua, nil, false) {
		t.Error("ohlášené zavření není pád")
	}
	n.skonci(b)
	otevri(n)()
	if n.zacni(b, ua, []string{a}, false) {
		t.Error("zavření zapsané jen v prohlížeči není pád")
	}
	n.skonci(b)
	otevri(n)()
	if n.zacni(b, "Jiny/1", nil, false) {
		t.Error("pád jinde neubírá kvalitu tady")
	}
	if n.zacni(b, ua, nil, true) {
		t.Error("uspaná karta není pád")
	}
}

func TestSpadlyRamecek(t *testing.T) {
	n := &nacitani{}
	n.nacti(filepath.Join(t.TempDir(), "nacitani.json"))
	const o = "aaaaaaaaaaaaaaaa"
	spadlo, pryc := n.zije(o)
	defer pryc()
	_, r0 := n.zije(o + "r0")
	_, r1 := n.zije(o + "r1")
	r0()
	r1()
	_, zpet := n.zije(o + "r1") // přerušené spojení se vrátilo
	defer zpet()
	select {
	case k := <-spadlo:
		if k != o+"r0" {
			t.Fatal(k)
		}
	case <-time.After(navrat + 2*time.Second):
		t.Fatal("obal se o pádu nedozvěděl")
	}
	select {
	case k := <-spadlo:
		t.Fatal("navíc", k)
	case <-time.After(500 * time.Millisecond):
	}
}
