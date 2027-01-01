package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestOtiskPodlePredpisu(t *testing.T) {
	for taj, chci := range map[string]string{
		strings.Repeat("00", 32): "0f28c2c9327656bab56f28af86eb53ae9485dce18395480eda88d608a115a38a",
		"000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f": "a3187f9a0afa15403b4a7ea248d40a073d72373252a8ddbd4d859393d7ca0a46",
	} {
		if o := (identita{Tajemstvi: taj}).otisk(); o != chci {
			t.Errorf("%s: %s", taj[:8], o)
		}
	}
}

func TestIdentitaVydrzi(t *testing.T) {
	d := t.TempDir()
	i, err := (&Appka{slozka: d}).identita()
	if err != nil || !i.platna() {
		t.Fatal(i, err)
	}
	j, _ := (&Appka{slozka: d}).identita() // nová verze nebo nová instalace nad stejnou složkou
	if i != j {
		t.Fatal("po novém spuštění je jiný")
	}
	if s, _ := os.Stat(filepath.Join(d, souborIdentity)); s.Mode().Perm()&0o077 != 0 && os.PathSeparator == '/' {
		t.Error("čitelný i pro ostatní", s.Mode())
	}
	k, _ := (&Appka{slozka: t.TempDir()}).identita()
	if k.Kod == i.Kod || k.Tajemstvi == i.Tajemstvi {
		t.Fatal("dva počítače mají totéž")
	}
	f := filepath.Join(d, souborIdentity)
	os.WriteFile(f, []byte(`{"kod":"1`), 0o600)
	a := &Appka{slozka: d}
	if _, err := a.identita(); err == nil || a.hlasici() != nil {
		t.Fatal("poškozený soubor tiše nahradil novým")
	}
	if b, _ := os.ReadFile(f); string(b) != `{"kod":"1` {
		t.Fatal("poškozený soubor přepsal")
	}
	if a.obnov(i) != nil {
		t.Fatal("poškozený nejde obnovit")
	}
	if j, _ := a.identita(); j != i {
		t.Fatal(j)
	}
}

func TestKodMaVzdyOsmCislic(t *testing.T) {
	nula := false
	for range 500 {
		k, err := novyKod()
		if err != nil || !reKod.MatchString(k) {
			t.Fatal(k, err)
		}
		nula = nula || k[0] == '0'
	}
	if !nula {
		t.Error("nikdy nezačíná nulou")
	}
}

func TestPrenos(t *testing.T) {
	a, b := &Appka{slozka: t.TempDir()}, &Appka{slozka: t.TempDir()}
	i, _ := a.identita()
	stary, _ := b.identita()
	p := i.prenos()
	j, ok := zPrenosu(" " + strings.ToUpper(p[:30]) + "\n " + p[30:] + "\r\n")
	if !ok || j.Kod != i.Kod || j.otisk() != i.otisk() {
		t.Fatal("opsaný text nejde použít")
	}
	for n := range p { // každý jeden překlep se pozná
		z := byte('0')
		if p[n] == '0' {
			z = '1'
		}
		if _, ok := zPrenosu(p[:n] + string(z) + p[n+1:]); ok {
			t.Fatalf("překlep na místě %d prošel", n)
		}
	}
	for _, x := range []string{"", i.Kod, i.Kod + "-" + i.Tajemstvi, "--", p + "-"} {
		if _, ok := zPrenosu(x); ok {
			t.Errorf("prošlo %q", x)
		}
	}
	if b.obnov(j) != nil || b.obnov(j) != nil {
		t.Fatal("obnova")
	}
	if n, _ := b.identita(); n.otisk() != i.otisk() || n.Kod != i.Kod {
		t.Fatal("druhý počítač má jiný")
	}
	m, _ := filepath.Glob(b.slozka + "/identifikator-predchozi-*.json")
	if len(m) != 1 {
		t.Fatal("dosavadní měl zůstat stranou právě jednou", m)
	}
	if x, _ := os.ReadFile(m[0]); !strings.Contains(string(x), stary.Tajemstvi) {
		t.Fatal("stranou je něco jiného")
	}
}

// Příjem, který se chová podle funkce a pamatuje si údaje.
func prijemIdentity(t *testing.T, f func(cesta string, u map[string]any) (int, string)) (*Appka, func(string), func() []map[string]any) {
	t.Helper()
	a, _, nakresli := rozestupTest(t)
	var mu sync.Mutex
	var prislo []map[string]any
	s := httptest.NewServer(http.HandlerFunc(func(o http.ResponseWriter, q *http.Request) {
		b, _ := io.ReadAll(q.Body)
		u := map[string]any{"cesta": q.URL.Path}
		json.Unmarshal(b[:bytes.IndexByte(b, '\n')], &u)
		mu.Lock()
		prislo = append(prislo, u)
		mu.Unlock()
		stav, telo := f(q.URL.Path, u)
		o.WriteHeader(stav)
		io.WriteString(o, telo)
	}))
	t.Cleanup(s.Close)
	adresaPrijmu = s.URL
	return a, nakresli, func() []map[string]any { mu.Lock(); defer mu.Unlock(); return append([]map[string]any{}, prislo...) }
}

func TestHlasiciJdeSNovymHlasenim(t *testing.T) {
	a, nakresli, prislo := prijemIdentity(t, func(string, map[string]any) (int, string) { return 201, `{"cislo":"H-261231-ABCDEFGHJK"}` })
	i, _ := a.identita()
	nakresli("hlaseni00001")
	if _, err := a.dorovnej(a.cestaHlaseni("hlaseni00001")); err != nil {
		t.Fatal(err)
	}
	p := prislo()
	h, _ := p[0]["hlasici"].(map[string]any)
	if len(p) != 1 || len(h) != 3 || h["kod"] != i.Kod || h["otisk"] != i.otisk() || h["appka"] != "program" {
		t.Fatal(p)
	}
	if b, _ := json.Marshal(p); strings.Contains(string(b), i.Tajemstvi) || strings.Contains(string(b), i.prenos()[9:73]) {
		t.Fatal("ven odešlo tajemství")
	}
}

func TestObsazenyKod(t *testing.T) {
	prvni := true
	a, nakresli, prislo := prijemIdentity(t, func(string, map[string]any) (int, string) {
		if prvni {
			prvni = false
			return 201, `{"cislo":"H-261231-ABCDEFGHJK","hlasici_obsazeno":true}`
		}
		return 201, `{"cislo":"H-261231-ABCDEFGHJL"}`
	})
	i, _ := a.identita()
	nakresli("hlaseni00001")
	c, err := a.dorovnej(a.cestaHlaseni("hlaseni00001"))
	j, _ := a.identita()
	if err != nil || c == "" || j.Kod == i.Kod || j.Tajemstvi != i.Tajemstvi || j.Predtim != i.Kod {
		t.Fatal(c, err, i, j)
	}
	a.kodObsazen(i.Kod) // opožděný příznak ke starému kódu nový nezmění
	if k, _ := a.identita(); k != j {
		t.Fatal("změnil se podruhé")
	}
	for a.doNoveho() > 0 {
	}
	nakresli("hlaseni00002")
	a.dorovnej(a.cestaHlaseni("hlaseni00002"))
	p := prislo()
	h, _ := p[1]["hlasici"].(map[string]any)
	if len(p) != 2 || h["kod"] != j.Kod || h["otisk"] != i.otisk() {
		t.Fatal(p)
	}
}

// Starší příjem pole nezná a odmítne ho i s hlášením. Hlášení se nesmí ztratit.
func TestStarsiPrijemBezPole(t *testing.T) {
	a, nakresli, prislo := prijemIdentity(t, func(_ string, u map[string]any) (int, string) {
		if u["hlasici"] != nil {
			return 400, `{}`
		}
		return 201, `{"cislo":"H-261231-ABCDEFGHJK"}`
	})
	nakresli("hlaseni00001")
	f := a.cestaHlaseni("hlaseni00001")
	if c, err := a.dorovnej(f); err != nil || c == "" || jeSoubor(f+".odmitnuto") || len(prislo()) != 2 {
		t.Fatal(c, err, len(prislo()))
	}
}

func TestPotvrzeni(t *testing.T) {
	defer func(w string) { webHlaseni = w }(webHlaseni)
	a := &Appka{slozka: t.TempDir()}
	webHlaseni = ""
	if s, _ := a.potvrd("ABCD2345"); s != 404 {
		t.Fatal("bez webu má být vypnuté", s)
	}
	var telo map[string]string
	stav, cesta := 200, ""
	s := httptest.NewServer(http.HandlerFunc(func(o http.ResponseWriter, q *http.Request) {
		cesta = q.Method + " " + q.URL.String()
		telo = nil
		json.NewDecoder(q.Body).Decode(&telo)
		o.WriteHeader(stav)
	}))
	defer s.Close()
	webHlaseni = s.URL
	i, _ := a.identita()
	if s, x := a.potvrd(" abcd-2345 "); s != 204 {
		t.Fatal(s, x)
	}
	if cesta != "POST /api/overeni" || len(telo) != 3 || telo["identifikator"] != i.Kod || telo["jednorazove"] != "ABCD2345" || len(telo["klic"]) != 64 || telo["klic"] == i.Tajemstvi || telo["klic"] == i.otisk() {
		t.Fatal(cesta, telo)
	}
	for _, z := range [][2]int{{422, 422}, {429, 429}, {500, 502}, {302, 502}, {503, 502}} {
		stav = z[0]
		if s, x := a.potvrd("ABCD2345"); s != z[1] || x == "" {
			t.Errorf("%d: %d %s", z[0], s, x)
		}
	}
	telo = nil
	if s, _ := a.potvrd("ABC"); s != 400 || telo != nil {
		t.Error("nesmysl odešel")
	}
	webHlaseni = "http://priklad.cz"
	if s, _ := a.potvrd("ABCD2345"); s != 404 {
		t.Error("klíč by šel bez šifrování", s)
	}
}
