package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Kreslení se ukládá průběžně: každý tah a každé písmeno jde hned na disk a pár vteřin po posledním se to samo pošle.
// Vedle hlaseni/<id>.json leží, co se s hlášením stalo:
//
//	.verze           kolikátá podoba je na disku (jen u hlášení nakreslených ve verzi 0.2 a novější)
//	.zkuseno         aspoň jednou se posílalo, u nás už tedy může být
//	.odeslano        číslo hlášení
//	.odeslana-verze  která podoba u nás leží
//	.fotka-ceka      fotka k odeslání, .fotka = odeslaná
//	.zpet            člověk ho vzal zpět, smazat i u nás
//	.odmitnuto       příjem ho nevzal
var pripony = []string{"", ".verze", ".zkuseno", ".odeslano", ".odeslana-verze", ".fotka-ceka", ".fotka", ".zpet", ".odmitnuto"}

const poTahu, mezera = 4, 12 // vteřin po poslední změně; nejkratší rozestup dvou oprav téhož hlášení
const meziNovymi = 5         // vteřin mezi dvěma novými hlášeními; další počká ve frontě a odejde samo

// brzy = nové hlášení ještě nesmí ven, od posledního neuběhlo dost času.
type brzy struct{}

func (brzy) Error() string { return "další hlášení odejde za chvilku samo" }

// posledniNove najde, kdy odešlo poslední nové hlášení, ať rozestup platí i po novém spuštění.
func (a *Appka) posledniNove() (t time.Time) {
	m, _ := filepath.Glob(filepath.Join(a.slozka, "hlaseni", "*.odeslano"))
	for _, f := range m {
		if i, err := os.Stat(f); err == nil && i.ModTime().After(t) && !i.ModTime().After(time.Now()) {
			t = i.ModTime()
		}
	}
	return
}

// doNoveho řekne, za jak dlouho smí odejít další nové hlášení.
func (a *Appka) doNoveho() time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	return time.Until(a.noveOd.Add(meziNovymi * krok))
}

func (a *Appka) odeslaNove() { a.mu.Lock(); a.noveOd = time.Now(); a.mu.Unlock() }

// jeNove: u nás ještě není a člověk ho nevzal zpět, platí pro něj rozestup.
func jeNove(f string) bool { return !jeSoubor(f+".odeslano") && !jeSoubor(f+".zpet") }

// odpocet řekne, za kolik vteřin hlášení odejde, když ho drží rozestup; jinak nula. Počítá i ta, která jsou ve frontě před ním.
func (a *Appka) odpocet(f string) int {
	if !jeSoubor(f) || !jeNove(f) || jeSoubor(f+".odmitnuto") || a.potize.Load() {
		return 0
	}
	pred := time.Duration(0)
	for _, x := range a.fronta() {
		if x == f {
			break
		}
		if jeNove(x) {
			pred++
		}
	}
	d := max(a.doNoveho(), 0) + pred*meziNovymi*krok
	a.mu.Lock()
	sam := time.Until(a.naCase[f])
	a.mu.Unlock()
	if d <= max(sam, 0) {
		return 0
	}
	return int((d + krok - 1) / krok)
}

func smazHlaseni(f string) {
	for _, p := range pripony[1:] {
		if p != ".zpet" {
			os.Remove(f + p)
		}
	}
	os.Remove(f)
	os.Remove(f + ".zpet") // jako poslední: při pádu uprostřed se mazání dokončí příště
}

func cislo(f string) int { b, _ := os.ReadFile(f); n, _ := strconv.Atoi(string(b)); return n }

func (a *Appka) cestaKresby(id string) string { return filepath.Join(a.slozka, "kresby", id+".json") }
func (a *Appka) cestaHlaseni(id string) string {
	return filepath.Join(a.slozka, "hlaseni", id+".json")
}

// zbyva řekne, jestli je u hlášení ještě co posílat.
func zbyva(f string) bool {
	switch {
	case jeSoubor(f + ".zpet"):
		return true
	case jeSoubor(f + ".odmitnuto"):
		return false
	case !jeSoubor(f + ".odeslano"):
		return true
	}
	return cislo(f+".verze") > cislo(f+".odeslana-verze") || jeSoubor(f+".fotka-ceka")
}

// fronta vrátí všechno, co má odejít, od nejstaršího. Patří tam i to, co má u nás zmizet.
func (a *Appka) fronta() (v []string) {
	m, _ := filepath.Glob(filepath.Join(a.slozka, "hlaseni", "*.json*"))
	bylo := map[string]bool{}
	for _, x := range m {
		f := x[:strings.LastIndex(x, ".json")+5]
		if !bylo[f] && (x == f || strings.HasSuffix(x, ".zpet")) && zbyva(f) {
			bylo[f] = true
			v = append(v, f)
		}
	}
	return
}

func (a *Appka) popozen() {
	select {
	case a.budik <- struct{}{}:
	default:
	}
}

// kdy se má hlášení poslat; nulový čas = hned
func (a *Appka) odloz(f string, hned bool) {
	a.mu.Lock()
	t := time.Now()
	if !hned {
		t = t.Add(poTahu * krok)
		if d := a.poslano[f].Add(mezera * krok); d.After(t) {
			t = d
		}
	}
	a.naCase[f] = t
	a.mu.Unlock()
	a.popozen()
}

// dorovnej pošle, co u nás k hlášení chybí: samotné hlášení, opravu, fotku, nebo pokyn ke smazání. Vrátí číslo hlášení.
func (a *Appka) dorovnej(f string) (string, error) {
	a.posta.Lock()
	defer a.posta.Unlock()
	return a.dorovnejPodZamkem(f)
}

func (a *Appka) dorovnejPodZamkem(f string) (string, error) {
	id := strings.TrimSuffix(filepath.Base(f), ".json")
	a.kresby.Lock()
	b, err := os.ReadFile(f)
	verze, zpet := cislo(f+".verze"), jeSoubor(f+".zpet")
	a.kresby.Unlock()
	c, _ := os.ReadFile(f + ".odeslano")
	if zpet && (err != nil || jeSoubor(f+".odmitnuto") || len(c) == 0 && verze > 0 && !jeSoubor(f+".zkuseno")) { // u nás nikdy nebylo
		smazHlaseni(f)
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if len(c) == 0 {
		if a.doNoveho() > 0 {
			return "", brzy{}
		}
		if err := zapis(f+".zkuseno", nil); err != nil {
			return "", err
		}
		kdo := a.hlasici()
		telo, err := zabal(b, jeSoubor(f+".fotka-ceka"), kdo)
		var n string
		if err == nil {
			var obsazeno bool
			a.odeslaNove()
			n, obsazeno, err = naPrijemNove(telo)
			if o := (odmitnuto{}); kdo != nil && errors.As(err, &o) && o.stav == 400 { // starší příjem identifikátor nezná a odmítl by kvůli němu celé hlášení
				if telo, err = zabal(b, jeSoubor(f+".fotka-ceka"), nil); err == nil {
					n, _, err = naPrijemNove(telo)
				}
			}
			a.odeslaNove() // u pomalého připojení se počítá od konce, ať k nám nedorazí dvě hned po sobě
			if obsazeno && kdo != nil {
				a.kodObsazen(kdo["kod"])
			}
		}
		if err == nil && n == "" {
			err = errors.New("příjem hlášení neposlal číslo")
		}
		if errors.As(err, &odmitnuto{}) {
			zapis(f+".odmitnuto", nil)
		}
		if err != nil {
			return "", err
		}
		c = []byte(n)
		if verze > 0 {
			zapis(f+".odeslana-verze", []byte(strconv.Itoa(verze)))
		}
		if err := zapis(f+".odeslano", c); err != nil {
			return "", err
		}
		a.mu.Lock()
		a.posledni = n
		a.poslano[f] = time.Now()
		a.mu.Unlock()
		zpet = jeSoubor(f + ".zpet") // mohl si to rozmyslet, zatímco se posílalo
	}
	u := map[string]any{"id": id, "cislo": string(c)}
	if zpet {
		if _, err := naPrijem("/zpet", zprava(u), 25*time.Second); err != nil && !errors.As(err, &odmitnuto{}) {
			return string(c), err
		}
		smazHlaseni(f)
		return "", nil
	}
	if verze > cislo(f+".odeslana-verze") {
		telo, err := zabalOpravu(b, string(c), verze, jeSoubor(f+".fotka-ceka") || jeSoubor(f+".fotka"))
		if err == nil {
			_, err = naPrijem("/oprava", telo, 25*time.Second)
		}
		if err != nil && !errors.As(err, &odmitnuto{}) {
			return string(c), err
		}
		zapis(f+".odeslana-verze", []byte(strconv.Itoa(verze)))
		a.mu.Lock()
		a.poslano[f] = time.Now()
		a.mu.Unlock()
	}
	if o, err := os.ReadFile(f + ".fotka-ceka"); err == nil {
		_, err := naPrijem("/fotka", zprava(u, o), 60*time.Second)
		var n neznam
		if err != nil && !errors.As(err, &odmitnuto{}) && !errors.As(err, &n) {
			return string(c), err
		}
		if err == nil {
			zapis(f+".fotka", nil)
		}
		os.Remove(f + ".fotka-ceka")
	}
	return string(c), nil
}

// doruc projde frontu. Se vsechno nečeká na nic, to je při startu a při zavírání programu. Vrátí, za jak dlouho to zkusit znovu.
func (a *Appka) doruc(vsechno bool) time.Duration {
	za := 60 * krok
	for _, f := range a.fronta() {
		a.mu.Lock()
		d := time.Until(a.naCase[f])
		a.mu.Unlock()
		if d > 0 && !vsechno {
			za = min(za, d)
			continue
		}
		if d := a.doNoveho(); d > 0 && jeNove(f) {
			za = min(za, d)
			continue
		}
		_, err := a.dorovnej(f)
		if errors.As(err, &brzy{}) { // mezitím odešlo jiné
			za = min(za, meziNovymi*krok)
			continue
		}
		var n neznam
		if err != nil && !errors.As(err, &odmitnuto{}) && !errors.As(err, &n) { // nejsme připojení nebo je limit, zkusíme to za minutu
			a.potize.Store(true)
			return 60 * krok
		}
		a.potize.Store(false)
		if err == nil && zbyva(f) { // mezitím přibyl tah
			za = min(za, krok)
		}
	}
	return za
}

// rozluc pošle při zavírání, co ještě čeká. Déle než deset vteřin nezdržuje, zbytek odejde příště.
func (a *Appka) rozluc() {
	if len(a.fronta()) == 0 {
		return
	}
	h := make(chan struct{})
	go func() {
		defer close(h)
		for len(a.fronta()) > 0 {
			za := a.doruc(true)
			if za >= 60*krok { // nejsme připojení, příště
				return
			}
			time.Sleep(max(za, 10*time.Millisecond))
		}
	}()
	select {
	case <-h:
	case <-time.After(10 * time.Second):
	}
}

func prazdna(h map[string]json.RawMessage) bool {
	var t string
	var z []json.RawMessage
	json.Unmarshal(h["text"], &t)
	json.Unmarshal(h["znacky"], &z)
	return strings.TrimSpace(t) == "" && len(z) == 0
}

func cti(h map[string]json.RawMessage, k string) (n int) { json.Unmarshal(h[k], &n); return }

// upravKresbu změní rozkreslené hlášení na disku. Dokud v něm nic není, leží stranou v kresby/ a nikdy neodejde.
func (a *Appka) upravKresbu(id string, uprav func(h map[string]json.RawMessage) (zmena, plna bool)) (string, int) {
	a.kresby.Lock()
	defer a.kresby.Unlock()
	f, k := a.cestaHlaseni(id), a.cestaKresby(id)
	b, err := os.ReadFile(f)
	venku := err == nil
	if !venku {
		if b, err = os.ReadFile(k); err != nil {
			return f, 404
		}
	}
	var h map[string]json.RawMessage
	if json.Unmarshal(b, &h) != nil || venku && (jeSoubor(f+".zpet") || jeSoubor(f+".odmitnuto") || !jeSoubor(f+".verze")) {
		return f, 409
	}
	zmena, plna := uprav(h)
	if !zmena {
		return f, 204
	}
	if b, err = json.Marshal(h); err != nil {
		return f, 400
	}
	if !plna && !jeSoubor(f+".fotka-ceka") && !jeSoubor(f+".fotka") {
		if venku && jeSoubor(f+".zkuseno") { // u nás už je, prázdné ho nahradit nemůže; okno při zavření řekne, že ho bere zpět
			if zapis(f, b) != nil {
				return f, 500
			}
			return f, 204
		}
		if zapis(k, b) != nil {
			return f, 500
		}
		if venku {
			smazHlaseni(f)
		}
		return f, 204
	}
	if !venku && zapis(f+".verze", []byte("1")) != nil || zapis(f, b) != nil { // u nového napřed verze, podle ní se pozná, že jde ještě vzít zpět bez stopy
		return f, 500
	}
	if venku && zapis(f+".verze", []byte(strconv.Itoa(cislo(f+".verze")+1))) != nil {
		return f, 500
	}
	os.Remove(k)
	return f, 200
}

func (a *Appka) trasyKresby(m *http.ServeMux) {
	// Otevřené kreslení: čistý obrázek a místo. Samo o sobě to ještě není hlášení.
	m.HandleFunc("POST /kresba", func(o http.ResponseWriter, q *http.Request) {
		b, err := io.ReadAll(http.MaxBytesReader(o, q.Body, nejvetsiHlaseni))
		var h struct{ Id string }
		if err != nil || json.Unmarshal(b, &h) != nil || !reId.MatchString(h.Id) {
			http.Error(o, "kresba nejde přečíst", 400)
			return
		}
		if jeSoubor(a.cestaHlaseni(h.Id)) {
			http.Error(o, "toto hlášení už tu je", 409)
			return
		}
		if zapis(a.cestaKresby(h.Id), b) != nil {
			http.Error(o, "nejde uložit", 500)
			return
		}
		o.WriteHeader(204)
	})
	id := func(o http.ResponseWriter, q *http.Request) string {
		if i := q.PathValue("id"); reId.MatchString(i) {
			return i
		}
		http.NotFound(o, q)
		return ""
	}
	// Změna: značky a text přijdou hned, obrázek se značkami chvilku po nich. n je pořadí změny v okně.
	m.HandleFunc("POST /kresba/{id}", func(o http.ResponseWriter, q *http.Request) {
		i := id(o, q)
		if i == "" {
			return
		}
		var z struct {
			N                     int
			Text, Znacky, Obrazek json.RawMessage
			Hned                  bool
		}
		if json.NewDecoder(http.MaxBytesReader(o, q.Body, nejvetsiHlaseni)).Decode(&z) != nil || z.N < 1 {
			http.Error(o, "kresba nejde přečíst", 400)
			return
		}
		f, stav := a.upravKresbu(i, func(h map[string]json.RawMessage) (bool, bool) {
			zmena, n := false, []byte(strconv.Itoa(z.N))
			if z.Text != nil && z.Znacky != nil && z.N > cti(h, "n") {
				h["text"], h["znacky"], h["n"], zmena = z.Text, z.Znacky, n, true
			}
			if z.Obrazek != nil && z.N >= cti(h, "n") && z.N > cti(h, "n_obrazku") {
				h["obrazek"], h["n_obrazku"], zmena = z.Obrazek, n, true
			}
			return zmena, !prazdna(h)
		})
		if stav >= 400 {
			http.Error(o, "kresba tu není", stav)
			return
		}
		if stav == 200 || z.Hned && jeSoubor(f) {
			a.odloz(f, z.Hned)
		}
		o.WriteHeader(204)
	})
	m.HandleFunc("GET /kresba/{id}", func(o http.ResponseWriter, q *http.Request) {
		i := id(o, q)
		if i == "" {
			return
		}
		f := a.cestaHlaseni(i)
		c, _ := os.ReadFile(f + ".odeslano")
		posli(o, map[string]any{"ulozeno": jeSoubor(f), "cislo": string(c), "ceka": jeSoubor(f) && zbyva(f), "za": a.odpocet(f), "potize": a.potize.Load(), "odmitnuto": jeSoubor(f + ".odmitnuto"), "fotka": jeSoubor(f + ".fotka"), "fotkaCeka": jeSoubor(f + ".fotka-ceka")})
	})
	m.HandleFunc("POST /kresba/{id}/zpet", func(o http.ResponseWriter, q *http.Request) {
		i := id(o, q)
		if i == "" {
			return
		}
		a.kresby.Lock()
		f := a.cestaHlaseni(i)
		os.Remove(a.cestaKresby(i))
		if jeSoubor(f) {
			if err := zapis(f+".zpet", nil); err != nil {
				a.kresby.Unlock()
				http.Error(o, "nejde uložit", 500)
				return
			}
		}
		a.kresby.Unlock()
		a.odloz(f, true)
		o.WriteHeader(204)
	})
}
