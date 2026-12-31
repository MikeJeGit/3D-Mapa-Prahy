package main

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

// Hledání adres je náš našeptávač (github.com/MikeJeGit/naseptavac-adres): hledani.py přepsaný do Go nad jeho tabulkami mista a adresy.
// Běží celé v počítači, nic, co kdo hledá, neodchází ven.
// Soubor s adresami je v podepsaném seznamu jako čtverce, takže se obnoví bez nového programu.
const souborAdres = "adresy/praha.gz"

type Dum struct {
	cp, co string
	ev     bool
	x, y   int
}

type Misto struct {
	ulice, cast, obec, mesto, psc string
	nazev, text                   []string // n_nazev a n_text z našeptávače: slova bez diakritiky i s plným zněním zkratek
	domy                          []Dum
}

type Adresar struct {
	stav    string
	vaha    float64 // počet adres v obci, vstupuje do skóre
	mista   []Misto
	slovnik []string       // slova bez číslic podle abecedy
	pocty   map[string]int // v kolika místech slovo je
	zamek   sync.Mutex
	opravy  map[string][]slovo
}

// slovo je jedna podoba hledaného slova a trest za ni.
type slovo struct {
	s     string
	trest float64
}

var (
	zkratky = map[string]string{"nam": "namesti", "tr": "trida", "nabr": "nabrezi", "sidl": "sidliste", "arm": "armady", "gen": "generala", "mjr": "majora", "plk": "plukovnika", "kpt": "kapitana",
		"npor": "nadporucika", "por": "porucika", "dr": "doktora", "prof": "profesora", "ing": "inzenyra", "sv": "svateho"}
	zbytecna = []string{"ulice", "ul", "obec", "mesto", "psc", "okres"}
	reSlova  = regexp.MustCompile(`[a-z0-9]+`)
	// „č. p. 42“, „č. ev. 10“, „č. 5“: číslo za zkratkou je vždy číslo domu, ne třeba Praha 10
	reOznacene = regexp.MustCompile(`\b(?:c\.?\s*(?:(ev)|[po])?|(ev)\.\s*c)\b\.?\s*(\d+)`)
	reSlepene  = regexp.MustCompile(`([a-z]{3})(\d)`) // „Dlouha5“
	rePsc      = regexp.MustCompile(`\b(\d{3}) (\d{2})\b`)
	hacky      = strings.NewReplacer("á", "a", "ä", "a", "č", "c", "ć", "c", "ď", "d", "é", "e", "ě", "e", "ë", "e", "í", "i", "ĺ", "l", "ľ", "l", "ň", "n", "ń", "n", "ó", "o", "ô", "o", "ö", "o", "ő", "o", "ř", "r", "ŕ", "r", "š", "s", "ś", "s", "ť", "t", "ú", "u", "ů", "u", "ü", "u", "ű", "u", "ý", "y", "ž", "z", "ź", "z", "ż", "z",
		"\u0301", "", "\u030c", "", "\u030a", "", "\u0308", "", "\u0302", "") // Mac umí poslat i písmeno a háček zvlášť
)

func bezDiakritiky(s string) string { return hacky.Replace(strings.ToLower(s)) }

func cislice(s string) bool { return s[0] >= '0' && s[0] <= '9' }

// ctiAdresy rozbalí soubor s adresami. Podpis a otisk už jsou ověřené, tady se hlídá jen tvar.
func ctiAdresy(b []byte) (*Adresar, error) {
	r, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	var s struct {
		Druh   string
		Format int
		Meta   struct{ Schema, Stav string }
		Vaha   float64
		X0, Y0 int
		Mista  [][]string
		Adresy [][5]json.RawMessage
	}
	if err := json.NewDecoder(io.LimitReader(r, 64<<20)).Decode(&s); err != nil {
		return nil, err
	}
	if s.Druh != "adresy" || s.Format != 1 || s.Meta.Schema != "2" || s.Vaha < 1 || len(s.Mista) == 0 || len(s.Adresy) != len(s.Mista) {
		return nil, errors.New("neznámý tvar adres")
	}
	a := &Adresar{stav: s.Meta.Stav, vaha: s.Vaha, mista: make([]Misto, 0, len(s.Mista)), pocty: map[string]int{}, opravy: map[string][]slovo{}}
	for i, m := range s.Mista {
		var ev, x, y []int
		var cp, co []string
		for j, kam := range []any{&ev, &cp, &co, &x, &y} {
			if err := json.Unmarshal(s.Adresy[i][j], kam); err != nil {
				return nil, err
			}
		}
		if len(m) != 7 || len(co) != len(cp) || len(x) != len(cp) || len(y) != len(cp) || len(ev) != 0 && len(ev) != len(cp) {
			return nil, fmt.Errorf("vadné místo %d", i)
		}
		q := Misto{ulice: m[0], cast: m[1], obec: m[2], mesto: m[3], psc: m[4], nazev: strings.Fields(m[5]), text: strings.Fields(m[6]), domy: make([]Dum, len(cp))}
		for _, w := range q.text {
			if !strings.ContainsAny(w, "0123456789") {
				a.pocty[w]++
			}
		}
		for k := range cp {
			q.domy[k] = Dum{cp[k], co[k], len(ev) > 0 && ev[k] == 1, x[k] + s.X0, y[k] + s.Y0}
		}
		a.mista = append(a.mista, q)
	}
	a.slovnik = klice(a.pocty)
	return a, nil
}

// vzdalenost spočítá počet překlepů (i prohozená písmena) celého slova a jeho nejbližšího začátku.
func vzdalenost(hledane, s string) (cele, zacatek int) {
	n := len(hledane)
	var t [3][]int
	for i := range t {
		t[i] = make([]int, n+1)
	}
	for j := range t[0] {
		t[0][j] = j
	}
	zacatek = n
	for d := 1; d <= len(s); d++ {
		ted, nad, nadnad := t[d%3], t[(d+2)%3], t[(d+1)%3]
		ted[0] = d
		for j := 1; j <= n; j++ {
			jine := 1
			if s[d-1] == hledane[j-1] {
				jine = 0
			}
			v := min(nad[j]+1, ted[j-1]+1, nad[j-1]+jine)
			if d > 1 && j > 1 && s[d-1] == hledane[j-2] && s[d-2] == hledane[j-1] {
				v = min(v, nadnad[j-2]+1)
			}
			ted[j] = v
		}
		zacatek = min(zacatek, ted[n])
	}
	return t[len(s)%3][n], zacatek
}

func (a *Adresar) oprav(s string) []slovo {
	a.zamek.Lock()
	defer a.zamek.Unlock()
	if v, je := a.opravy[s]; je {
		return v
	}
	nejvic := 2
	if len(s) < 8 {
		nejvic = 1
	}
	if len(s) < 4 {
		nejvic = 0
	}
	type nalez struct {
		s       string
		chyb    int
		zacatek int // 1, když sedí jen začátek slova
	}
	var v []slovo
	for chyb := 1; chyb <= nejvic && v == nil; chyb++ { // dvě chyby až když jedna nestačí
		var n []nalez
		for _, w := range a.slovnik {
			if len(w) < len(s)-chyb {
				continue
			}
			cele, zac := vzdalenost(s, w)
			if cele <= chyb && cele > 0 {
				n = append(n, nalez{w, cele, 0})
			} else if cele > chyb && zac <= chyb && zac > 0 {
				n = append(n, nalez{w, zac, 1})
			}
		}
		slices.SortStableFunc(n, func(x, y nalez) int {
			return cmp.Or(x.chyb-y.chyb, x.zacatek-y.zacatek, a.pocty[y.s]-a.pocty[x.s])
		})
		for _, x := range n[:min(8, len(n))] {
			v = append(v, slovo{x.s, 3 * float64(x.chyb)})
		}
	}
	if len(a.opravy) > 2000 {
		clear(a.opravy)
	}
	a.opravy[s] = v
	return v
}

func (a *Adresar) zname(s string) bool {
	i, _ := slices.BinarySearch(a.slovnik, s)
	return i < len(a.slovnik) && strings.HasPrefix(a.slovnik[i], s)
}

// moznosti vrátí podoby slova, které se smí najít.
func (a *Adresar) moznosti(s string, opravovat bool) []slovo {
	m := []slovo{{s, 0}}
	if plne, je := zkratky[s]; je {
		m = append(m, slovo{plne, 0})
	}
	if opravovat || !slices.ContainsFunc(m, func(x slovo) bool { return a.zname(x.s) }) {
		m = append(m, a.oprav(s)...)
	}
	return m
}

type kandidat struct {
	body  float64
	misto int
	dum   int
	cislo bool // v dotazu je číslo domu
}

func zacina(text []string, s string) bool {
	return slices.ContainsFunc(text, func(t string) bool { return strings.HasPrefix(t, s) })
}

// najdiMista najde ulice a části, kde je každé slovo i každé číslo z cisla (Praha 5, 28. října, PSČ).
func (a *Adresar) najdiMista(slova [][]slovo, cisla []string) []kandidat {
	var v []kandidat
	presnych, volnych := 0, 0
	for i := range a.mista {
		m := &a.mista[i]
		presne, volne := true, true
		for _, c := range cisla {
			if !slices.Contains(m.text, c) && (len(c) < 3 || !zacina(m.text, c)) {
				volne = false
				break
			}
		}
		for _, w := range slova {
			if !volne {
				break
			}
			if slices.ContainsFunc(w, func(x slovo) bool { return slices.Contains(m.text, x.s) }) {
				continue
			}
			presne = false
			volne = slices.ContainsFunc(w, func(x slovo) bool { return zacina(m.text, x.s) })
		}
		if !volne {
			continue
		}
		// přesná slova mají vlastní příděl, ať je nevytlačí začátky slov
		volnych++
		if presne {
			presnych++
		}
		if volnych <= 2000 || presne && presnych <= 2000 {
			v = append(v, kandidat{body: a.skore(m, slova, cisla), misto: i})
		}
	}
	slices.SortStableFunc(v, func(x, y kandidat) int { return cmp.Compare(y.body, x.body) })
	return v
}

func (a *Adresar) skore(m *Misto, slova [][]slovo, cisla []string) float64 {
	body, vNazvu := 2*math.Log10(a.vaha), 0
	for _, w := range slova {
		nej, je := -99.0, 0
		for _, x := range w {
			if slices.Contains(m.text, x.s) {
				nej = max(nej, 5/float64(len(slova))-x.trest)
			} else if zacina(m.text, x.s) {
				nej = max(nej, -x.trest)
			}
			if slices.Contains(m.nazev, x.s) {
				je = 1
			}
		}
		body += nej
		vNazvu += je
	}
	for _, c := range cisla {
		if slices.Contains(m.nazev, c) {
			vNazvu++
		}
	}
	if len(m.nazev) > 0 {
		body += 1.5 * min(1, float64(vNazvu)/float64(len(m.nazev)))
	}
	return body + 5*float64(len(cisla)) // číslo v názvu (Praha 5, 28. října) má přednost před číslem domu
}

// domyMista vybere domy podle čísla popisného, orientačního nebo obou (705/16 i 16/705).
func (a *Adresar) domyMista(misto int, cisla []string, limit int, jenEv bool) []kandidat {
	var v []kandidat
	for i, d := range a.mista[misto].domy {
		if jenEv && !d.ev {
			continue
		}
		cp, co := d.cp, strings.ToLower(d.co)
		sedi := func(p, o string) bool { return strings.HasPrefix(cp, p) && strings.HasPrefix(co, o) }
		body := 0.0
		switch len(cisla) {
		case 1:
			if !strings.HasPrefix(cp, cisla[0]) && !strings.HasPrefix(co, cisla[0]) {
				continue
			}
		case 2:
			if !sedi(cisla[0], cisla[1]) && !sedi(cisla[1], cisla[0]) {
				continue
			}
			if cisla[0] == cp && cisla[1] == co {
				body = 1
			}
		}
		for _, c := range cisla {
			if c == cp || c == co {
				body += 4
			}
		}
		if d.ev {
			body -= .5
		}
		v = append(v, kandidat{body: body, misto: misto, dum: i, cislo: len(cisla) > 0})
		if len(cisla) == 0 && len(v) == limit || len(v) == 1000 {
			break
		}
	}
	slices.SortStableFunc(v, func(x, y kandidat) int { return cmp.Compare(y.body, x.body) })
	return v[:min(limit, len(v))]
}

func (a *Adresar) hledej(dotaz string, limit int) []kandidat {
	for _, opravovat := range []bool{false, true} {
		if v := a.projdi(dotaz, limit, opravovat); len(v) > 0 {
			return a.vyber(v, limit)
		}
	}
	return nil
}

func (a *Adresar) projdi(dotaz string, limit int, opravovat bool) (v []kandidat) {
	text := bezDiakritiky(dotaz)
	var domu []string // čísla, která jsou určitě domovní
	jenEv := false
	for _, z := range reOznacene.FindAllStringSubmatch(text, -1) {
		domu = append(domu, z[3])
		jenEv = jenEv || z[1] != "" || z[2] != ""
	}
	text = reSlepene.ReplaceAllString(reOznacene.ReplaceAllString(text, " $3"), "$1 $2")
	tokeny := reSlova.FindAllString(text, 8)
	if len(strings.Join(tokeny, "")) < 3 {
		return nil
	}
	uziti := slices.DeleteFunc(slices.Clone(tokeny), func(t string) bool { return slices.Contains(zbytecna, t) })
	if len(uziti) == 0 {
		uziti = tokeny
	}
	var slova [][]slovo
	var cisla []string
	for _, t := range uziti {
		if !cislice(t) {
			slova = append(slova, a.moznosti(t, opravovat))
		} else if len(cisla) < 4 {
			cisla = append(cisla, t)
		}
	}
	sady := [][]string{cisla}
	if p := rePsc.FindStringSubmatch(text); p != nil && slices.Contains(cisla, p[1]) && slices.Contains(cisla, p[2]) {
		zbytek := slices.Clone(cisla)
		for _, c := range p[1:] {
			i := slices.Index(zbytek, c)
			if i < 0 {
				break
			}
			zbytek = slices.Delete(zbytek, i, i+1)
		}
		sady = append(sady, append(zbytek, p[1]+p[2]))
	}
	for _, s := range sady {
		// Zkusí každé rozdělení čísel mezi název místa (Praha 5) a číslo domu.
		for vyber := range 1 << len(s) {
			var kMistu, kDomu []string
			spatne := false
			for i, c := range s {
				if vyber>>i&1 == 1 {
					kMistu = append(kMistu, c)
					spatne = spatne || slices.Contains(domu, c)
				} else {
					kDomu = append(kDomu, c)
					spatne = spatne || len(c) > 4
				}
			}
			if spatne || len(kDomu) > 2 || len(slova) == 0 && len(kMistu) == 0 {
				continue
			}
			mista := a.najdiMista(slova, kMistu)
			if !jenEv { // čísla evidenční jsou vzácná, tam se projde celá Praha
				mista = mista[:min(len(mista), map[bool]int{false: 60, true: 600}[len(kDomu) > 0])]
			}
			presnych := 0
			for _, m := range mista {
				for _, d := range a.domyMista(m.misto, kDomu, limit, jenEv) {
					if d.body >= 4*float64(len(kDomu))-.5 {
						presnych++
					}
					d.body += m.body
					v = append(v, d)
				}
				if presnych >= 8*limit {
					break
				}
			}
		}
	}
	return v
}

// vyber seřadí nálezy. Další domy nalezené bez čísla domu jdou až za ty, u kterých číslo sedí; našeptávač tak střídá obce, tady je jen jedna.
func (a *Adresar) vyber(v []kandidat, limit int) []kandidat {
	slices.SortStableFunc(v, func(x, y kandidat) int {
		return cmp.Or(cmp.Compare(y.body, x.body), x.misto-y.misto, x.dum-y.dum)
	})
	var poradi, odlozene []kandidat
	videno := map[[2]int]bool{}
	for _, k := range v {
		if j := [2]int{k.misto, k.dum}; videno[j] {
			continue
		} else {
			videno[j] = true
		}
		if !k.cislo && len(poradi) > 0 {
			odlozene = append(odlozene, k)
		} else {
			poradi = append(poradi, k)
		}
	}
	poradi = append(poradi, odlozene...)
	return poradi[:min(limit, len(poradi))]
}

type Adresa struct {
	Radek   string `json:"radek"`
	Kde     string `json:"kde"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	Ctverec string `json:"ctverec"`
	Stav    string `json:"stav"` // mam, stahnout, pripravuje, neni
}

func ctverecNa(x, y int) string {
	d := func(v int) int { return int(math.Floor(float64(v) / 1000)) }
	return fmt.Sprintf("e%d_n%d", d(x), d(y))
}

func (a *Adresar) adresa(k kandidat) Adresa {
	m, d := &a.mista[k.misto], a.mista[k.misto].domy[k.dum]
	ev, co := "", ""
	if d.ev {
		ev = "č. ev. "
	}
	if d.co != "" {
		co = "/" + d.co
	}
	kde := m.psc + " " + m.mesto
	if len(m.psc) == 5 {
		kde = m.psc[:3] + " " + m.psc[3:] + " " + m.mesto
	}
	if m.ulice != "" && m.cast != m.obec {
		kde = m.cast + ", " + kde
	}
	return Adresa{Radek: cmp.Or(m.ulice, m.cast) + " " + ev + d.cp + co, Kde: kde, X: d.x, Y: d.y, Ctverec: ctverecNa(d.x, d.y)}
}

// obnovAdresy vezme adresy z podepsaného seznamu. Dokud nové nejsou celé a čitelné, hledá se ve starých.
func (a *Appka) obnovAdresy() {
	if !a.adrPrace.TryLock() {
		return
	}
	defer a.adrPrace.Unlock()
	zaznam := filepath.Join(a.slozka, "adresy.json")
	a.mu.Lock()
	mam, stary := a.adresy, a.adrSoubor
	a.adrOd = time.Now()
	a.mu.Unlock()
	vezmi := func(f Soubor) bool {
		b, err := os.ReadFile(a.cesta(f))
		if err != nil || otisk(b) != f.Sha256 {
			os.Remove(a.cesta(f)) // poškozený soubor se stáhne znovu
			return false
		}
		n, err := ctiAdresy(b)
		if err != nil {
			return false
		}
		a.mu.Lock()
		a.adresy, a.adrSoubor = n, f
		a.mu.Unlock()
		return true
	}
	if b, err := os.ReadFile(zaznam); mam == nil && err == nil {
		var f Soubor
		if json.Unmarshal(b, &f) == nil && reOtisk.MatchString(f.Sha256) && vezmi(f) {
			stary = f
		}
	}
	f, je := a.seznam().Drobne[souborAdres]
	if !je || f.Sha256 == stary.Sha256 {
		return
	}
	if !a.mam(f) && a.stahni(context.Background(), f, func(int64) {}) != nil {
		return
	}
	if vezmi(f) {
		b, _ := json.Marshal(f)
		zapis(zaznam, b)
	}
}

func (a *Appka) stavCtverce(j string) string {
	if _, je := a.stazeno()[j]; je {
		return "mam"
	}
	if _, je := a.seznam().Ctverce[j]; je {
		return "stahnout"
	}
	if a.pripravuje(j) {
		return "pripravuje"
	}
	return "neni"
}

func (a *Appka) trasyAdres(m *http.ServeMux) {
	m.HandleFunc("GET /adresy", func(o http.ResponseWriter, q *http.Request) {
		a.mu.Lock()
		adr, znovu := a.adresy, a.adresy == nil && time.Since(a.adrOd) > 30*krok
		a.mu.Unlock()
		if znovu {
			go a.obnovAdresy()
		}
		v := []Adresa{}
		if adr == nil {
			posli(o, map[string]any{"mam": false, "adresy": v})
			return
		}
		d := []rune(q.URL.Query().Get("q"))
		for _, k := range adr.hledej(string(d[:min(len(d), 120)]), 7) {
			x := adr.adresa(k)
			x.Stav = a.stavCtverce(x.Ctverec)
			v = append(v, x)
		}
		posli(o, map[string]any{"mam": true, "stav": adr.stav, "adresy": v})
	})
}
