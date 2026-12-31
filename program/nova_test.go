package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestNovejsi(t *testing.T) {
	for _, z := range []struct {
		a, b string
		v    bool
	}{{"0.1", "0.2", false}, {"0.2", "0.2", false}, {"0.3", "0.2", true}, {"0.10", "0.9", true}, {"0.9", "0.10", false}, {"1.0", "0.99", true}, {"0.2.1", "0.2", true}, {"0.2.0", "0.2", false}, {"0.3", "0.2-zkouska", true}, {"", "0.2", false}, {"nesmysl", "0.2", false}, {"0.3; rm", "0.2", false}, {"99999999999999999999.1", "0.2", false}, {"-1.5", "0.2", false}} {
		if novejsi(z.a, z.b) != z.v {
			t.Errorf("%q proti %q", z.a, z.b)
		}
	}
}

// Nesmyslné pole program nesmí shodit zbytek stavu a nic nenabídne.
func TestNovyProgram(t *testing.T) {
	stary := verzeProgramu
	verzeProgramu = "0.9"
	defer func() { verzeProgramu = stary }()
	for p, chci := range map[string]string{`{"verze":"0.10","co":{"cs":"Nové","en":"New"}}`: "0.10", `{"verze":"0.9"}`: "", `{"verze":"0.8"}`: "", `null`: "", `"x"`: "", `{"verze":7}`: "", `{"verze":"abc"}`: "", `[1]`: "", ``: ""} {
		telo := `{"druh":"stav","format":1,"poradi":1,"chyby":[]`
		if p != "" {
			telo += `,"program":` + p
		}
		var s Stav
		if err := json.Unmarshal([]byte(telo+"}"), &s); err != nil {
			t.Fatalf("%s shodilo stav: %v", p, err)
		}
		if n := (&Appka{stav: &s}).novyProgram(); n["verze"] != chci {
			t.Errorf("%s: %v", p, n)
		}
	}
	if (&Appka{}).novyProgram() != nil {
		t.Error("bez stavu něco nabízí")
	}
}

// Pád uprostřed mazání: zbylý pokyn ke smazání se dokončí, i když hlášení už na disku není.
func TestDokonciMazani(t *testing.T) {
	a := &Appka{slozka: t.TempDir()}
	d := filepath.Join(a.slozka, "hlaseni")
	os.MkdirAll(d, 0o700)
	f := filepath.Join(d, "abcdefgh1.json")
	os.WriteFile(f+".zpet", nil, 0o600)
	if v := a.fronta(); len(v) != 1 || v[0] != f {
		t.Fatal(v)
	}
	if _, err := a.dorovnej(f); err != nil {
		t.Fatal(err)
	}
	if m, _ := filepath.Glob(d + "/*"); len(m) != 0 {
		t.Fatal(m)
	}
}
