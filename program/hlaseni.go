package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image/jpeg"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

const nejvetsiHlaseni = 8 << 20

var reFotka = regexp.MustCompile(`^data:image/jpeg;base64,/9j/[A-Za-z0-9+/]+=*$`)

func (a *Appka) hlaseni() []string {
	m, _ := filepath.Glob(filepath.Join(a.slozka, "hlaseni", "*.json"))
	m = slices.DeleteFunc(m, func(f string) bool { return jeSoubor(f + ".zpet") })
	slices.SortFunc(m, func(x, y string) int { return strings.Compare(y, x) })
	return m
}

func jeSoubor(f string) bool { _, err := os.Stat(f); return err == nil }

// cekajici vrátí hlášení, která ještě celá neodešla, od nejstaršího. Odmítnutá se znovu neposílají.
func (a *Appka) cekajici() (v []string) {
	for _, f := range a.hlaseni() {
		if zbyva(f) {
			v = append(v, f)
		}
	}
	slices.Reverse(v)
	return
}

// Tohle odchází, u nového hlášení ještě identifikátor (identifikator.go). Nic jiného. Prohlížeč, jméno počítače ani složky v hlášení nejsou.
var smiVen = []string{"id", "text", "pohled", "krizek", "znacky", "vrstvy", "verze_mapy", "okno", "obrazek", "cisty"}

func keDeslani(b []byte) (map[string]json.RawMessage, error) {
	var h map[string]json.RawMessage
	if err := json.Unmarshal(b, &h); err != nil {
		return nil, err
	}
	v := map[string]json.RawMessage{}
	for _, k := range smiVen {
		if x, je := h[k]; je {
			v[k] = x
		}
	}
	return v, nil
}

// obrazek rozbalí JPEG z data URL a uloží ho znovu úsporněji, bez čehokoli navíc.
func obrazek(t string) ([]byte, error) {
	if !reFotka.MatchString(t) {
		return nil, odmitnuto{400}
	}
	b, err := base64.StdEncoding.DecodeString(t[len("data:image/jpeg;base64,"):])
	if err != nil {
		return nil, odmitnuto{400}
	}
	c, err := jpeg.DecodeConfig(bytes.NewReader(b))
	if err != nil || c.Width*c.Height > 40e6 {
		return nil, odmitnuto{400}
	}
	o, err := jpeg.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, odmitnuto{400}
	}
	var v bytes.Buffer
	err = jpeg.Encode(&v, o, &jpeg.Options{Quality: 72})
	return v.Bytes(), err
}

// zprava je jeden řádek JSON s délkami obrázků a za ním obrázky. Příjem je tak nemusí překládat z textu.
func zprava(udaje map[string]any, obrazky ...[]byte) []byte {
	d := []int{}
	for _, o := range obrazky {
		d = append(d, len(o))
	}
	udaje["delky"] = d
	b, _ := json.Marshal(udaje)
	return append(append(b, '\n'), bytes.Join(obrazky, nil)...)
}

func rozeber(b []byte, fotka bool, jen ...string) (map[string]any, map[string][]byte, error) {
	d, err := keDeslani(b)
	if err != nil {
		return nil, nil, odmitnuto{400}
	}
	if d["obrazek"] == nil { // okno se zavřelo dřív, než se obrázek se značkami stihl uložit; značky jsou i v údajích
		d["obrazek"] = d["cisty"]
	}
	if fotka && prazdna(d) {
		d["text"] = json.RawMessage(`"(jen fotka)"`)
	}
	u, obr := map[string]any{}, map[string][]byte{}
	for k, v := range d {
		if k != "obrazek" && k != "cisty" {
			u[k] = v
		} else if slices.Contains(jen, k) {
			var t string
			json.Unmarshal(v, &t)
			if obr[k], err = obrazek(t); err != nil {
				return nil, nil, err
			}
		}
	}
	return u, obr, nil
}

func zabal(b []byte, fotka bool, hlasici map[string]string) ([]byte, error) {
	u, obr, err := rozeber(b, fotka, "obrazek", "cisty")
	if err != nil {
		return nil, err
	}
	if hlasici != nil {
		u["hlasici"] = hlasici
	}
	return zprava(u, obr["obrazek"], obr["cisty"]), nil
}

// zabalOpravu: nová podoba hlášení, které u nás už je. Čistý obrázek se nemění, znovu se neposílá.
func zabalOpravu(b []byte, cislo string, verze int, fotka bool) ([]byte, error) {
	u, obr, err := rozeber(b, fotka, "obrazek")
	if err != nil {
		return nil, err
	}
	u["cislo"], u["verze"] = cislo, verze
	return zprava(u, obr["obrazek"]), nil
}

// dorucuj posílá, co čeká: hned po startu, pak v čase, který si řeklo hlášení, a jinak každou minutu.
func (a *Appka) dorucuj() {
	za := a.doruc(true)
	for {
		select {
		case <-a.konec:
			return
		case <-a.budik:
		case <-time.After(max(za, 10*time.Millisecond)):
		}
		za = a.doruc(false)
	}
}

func (a *Appka) trasyHlaseni(m *http.ServeMux) {
	// Mapa si pohled ukládá sama do adresy, kód pohledu ze serveru tady nepotřebuje.
	m.HandleFunc("POST /stav", func(o http.ResponseWriter, q *http.Request) {
		posli(o, map[string]string{"kod": "", "adresa": ""})
	})
	m.HandleFunc("GET /hlaseni-stav", func(o http.ResponseWriter, q *http.Request) {
		a.mu.Lock()
		c := a.posledni
		a.mu.Unlock()
		posli(o, map[string]any{"ceka": len(a.cekajici()), "posledni": c})
	})
	m.HandleFunc("POST /hlaseni", func(o http.ResponseWriter, q *http.Request) {
		b, err := io.ReadAll(http.MaxBytesReader(o, q.Body, nejvetsiHlaseni))
		var h struct{ Id string }
		if err != nil || json.Unmarshal(b, &h) != nil || !reId.MatchString(h.Id) {
			http.Error(o, "hlášení nejde přečíst", 400)
			return
		}
		f := filepath.Join(a.slozka, "hlaseni", h.Id+".json")
		if stare, err := os.ReadFile(f); err == nil && !bytes.Equal(stare, b) { // jiné hlášení pod stejným číslem by se tvářilo jako odeslané
			http.Error(o, "toto hlášení už tu je", 409)
			return
		}
		if err := zapis(f, b); err != nil { // nejdřív na disk, ať se kresba neztratí
			http.Error(o, "nejde uložit", 500)
			return
		}
		c, err := a.dorovnej(f)
		for i := 0; i < 2 && errors.As(err, &brzy{}); i++ { // počká, až na něj přijde řada; při delší frontě odejde samo později
			time.Sleep(max(a.doNoveho(), 0) + time.Millisecond)
			c, err = a.dorovnej(f)
		}
		if errors.As(err, &odmitnuto{}) {
			http.Error(o, err.Error(), 422)
			return
		}
		if err != nil {
			if errors.As(err, &brzy{}) {
				a.popozen()
			}
			posli(o, map[string]any{"cislo": nil, "ceka": len(a.cekajici())})
			return
		}
		posli(o, map[string]any{"cislo": c})
	})
	m.HandleFunc("GET /hlaseni.json", func(o http.ResponseWriter, q *http.Request) {
		v := []map[string]any{}
		for _, f := range a.hlaseni() {
			b, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			d, err := keDeslani(b)
			if err != nil {
				continue
			}
			i, _ := os.Stat(f)
			odeslano, _ := os.ReadFile(f + ".odeslano")
			v = append(v, map[string]any{"id": strings.TrimSuffix(filepath.Base(f), ".json"), "kdy": i.ModTime().Format("2. 1. 2006 15:04"), "text": d["text"], "obrazek": d["obrazek"],
				"odeslano": string(odeslano), "odmitnuto": jeSoubor(f + ".odmitnuto"), "fotka": jeSoubor(f + ".fotka"), "fotkaCeka": jeSoubor(f + ".fotka-ceka")})
		}
		posli(o, map[string]any{"hlaseni": v})
	})
	najdi := func(o http.ResponseWriter, q *http.Request) string {
		id := q.PathValue("id")
		f := filepath.Join(a.slozka, "hlaseni", id+".json")
		if !reId.MatchString(id) || !jeSoubor(f) {
			http.NotFound(o, q)
			return ""
		}
		return f
	}
	m.HandleFunc("DELETE /hlaseni/{id}", func(o http.ResponseWriter, q *http.Request) {
		if q.Header.Get("Origin") != "http://"+q.Host {
			http.Error(o, "Jen z mapy.", 403)
			return
		}
		if f := najdi(o, q); f != "" {
			a.posta.Lock()
			smazHlaseni(f)
			a.posta.Unlock()
			o.WriteHeader(204)
		}
	})
	m.HandleFunc("POST /hlaseni/posli", func(o http.ResponseWriter, q *http.Request) { // zkus čekající hned
		a.mu.Lock()
		clear(a.naCase)
		a.mu.Unlock()
		a.popozen()
		o.WriteHeader(204)
	})
	// Fotka jde nejdřív na disk a hned potom ven. Když to nevyjde, čeká a odejde sama.
	m.HandleFunc("POST /hlaseni/{id}/fotka", func(o http.ResponseWriter, q *http.Request) {
		id := q.PathValue("id")
		var z struct{ Fotka string }
		if !reId.MatchString(id) {
			http.NotFound(o, q)
			return
		}
		if json.NewDecoder(http.MaxBytesReader(o, q.Body, 4<<20)).Decode(&z) != nil || !reFotka.MatchString(z.Fotka) {
			http.Error(o, "fotka nejde přečíst", 400)
			return
		}
		o1, err := obrazek(z.Fotka)
		if err != nil {
			http.Error(o, "fotka nejde přečíst", 400)
			return
		}
		f := a.cestaHlaseni(id)
		if !jeSoubor(f) { // fotka bez jediného tahu je taky hlášení
			if _, stav := a.upravKresbu(id, func(map[string]json.RawMessage) (bool, bool) { return true, true }); stav != 200 {
				http.NotFound(o, q)
				return
			}
		}
		if jeSoubor(f+".odmitnuto") || jeSoubor(f+".zpet") || jeSoubor(f+".fotka") || jeSoubor(f+".fotka-ceka") {
			http.Error(o, "k tomuto hlášení fotka přidat nejde", 409)
			return
		}
		if zapis(f+".fotka-ceka", o1) != nil {
			http.Error(o, "nejde uložit", 500)
			return
		}
		if _, err := a.dorovnej(f); err != nil {
			a.odloz(f, false)
		}
		o.WriteHeader(204)
	})
	a.trasyKresby(m)
}
