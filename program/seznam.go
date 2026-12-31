package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
)

// Soubor je jeden řádek podepsaného seznamu: odkud, jak velký a jaký má mít otisk.
type Soubor struct {
	Cesta  string `json:"cesta"`
	Bajtu  int64  `json:"bajtu"`
	Sha256 string `json:"sha256"`
	Verze  string `json:"verze"`
}

type Seznam struct {
	Format  int                 `json:"format"`
	Poradi  int64               `json:"poradi"`
	Verze   string              `json:"verze"`
	Ctverce map[string]Soubor   `json:"ctverce"`
	Drobne  map[string]Soubor   `json:"drobne"`
	Ctvrti  map[string][]string `json:"ctvrti"`
	Prvni   string              `json:"prvni"`
	Nazvy   []string            `json:"nazvy"` // čtvrti v pořadí od středu města
	// Mapa vychází po částech. Tady jsou čtverce, které ještě nevyšly, podle čtvrtí.
	Pripravujeme map[string][]string `json:"pripravujeme"`
}

var (
	reCtverec = regexp.MustCompile(`^e-\d{3}_n-\d{4}$`)
	reOtisk   = regexp.MustCompile(`^[0-9a-f]{64}$`)
	reCesta   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*(/[a-z0-9][a-z0-9_-]*)*\.[a-z0-9]{1,5}$`)
	reVerze   = regexp.MustCompile(`^[\w.-]{1,40}$`)
)

const nejvetsiSoubor = 64 << 20

func otisk(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

// rozbal vrátí tělo, jen když je podepsané naším klíčem.
func rozbal(text []byte, klic string) ([]byte, error) {
	var obal struct{ Telo, Podpis string }
	if err := json.Unmarshal(text, &obal); err != nil {
		return nil, err
	}
	der, err := base64.StdEncoding.DecodeString(klic)
	if err != nil {
		return nil, err
	}
	k, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, err
	}
	verejny, ok := k.(ed25519.PublicKey)
	podpis, err := base64.StdEncoding.DecodeString(obal.Podpis)
	if !ok || err != nil || !ed25519.Verify(verejny, []byte(obal.Telo), podpis) {
		return nil, errors.New("podpis nesedí")
	}
	return []byte(obal.Telo), nil
}

// overSeznam pustí jen seznam podepsaný naším klíčem, ve kterém má všechno čekaný tvar.
func overSeznam(text []byte, klic string) (*Seznam, error) {
	telo, err := rozbal(text, klic)
	if err != nil {
		return nil, err
	}
	var s Seznam
	if err := json.Unmarshal(telo, &s); err != nil {
		return nil, err
	}
	if s.Format != 3 || s.Poradi < 1 || !reVerze.MatchString(s.Verze) || len(s.Ctverce) == 0 || len(s.Ctverce) > 2000 || len(s.Drobne) > 2000 {
		return nil, errors.New("neznámý tvar seznamu")
	}
	dobry := func(f Soubor) bool {
		return reCesta.MatchString(f.Cesta) && reOtisk.MatchString(f.Sha256) && f.Bajtu > 0 && f.Bajtu <= nejvetsiSoubor
	}
	for j, f := range s.Ctverce {
		if !reCtverec.MatchString(j) || !dobry(f) {
			return nil, errors.New("vadný záznam čtverce " + j)
		}
	}
	for j, f := range s.Drobne {
		if !reCesta.MatchString(j) || !dobry(f) {
			return nil, errors.New("vadný záznam souboru")
		}
	}
	for _, c := range s.Ctvrti {
		for _, j := range c {
			if _, je := s.Ctverce[j]; !je {
				return nil, errors.New("čtvrť ukazuje na neznámý čtverec")
			}
		}
	}
	for _, c := range s.Pripravujeme {
		for _, j := range c {
			if _, je := s.Ctverce[j]; je || !reCtverec.MatchString(j) {
				return nil, errors.New("vadný seznam připravovaných částí")
			}
		}
	}
	for n := range s.Ctvrti {
		if !slices.Contains(s.Nazvy, n) {
			return nil, errors.New("čtvrť chybí v pořadí")
		}
	}
	if _, je := s.Ctvrti[s.Prvni]; !je {
		return nil, errors.New("chybí první čtvrť")
	}
	return &s, nil
}
