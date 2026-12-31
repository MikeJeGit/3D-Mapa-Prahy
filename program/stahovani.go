package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const rezerva = 500 << 20 // tolik místa na disku vždy zbude
const primo = 3           // čtverců najednou rovnou cestou; ta rychlost neomezuje, víc by úložiště jen zatěžovalo
const spojeni = 8         // čtverců najednou na cestě pro cizinu: tam má strop každé spojení zvlášť, osm se ještě vejde do limitu požadavků
const marne = 8           // tolikrát po sobě se to smí nepovést bez jediného nového bajtu, dohromady asi minuta

var volno = volnoNaDisku // proměnná kvůli zkoušce plného disku

var klient = &http.Client{CheckRedirect: func(r *http.Request, v []*http.Request) error {
	if r.URL.Scheme != "https" || len(v) > 5 {
		return errors.New("nečekané přesměrování")
	}
	return nil
}}

func zapis(cesta string, b []byte) error {
	t := cesta + ".nove"
	if err := os.WriteFile(t, b, 0o600); err != nil {
		return err
	}
	return os.Rename(t, cesta)
}

func (a *Appka) cesta(f Soubor) string { return filepath.Join(a.slozka, "soubory", f.Sha256) }

func (a *Appka) mam(f Soubor) bool {
	i, err := os.Stat(a.cesta(f))
	return err == nil && i.Size() == f.Bajtu
}

// stahniMaly přečte malý soubor z úložiště celý do paměti.
func stahniMaly(cesta string, nejvic int64) ([]byte, error) {
	k := *klient
	k.Timeout = 15 * time.Second
	r, err := http.NewRequest("GET", adresaMapy+"/"+cesta, nil)
	if err != nil {
		return nil, err
	}
	r.Header.Set("User-Agent", jmenoKlienta)
	o, err := k.Do(r)
	if err != nil {
		return nil, err
	}
	defer o.Body.Close()
	if o.StatusCode != 200 {
		return nil, chybaServeru{stav: o.StatusCode}
	}
	return io.ReadAll(io.LimitReader(o.Body, nejvic))
}

type chybaServeru struct {
	stav  int
	cekej time.Duration
}

func (c chybaServeru) Error() string {
	switch c.stav {
	case 401, 403, 429, 503, 530: // vypnuli jsme ho my, nebo je limit
		return "stahování je dočasně pozastavené, zkus to později. Co už máš stažené, funguje dál. / Downloads are paused for now, please try again later. What you already have keeps working"
	}
	return "úložiště odpovědělo " + strconv.Itoa(c.stav)
}

func cekani(h string) time.Duration {
	n, _ := strconv.Atoi(h)
	return time.Duration(min(max(n, 0), 3600)) * time.Second
}

// stahni pokračuje tam, kde se minule přestalo, a na místo dá jen soubor se správným otiskem.
func (a *Appka) stahni(ctx context.Context, f Soubor, pribylo func(int64)) error {
	cast := a.cesta(f) + ".cast"
	znovu, nejdal := 0, delka(cast)
	for pokus := 0; ; pokus++ {
		err := a.kus(ctx, f, cast, pribylo)
		if err == nil {
			b, e := os.ReadFile(cast)
			if e != nil {
				return e
			}
			if otisk(b) == f.Sha256 {
				return os.Rename(cast, a.cesta(f))
			}
			os.Remove(cast)
			pribylo(-int64(len(b)))
			if znovu++; znovu > 1 {
				return errors.New("stažený soubor nemá správný otisk, zahodil jsem ho")
			}
			nejdal = 0
			continue
		}
		if d := delka(cast); d > nejdal { // něco přibylo, spojení jen vypadlo: naváže se a počítá se od začátku
			nejdal, pokus = d, 0
		}
		var s chybaServeru
		var disk *os.PathError
		if ctx.Err() != nil || errors.As(err, &disk) || errors.As(err, &s) && s.stav >= 400 && s.stav < 500 && s.stav != 429 {
			return err
		}
		if pokus >= marne-1 {
			if s.stav != 0 {
				return err
			}
			return errVypadek
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(max(s.cekej, time.Duration(min(1<<pokus, 20))*krok, pauza(s.stav))):
		}
	}
}

var errVypadek = errors.New("spojení pořád vypadává. Zkus to za chvíli, naváže se tam, kde to skončilo / the connection keeps dropping. Try again in a while, it picks up where it left off")

func delka(cesta string) int64 {
	i, err := os.Stat(cesta)
	if err != nil {
		return 0
	}
	return i.Size()
}

// pauza po odmítnutí kvůli počtu požadavků: limity na serveru se počítají po minutě.
func pauza(stav int) time.Duration {
	if stav == 429 {
		return 20 * krok
	}
	return 0
}

// otevri požádá o soubor od daného místa. Z Česka a Slovenska vede rovná cesta; odjinud ji úložiště odmítne
// a soubor je na druhé, pomalejší. Kdo ji potřebuje, pozná se až z odpovědi, program sám nic o poloze nezjišťuje.
func (a *Appka) otevri(ctx context.Context, f Soubor, od int64) (*http.Response, error) {
	for {
		svet, adresa := a.svet.Load(), adresaMapy
		if svet {
			adresa += "-svet"
		}
		o, err := a.pozadej(ctx, adresa+"/"+f.Cesta, od)
		if err != nil || o.StatusCode != 403 {
			return o, err
		}
		if svet { // odmítly nás obě cesty, stahování je vypnuté
			a.svet.Store(false)
			return o, nil
		}
		o.Body.Close()
		a.svet.Store(true)
	}
}

func (a *Appka) pozadej(ctx context.Context, adresa string, od int64) (*http.Response, error) {
	r, err := http.NewRequestWithContext(ctx, "GET", adresa, nil)
	if err != nil {
		return nil, err
	}
	r.Header.Set("User-Agent", jmenoKlienta)
	r.Header.Set("Accept-Encoding", "identity")
	if od > 0 {
		r.Header.Set("Range", fmt.Sprintf("bytes=%d-", od))
	}
	return klient.Do(r)
}

func (a *Appka) kus(ctx context.Context, f Soubor, cast string, pribylo func(int64)) error {
	h, err := os.OpenFile(cast, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer h.Close()
	mam, _ := h.Seek(0, io.SeekEnd)
	if mam == f.Bajtu {
		return nil
	}
	if mam > f.Bajtu {
		h.Truncate(0)
		pribylo(-mam)
		mam = 0
	}
	ctx, konec := context.WithCancel(ctx)
	defer konec()
	hlidac := time.AfterFunc(60*time.Second, konec) // minuta bez jediného bajtu = spadlé spojení
	defer hlidac.Stop()
	o, err := a.otevri(ctx, f, mam)
	if err != nil {
		return err
	}
	defer o.Body.Close()
	switch {
	case o.StatusCode == 206 && strings.HasPrefix(o.Header.Get("Content-Range"), fmt.Sprintf("bytes %d-", mam)):
	case o.StatusCode == 200:
		h.Truncate(0)
		pribylo(-mam)
		mam = 0
	default:
		return chybaServeru{o.StatusCode, cekani(o.Header.Get("Retry-After"))}
	}
	h.Seek(mam, io.SeekStart)
	buf := make([]byte, 128<<10)
	for {
		n, e := o.Body.Read(buf)
		if n > 0 {
			hlidac.Reset(60 * time.Second)
			if mam += int64(n); mam > f.Bajtu {
				h.Truncate(0)
				return errors.New("soubor je větší, než má být")
			}
			if _, err := h.Write(buf[:n]); err != nil {
				return err
			}
			pribylo(int64(n))
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
	}
	if mam != f.Bajtu {
		return io.ErrUnexpectedEOF
	}
	return nil
}

// Prace je jedno stahování: buď běží, nebo stojí. Víc najednou nespouštíme.
type Prace struct {
	Nazev  string `json:"nazev"`
	Bajtu  int64  `json:"bajtu"`
	Mam    int64  `json:"mam"`
	Bezi   bool   `json:"bezi"`
	Chyba  string `json:"chyba"`
	zastav context.CancelFunc
}

// chybejici vrátí čtverce, které na disku nejsou v aktuální verzi, a kolik se musí dotáhnout.
func (a *Appka) chybejici(jmena []string) (co []string, bajtu int64) {
	s := a.seznam()
	for _, j := range jmena {
		f, je := s.Ctverce[j]
		if !je {
			continue
		}
		if !a.mam(f) {
			co = append(co, j)
			bajtu += f.Bajtu
			if i, err := os.Stat(a.cesta(f) + ".cast"); err == nil {
				bajtu -= min(i.Size(), f.Bajtu)
			}
		} else if a.stazeno()[j].Sha256 != f.Sha256 {
			co = append(co, j)
		}
	}
	return
}

func (a *Appka) spustStahovani(nazev string, jmena []string) error {
	co, bajtu := a.chybejici(jmena)
	if v := volno(a.slozka); v >= 0 && v < bajtu+rezerva {
		return fmt.Errorf("na disku je volných %d MB, potřebuješ %d MB", v>>20, (bajtu+rezerva)>>20)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.prace.Bezi {
		return errors.New("jedno stahování už běží, počkej na něj nebo ho zastav")
	}
	ctx, zastav := context.WithCancel(context.Background())
	p := &Prace{Nazev: nazev, Bajtu: bajtu, Bezi: true, zastav: zastav}
	a.prace = p
	s := a.s
	go func() {
		defer zastav()
		fronta := make(chan string)
		var w sync.WaitGroup
		bezi := 0
		pridej := func(kolik int) {
			for ; bezi < kolik; bezi++ {
				w.Go(func() {
					for j := range fronta {
						f := s.Ctverce[j]
						var err error
						if !a.mam(f) {
							err = a.stahni(ctx, f, func(n int64) { a.mu.Lock(); p.Mam += n; a.mu.Unlock() })
						}
						a.mu.Lock()
						if err == nil {
							a.st[j] = f
							a.ulozStazeno()
						} else if p.Chyba == "" {
							if p.Chyba = "Stahování se přerušilo: " + err.Error(); ctx.Err() != nil {
								p.Chyba = "Zastaveno. Příště se naváže tam, kde to skončilo."
							}
							zastav()
						}
						a.mu.Unlock()
					}
				})
			}
		}
		pridej(primo)
	davka:
		for i := 0; i < len(co); {
			if a.svet.Load() { // pozná se až z první odpovědi
				pridej(spojeni)
			}
			select {
			case fronta <- co[i]:
				i++
			case <-ctx.Done():
				break davka
			case <-time.After(krok):
			}
		}
		close(fronta)
		w.Wait()
		a.uklid()
		a.mu.Lock()
		p.Bezi = false
		a.mu.Unlock()
	}()
	return nil
}

// ulozStazeno volej se zámkem.
func (a *Appka) ulozStazeno() {
	b, _ := json.Marshal(a.st)
	if err := zapis(filepath.Join(a.slozka, "stazeno.json"), b); err != nil {
		a.prace.Chyba = "Nejde zapisovat na disk: " + err.Error()
	}
}

// uklid smaže soubory, na které už žádný čtverec neukazuje. Rozdělané kusy aktuální verze nechá.
func (a *Appka) uklid() {
	a.mu.Lock()
	defer a.mu.Unlock()
	drz := map[string]bool{}
	for _, f := range a.st {
		drz[f.Sha256] = true
	}
	drz[a.adrSoubor.Sha256] = true // hledá se v nich, dokud nejsou nové
	for _, m := range []map[string]Soubor{a.s.Ctverce, a.s.Drobne} {
		for _, f := range m {
			drz[f.Sha256], drz[f.Sha256+".cast"] = true, true
		}
	}
	e, _ := os.ReadDir(filepath.Join(a.slozka, "soubory"))
	for _, i := range e {
		if !drz[i.Name()] {
			os.Remove(filepath.Join(a.slozka, "soubory", i.Name()))
		}
	}
}
