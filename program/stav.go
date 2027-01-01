package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Stav je veřejný soubor stav.json: co je nahlášené, na co se čeká a na čem se dělá.
type Stav struct {
	Druh   string `json:"druh"`
	Format int    `json:"format"`
	Poradi int64  `json:"poradi"`
	Chyby  []struct {
		Id   string `json:"id"`
		Stav string `json:"stav"`
	} `json:"chyby"`
	Program json.RawMessage `json:"program"` // nejnovější vydaný program; nesmysl v něm nesmí shodit zbytek stavu
	telo    []byte
}

var reProgram = regexp.MustCompile(`^\d{1,4}(\.\d{1,4}){1,3}$`)

// novejsi porovná verze po číslech: 0.10 je víc než 0.9. Co není verze, novější není.
func novejsi(a, b string) bool {
	b, _, _ = strings.Cut(b, "-") // 0.2-zkouska
	if !reProgram.MatchString(a) || !reProgram.MatchString(b) {
		return false
	}
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range max(len(x), len(y)) {
		var m, n int
		if i < len(x) {
			m, _ = strconv.Atoi(x[i])
		}
		if i < len(y) {
			n, _ = strconv.Atoi(y[i])
		}
		if m != n {
			return m > n
		}
	}
	return false
}

// novyProgram vrátí verzi, která je na GitHubu a tady ještě ne. Nic nestahuje ani nespouští.
func (a *Appka) novyProgram() map[string]string {
	a.mu.Lock()
	s := a.stav
	a.mu.Unlock()
	var p struct {
		Verze string
		Co    struct{ Cs, En string }
	}
	if s == nil || json.Unmarshal(s.Program, &p) != nil || !novejsi(p.Verze, verzeProgramu) {
		return nil
	}
	return map[string]string{"verze": p.Verze, "cs": p.Co.Cs, "en": p.Co.En}
}

var reChyba = regexp.MustCompile(`^M-\d{3,5}$`)

func overStav(text []byte) (*Stav, error) {
	telo, err := rozbal(text, klic)
	if err != nil {
		return nil, err
	}
	var s Stav
	if err := json.Unmarshal(telo, &s); err != nil {
		return nil, err
	}
	if s.Druh != "stav" || s.Format != 1 || s.Poradi < 1 || len(s.Chyby) > 5000 {
		return nil, errors.New("neznámý tvar stavu")
	}
	s.telo = telo
	return &s, nil
}

// obnovStav vezme novější podepsaný stav. Bez internetu zůstane poslední, který tu je.
func (a *Appka) obnovStav() {
	f := filepath.Join(a.slozka, "stav-mapy.json")
	a.mu.Lock()
	a.stavOd = time.Now()
	mam := a.stav
	a.mu.Unlock()
	if mam == nil {
		if b, err := os.ReadFile(f); err == nil {
			if mam, _ = overStav(b); mam != nil {
				a.mu.Lock()
				a.stav = mam
				a.mu.Unlock()
			}
		}
	}
	b, err := stahniMaly("stav.json", 2<<20)
	if err != nil {
		return
	}
	if novy, err := overStav(b); err == nil && (mam == nil || novy.Poradi > mam.Poradi) {
		zapis(f, b)
		a.mu.Lock()
		a.stav = novy
		a.mu.Unlock()
	}
}

func (a *Appka) taky() (v map[string]bool) {
	b, _ := os.ReadFile(filepath.Join(a.slozka, "taky.json"))
	if json.Unmarshal(b, &v) != nil || v == nil {
		v = map[string]bool{}
	}
	return
}

// znacka je pro každou chybu jiná: příjem pozná dvojí kliknutí ze stejného počítače, ale dvě různé chyby k sobě nespojí.
func (a *Appka) znacka(id string) (string, error) {
	f := filepath.Join(a.slozka, "tajemstvi")
	t, err := os.ReadFile(f)
	if err != nil || len(t) != 32 {
		t = make([]byte, 32)
		rand.Read(t)
		if err := zapis(f, t); err != nil {
			return "", err
		}
	}
	s := sha256.Sum256(append(t, id...))
	return hex.EncodeToString(s[:16]), nil
}

func (a *Appka) trasyStavu(m *http.ServeMux) {
	m.HandleFunc("GET /stav-mapy.json", func(o http.ResponseWriter, q *http.Request) {
		a.mu.Lock()
		s, stary := a.stav, time.Since(a.stavOd) > time.Hour
		a.mu.Unlock()
		if stary {
			go a.obnovStav()
		}
		if s == nil {
			http.Error(o, "stav mapy se ještě nestáhl", 503)
			return
		}
		a.takyMu.Lock()
		t := klice(a.taky())
		a.takyMu.Unlock()
		hotove, pripravujeme := a.casti()
		posli(o, map[string]any{"stav": json.RawMessage(s.telo), "taky": t, "hotove": hotove, "pripravujeme": pripravujeme})
	})
	m.HandleFunc("POST /taky", func(o http.ResponseWriter, q *http.Request) {
		var z struct{ Id string }
		json.NewDecoder(io.LimitReader(q.Body, 200)).Decode(&z)
		a.mu.Lock()
		s := a.stav
		a.mu.Unlock()
		if s == nil || !reChyba.MatchString(z.Id) || !slices.ContainsFunc(s.Chyby, func(c struct {
			Id   string `json:"id"`
			Stav string `json:"stav"`
		}) bool {
			return c.Id == z.Id && c.Stav != "opraveno"
		}) {
			http.Error(o, "tuto chybu v seznamu nemáme", 404)
			return
		}
		a.takyMu.Lock()
		defer a.takyMu.Unlock()
		t := a.taky()
		if !t[z.Id] {
			zn, err := a.znacka(z.Id)
			if err != nil {
				http.Error(o, "nejde uložit", 500)
				return
			}
			telo := zprava(map[string]any{"id": z.Id, "znacka": zn})
			if _, err := naPrijem("/taky", telo, 15*time.Second); err != nil {
				http.Error(o, err.Error(), 502)
				return
			}
			t[z.Id] = true
			b, _ := json.Marshal(t)
			zapis(filepath.Join(a.slozka, "taky.json"), b)
		}
		o.WriteHeader(204)
	})
}

type odmitnuto struct{ stav int }

func (odmitnuto) Error() string { return "příjem hlášení to nevzal" }

// neznam: příjem tuhle cestu nebo hlášení nezná. Ostatní hlášení kvůli tomu nečekají.
type neznam struct{}

func (neznam) Error() string { return "příjem hlášení to nezná" }

// naPrijem pošle zprávu na náš příjem hlášení. Vrátí číslo hlášení, když ho odpověď má.
func naPrijem(cesta string, telo []byte, nejdele time.Duration) (string, error) {
	v, err := dotazPrijmu(cesta, telo, nejdele)
	return v.Cislo, err
}

// naPrijemNove pošle nové hlášení. Vrátí i to, jestli stejný identifikátor už nemá někdo jiný.
func naPrijemNove(telo []byte) (string, bool, error) {
	v, err := dotazPrijmu("/hlaseni", telo, 25*time.Second)
	return v.Cislo, v.Obsazeno, err
}

type odpovedPrijmu struct {
	Cislo    string
	Obsazeno bool `json:"hlasici_obsazeno"`
}

func dotazPrijmu(cesta string, telo []byte, nejdele time.Duration) (v odpovedPrijmu, err error) {
	k := http.Client{Timeout: nejdele, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, err := http.NewRequest("POST", adresaPrijmu+cesta, bytes.NewReader(telo))
	if err != nil {
		return v, err
	}
	r.Header.Set("Content-Type", "application/octet-stream")
	r.Header.Set("User-Agent", jmenoKlienta)
	p, err := k.Do(r)
	if err != nil {
		return v, errors.New("nejsi připojený, zkus to za chvíli")
	}
	defer p.Body.Close()
	json.NewDecoder(io.LimitReader(p.Body, 2000)).Decode(&v)
	switch {
	case p.StatusCode == 201:
		return v, nil
	case p.StatusCode == 429:
		return v, errors.New("teď je toho moc najednou, zkus to za minutu")
	case p.StatusCode == 503 || p.StatusCode == 403:
		return v, errors.New("příjem hlášení je teď vypnutý, zkus to později")
	case p.StatusCode == 400 || p.StatusCode == 413 || p.StatusCode == 410: // 410 = hlášení už u nás není
		return v, odmitnuto{p.StatusCode}
	case p.StatusCode == 404:
		return v, neznam{}
	}
	return v, errors.New("příjem hlášení teď neodpovídá, zkus to za chvíli")
}
