package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Identifikátor: osm náhodných číslic, které jdou s každým novým hlášením, ať poznáme, že jsou od jednoho člověka.
// Není v něm jméno, mail ani nic o počítači. Kdo hlásil, určuje otisk tajemství; číslice jsou jen to, co se dobře opisuje.
// Leží ve složce dat, takže novou verzi i novou instalaci programu přežije. Se složkou zmizí.

// Adresa webu, kde je vidět stav hlášení. Prázdná = odkaz ani potvrzování se neukazují.
var webHlaseni = prostredi("PRAHA_WEB", "")

const souborIdentity = "identifikator.json"

var reKod = regexp.MustCompile(`^[0-9]{8}$`)

type identita struct {
	Kod       string `json:"kod"`
	Tajemstvi string `json:"tajemstvi"`         // 32 bajtů hex, z počítače odejde jen tehdy, když si ho člověk sám přenese
	Predtim   string `json:"predtim,omitempty"` // kód, který už měl někdo jiný
}

func (i identita) platna() bool { return reKod.MatchString(i.Kod) && reOtisk.MatchString(i.Tajemstvi) }

func (i identita) klic() []byte {
	t, _ := hex.DecodeString(i.Tajemstvi)
	s := sha256.Sum256(append([]byte("praha3d-klic-v1|"), t...))
	return s[:]
}

func (i identita) otisk() string { return otisk(i.klic()) }

func kontrola(i identita) string {
	s := sha256.Sum256([]byte("praha3d-prenos-v1|" + i.Kod + i.Tajemstvi))
	return hex.EncodeToString(s[:4])
}

// prenos je text pro druhý počítač. Kdo ho má, hlásí za tebe.
func (i identita) prenos() string { return i.Kod + "-" + i.Tajemstvi + "-" + kontrola(i) }

var reMezery = regexp.MustCompile(`\s+`)

func zPrenosu(t string) (identita, bool) {
	c := strings.Split(strings.ToLower(reMezery.ReplaceAllString(t, "")), "-")
	if len(c) != 3 {
		return identita{}, false
	}
	i := identita{Kod: c[0], Tajemstvi: c[1]}
	return i, i.platna() && c[2] == kontrola(i)
}

func novyKod() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(100_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%08d", n), nil
}

// identita přečte, kdo tu hlásí, a poprvé ho založí. Když soubor je, ale nejde přečíst, nový nevznikne: člověk by přišel o svoje počty.
func (a *Appka) identita() (identita, error) {
	a.identitaMu.Lock()
	defer a.identitaMu.Unlock()
	return a.identitaPodZamkem()
}

func (a *Appka) identitaPodZamkem() (i identita, err error) {
	b, err := os.ReadFile(filepath.Join(a.slozka, souborIdentity))
	if err == nil {
		if json.Unmarshal(b, &i) != nil || !i.platna() {
			return identita{}, errors.New("identifikátor je poškozený")
		}
		return i, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return identita{}, err
	}
	t := make([]byte, 32)
	if _, err = rand.Read(t); err != nil {
		return identita{}, err
	}
	i.Tajemstvi = hex.EncodeToString(t)
	if i.Kod, err = novyKod(); err != nil {
		return identita{}, err
	}
	return i, a.ulozIdentitu(i)
}

func (a *Appka) ulozIdentitu(i identita) error {
	b, _ := json.Marshal(i)
	f := filepath.Join(a.slozka, souborIdentity)
	h, err := os.OpenFile(f+".nove", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = h.Write(b)
	if err == nil {
		err = h.Sync() // výpadek proudu nesmí nechat prázdný soubor
	}
	if e := h.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f+".nove", f)
}

// hlasici je údaj, který jde s novým hlášením. Když identifikátor nejde přečíst, hlášení odejde bez něj.
func (a *Appka) hlasici() map[string]string {
	i, err := a.identita()
	if err != nil {
		return nil
	}
	return map[string]string{"kod": i.Kod, "otisk": i.otisk(), "appka": "program"}
}

// kodObsazen: stejných osm číslic už má někdo jiný. Vylosuje se nový kód, tajemství zůstává, takže už poslaná hlášení patří pořád sem.
func (a *Appka) kodObsazen(kod string) {
	a.identitaMu.Lock()
	defer a.identitaMu.Unlock()
	i, err := a.identitaPodZamkem()
	if err != nil || i.Kod != kod { // mezitím se už změnil
		return
	}
	for i.Kod == kod {
		if i.Kod, err = novyKod(); err != nil {
			return
		}
	}
	i.Predtim = kod
	a.ulozIdentitu(i)
}

// obnov převezme identifikátor z jiného počítače. Dosavadní zůstane na disku stranou.
func (a *Appka) obnov(i identita) error {
	a.identitaMu.Lock()
	defer a.identitaMu.Unlock()
	f := filepath.Join(a.slozka, souborIdentity)
	b, err := os.ReadFile(f)
	if err == nil {
		var s identita
		if json.Unmarshal(b, &s) == nil && s.Kod == i.Kod && s.Tajemstvi == i.Tajemstvi {
			return nil
		}
		if err := zapis(filepath.Join(a.slozka, fmt.Sprintf("identifikator-predchozi-%d.json", time.Now().UnixNano())), b); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return a.ulozIdentitu(i)
}

var reJednorazove = regexp.MustCompile(`^[A-Z0-9]{8}$`)

// potvrd pošle na web klíč a číslo z mailu. Je to jediná chvíle, kdy klíč odchází, a jen na kliknutí.
func (a *Appka) potvrd(cislo string) (int, string) {
	cislo = strings.ToUpper(strings.ReplaceAll(reMezery.ReplaceAllString(cislo, ""), "-", ""))
	if !reJednorazove.MatchString(cislo) {
		return 400, "číslo z mailu má osm znaků"
	}
	if webHlaseni == "" || !bezpecna(webHlaseni) {
		return 404, "toto ještě nejde"
	}
	i, err := a.identita()
	if err != nil {
		return 500, "identifikátor nejde přečíst"
	}
	b, _ := json.Marshal(map[string]string{"identifikator": i.Kod, "klic": hex.EncodeToString(i.klic()), "jednorazove": cislo})
	r, err := http.NewRequest("POST", webHlaseni+"/api/overeni", bytes.NewReader(b))
	if err != nil {
		return 500, "toto teď nejde"
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("User-Agent", jmenoKlienta)
	k := http.Client{Timeout: 25 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	o, err := k.Do(r)
	if err != nil {
		return 502, "nejsi připojený, zkus to za chvíli"
	}
	defer o.Body.Close()
	switch o.StatusCode {
	case 200:
		return 204, ""
	case 400, 422:
		return 422, "číslo nesedí nebo už neplatí"
	case 429:
		return 429, "teď je toho moc najednou, zkus to za minutu"
	}
	return 502, "web teď neodpovídá, zkus to za chvíli"
}

func (a *Appka) trasyIdentity(m *http.ServeMux) {
	telo := func(o http.ResponseWriter, q *http.Request) string {
		var z struct{ Text string }
		json.NewDecoder(io.LimitReader(q.Body, 2000)).Decode(&z)
		return z.Text
	}
	m.HandleFunc("GET /identifikator.json", func(o http.ResponseWriter, q *http.Request) {
		i, err := a.identita()
		if err != nil {
			http.Error(o, "identifikátor nejde přečíst", 500)
			return
		}
		posli(o, map[string]string{"kod": i.Kod, "predtim": i.Predtim, "web": webHlaseni})
	})
	// Text k přenosu jen na kliknutí, cizí stránka se k němu nedostane.
	m.HandleFunc("POST /identifikator/prenos", func(o http.ResponseWriter, q *http.Request) {
		i, err := a.identita()
		if err != nil {
			http.Error(o, "identifikátor nejde přečíst", 500)
			return
		}
		posli(o, map[string]string{"text": i.prenos()})
	})
	m.HandleFunc("POST /identifikator/obnov", func(o http.ResponseWriter, q *http.Request) {
		i, ok := zPrenosu(telo(o, q))
		if !ok {
			http.Error(o, "tento text není celý, zkopíruj ho z druhého počítače znovu", 400)
			return
		}
		if a.obnov(i) != nil {
			http.Error(o, "nejde uložit", 500)
			return
		}
		posli(o, map[string]string{"kod": i.Kod})
	})
	m.HandleFunc("POST /identifikator/potvrd", func(o http.ResponseWriter, q *http.Request) {
		if stav, t := a.potvrd(telo(o, q)); stav != 204 {
			http.Error(o, t, stav)
			return
		}
		o.WriteHeader(204)
	})
}
