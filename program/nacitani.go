package main

// Pozná, že mapa při načítání spadla i s kartou nebo s celým prohlížečem, a příště ji pustí úsporně.
// Okno ohlásí začátek a konec načítání a celou dobu drží spojení /zive. Běžné zavření se ohlásí taky, pád ne.

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"slices"
	"sync"
	"time"
)

type nacitana struct {
	Prohlizec string    `json:"prohlizec"` // pád v jednom prohlížeči neubírá kvalitu v jiném
	Od        time.Time `json:"od"`
	Zila      bool      `json:"zila"`
}

type nacitani struct {
	mu     sync.Mutex
	soubor string
	okna   map[string]nacitana
	zive   map[string]int
	obaly  map[string]chan string
}

// Přerušené spojení prohlížeč obnoví za 3 sekundy.
const navrat = 4 * time.Second

func (n *nacitani) nacti(soubor string) {
	n.soubor, n.okna, n.zive, n.obaly = soubor, map[string]nacitana{}, map[string]int{}, map[string]chan string{}
	if b, err := os.ReadFile(soubor); err == nil {
		json.Unmarshal(b, &n.okna)
	}
	if n.okna == nil {
		n.okna = map[string]nacitana{}
	}
}

// uloz se volá se zámkem. Soubor přežije i pád celého počítače.
func (n *nacitani) uloz() {
	if len(n.okna) == 0 {
		os.Remove(n.soubor)
		return
	}
	b, _ := json.Marshal(n.okna)
	zapis(n.soubor, b)
}

// zije drží jedno spojení. Obal mapy má kód ze 16 znaků, jeho rámečky stejný kód a za ním r a pořadí.
// Když spojení rámečku zmizí a samo se nevrátí, rámeček spadl a obal se to dozví svým spojením.
func (n *nacitani) zije(id string) (spadlo chan string, pryc func()) {
	spadlo = make(chan string, 8)
	if !reId.MatchString(id) {
		return spadlo, func() {}
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	n.zive[id]++
	if o, je := n.okna[id]; je && !o.Zila {
		o.Zila = true
		n.okna[id] = o
		n.uloz()
	}
	obal := id[:min(16, len(id))]
	if obal == id {
		n.obaly[id] = spadlo
	}
	return spadlo, func() {
		n.mu.Lock()
		defer n.mu.Unlock()
		if n.zive[id]--; n.zive[id] > 0 {
			return
		}
		delete(n.zive, id)
		if obal == id {
			if n.obaly[id] == spadlo {
				delete(n.obaly, id)
			}
			return
		}
		time.AfterFunc(navrat, func() {
			n.mu.Lock()
			defer n.mu.Unlock()
			if _, zase := n.zive[id]; !zase {
				select {
				case n.obaly[obal] <- id:
				default: // obal už taky není, nebo nestíhá
				}
			}
		})
	}
}

// zacni zapíše nové načítání a řekne, jestli předchozí ve stejném prohlížeči skončilo pádem.
// zavrene jsou okna, o kterých prohlížeč sám ví, že je člověk normálně zavřel; zahozena = kartu uspal prohlížeč.
func (n *nacitani) zacni(id, prohlizec string, zavrene []string, zahozena bool) (spadla bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	for k, o := range n.okna {
		if _, zije := n.zive[k]; zije || o.Prohlizec != prohlizec || !o.Zila && time.Since(o.Od) < 5*time.Second {
			continue
		}
		spadla = spadla || !zahozena && !slices.Contains(zavrene, k)
		delete(n.okna, k)
	}
	if len(n.okna) > 50 {
		clear(n.okna)
	}
	_, zije := n.zive[id]
	n.okna[id] = nacitana{prohlizec, time.Now(), zije}
	n.uloz()
	return
}

func (n *nacitani) skonci(id string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if _, je := n.okna[id]; je {
		delete(n.okna, id)
		n.uloz()
	}
}

func (a *Appka) trasyNacitani(m *http.ServeMux) {
	// Poslední možnost na Windows: vlastní okno Chromu nebo Edge, které kreslí přes OpenGL místo Direct3D.
	m.HandleFunc("POST /jinak", func(o http.ResponseWriter, q *http.Request) {
		if p := jineProhlizece(); len(p) > 0 && spustPresOpenGL(p[0], a.slozka, "http://127.0.0.1:"+port+"/") == nil {
			o.WriteHeader(204)
			return
		}
		http.Error(o, "na tomto počítači to nejde", 404)
	})
	m.HandleFunc("POST /nacitani", func(o http.ResponseWriter, q *http.Request) {
		var z struct {
			Id       string
			Konec    bool
			Zavrene  []string
			Zahozena bool
		}
		if json.NewDecoder(io.LimitReader(q.Body, 2000)).Decode(&z) != nil || !reId.MatchString(z.Id) {
			http.Error(o, "nerozumím", 400)
			return
		}
		if z.Konec {
			a.nacitani.skonci(z.Id)
			o.WriteHeader(204)
			return
		}
		posli(o, map[string]bool{"spadla": a.nacitani.zacni(z.Id, q.UserAgent(), z.Zavrene, z.Zahozena)})
	})
}
