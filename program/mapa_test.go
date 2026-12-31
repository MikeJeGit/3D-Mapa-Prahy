package main

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func podepis(t *testing.T, telo string) ([]byte, string) {
	v, s, _ := ed25519.GenerateKey(nil)
	der, _ := x509.MarshalPKIXPublicKey(v)
	b, _ := json.Marshal(map[string]string{"telo": telo, "podpis": base64.StdEncoding.EncodeToString(ed25519.Sign(s, []byte(telo)))})
	return b, base64.StdEncoding.EncodeToString(der)
}

const dobry = `{"format":3,"poradi":1,"verze":"v1","prvni":"A","nazvy":["A"],"ctvrti":{"A":["e-744_n-1043"]},"ctverce":{"e-744_n-1043":{"cesta":"ctverce/x.gz","bajtu":9,"sha256":"` + "0123456789012345678901234567890123456789012345678901234567890123" + `"}}}`

func TestSeznam(t *testing.T) {
	b, k := podepis(t, dobry)
	if _, err := overSeznam(b, k); err != nil {
		t.Fatal(err)
	}
	if _, err := overSeznam(b, klic); err == nil {
		t.Fatal("prošel cizí klíč")
	}
	for _, z := range [][2]string{{"ctverce/x.gz", "../../x.gz"}, {"ctverce/x.gz", "https://zly.example/x.gz"}, {`"bajtu":9`, `"bajtu":99999999999`}, {`["e-744_n-1043"]`, `["e-1"]`}, {`"format":3`, `"format":4`}, {`"prvni":"A"`, `"prvni":"B"`}, {`"nazvy":["A"]`, `"nazvy":["C"]`}} {
		b, k := podepis(t, strings.Replace(dobry, z[0], z[1], 1))
		if _, err := overSeznam(b, k); err == nil {
			t.Errorf("prošlo %s", z[1])
		}
	}
}

func TestPlnyDisk(t *testing.T) {
	var s Seznam
	json.Unmarshal([]byte(dobry), &s)
	a := &Appka{slozka: t.TempDir(), s: &s, st: map[string]Soubor{}, prace: &Prace{}}
	defer func(f func(string) int64) { volno = f }(volno)
	volno = func(string) int64 { return rezerva }
	if err := a.spustStahovani("A", s.Ctvrti["A"]); err == nil || !strings.Contains(err.Error(), "na disku je volných") {
		t.Fatal(err)
	}
}

func TestStav(t *testing.T) {
	defer func(k string) { klic = k }(klic)
	telo := `{"druh":"stav","format":1,"poradi":3,"chyby":[{"id":"M-001","stav":"vime"}]}`
	b, k := podepis(t, telo)
	if _, err := overStav(b); err == nil {
		t.Fatal("prošel cizí klíč")
	}
	klic = k
	if s, err := overStav(b); err != nil || s.Chyby[0].Id != "M-001" {
		t.Fatal(err)
	}
	if _, err := overSeznam(b, k); err == nil {
		t.Fatal("stav prošel jako seznam")
	}
	b, klic = podepis(t, dobry)
	if _, err := overStav(b); err == nil {
		t.Fatal("seznam prošel jako stav")
	}
}

func TestZnacka(t *testing.T) {
	a := &Appka{slozka: t.TempDir()}
	x, _ := a.znacka("M-001")
	y, _ := a.znacka("M-001")
	z, _ := a.znacka("M-002")
	if x != y || x == z || len(x) != 32 {
		t.Fatal(x, y, z)
	}
}
