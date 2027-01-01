// 3D mapa Prahy pro Windows a Mac. Stáhne čtverce města, ověří jejich otisk a ukáže je v prohlížeči.
// Poslouchá jen na 127.0.0.1. Ven odchází jen to, co člověk sám odešle: hlášení chyby i s identifikátorem, fotka a „potvrdit chybu“.
package main

import (
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed web
var web embed.FS

// Klíč je veřejná půlka, jen se jím ověřuje podpis mapy.
var (
	verzeProgramu = "0.3"
	vydanaAdresa  = "https://github-3dmapa-praha.mikeo.cz/praha3d"
	vydanyKlic    = "MCowBQYDK2VwAyEAs2B/pgqzI3ccnRT84OqfiqILH9H9oCG+xeOfoatY9JI="
)

// Adresa je jen jedna a z ní plynou tři: data, pomalejší stahování pro cizinu (-svet) a příjem hlášení (-prijem).
var (
	adresaMapy   = prostredi("PRAHA_ADRESA", vydanaAdresa)
	adresaPrijmu = prostredi("PRAHA_PRIJEM", adresaMapy+"-prijem") // jinak jen při zkoušce
	klic         = prostredi("PRAHA_KLIC", vydanyKlic)
	port         = prostredi("PRAHA_PORT", "8747")
	jmenoKlienta = "3D-Mapa-Prahy/" + verzeProgramu
	krok         = time.Second
)

func prostredi(k, jinak string) string {
	if v := os.Getenv(k); v != "" {
		return strings.TrimRight(v, "/")
	}
	return jinak
}

func bezpecna(adresa string) bool {
	u, err := url.Parse(adresa)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http" && u.Hostname() == "127.0.0.1")
}

type Appka struct {
	slozka     string
	mu         sync.Mutex
	s          *Seznam
	seznamOd   time.Time   // kdy jsme se naposledy ptali po novém seznamu
	svet       atomic.Bool // úložiště nás poslalo na cestu pro cizinu
	stav       *Stav       // veřejný stav mapy: nahlášené chyby, na co se čeká, na čem se dělá
	stavOd     time.Time
	budik      chan struct{} // popožene odesílání čekajících hlášení
	posta      sync.Mutex    // hlášení odcházejí po jednom
	kresby     sync.Mutex    // úpravy rozkreslených hlášení na disku
	naCase     map[string]time.Time
	poslano    map[string]time.Time
	noveOd     time.Time   // kdy naposledy odešlo nové hlášení
	potize     atomic.Bool // poslední odesílání nevyšlo
	takyMu     sync.Mutex
	identitaMu sync.Mutex
	nacitani   nacitani
	posledni   string            // číslo posledního doručeného hlášení
	st         map[string]Soubor // co je na disku a mapa to ukazuje; po aktualizaci seznamu drží starou verzi, dokud člověk neklikne
	prace      *Prace
	adresy     *Adresar // adresy Prahy pro hledání, nil = ještě nejsou
	adrSoubor  Soubor
	adrOd      time.Time
	adrPrace   sync.Mutex
	zive       atomic.Int64
	ticho      atomic.Int64 // kdy se zavřelo poslední okno
	konec      chan struct{}
	jednou     sync.Once
}

func (a *Appka) seznam() *Seznam { a.mu.Lock(); defer a.mu.Unlock(); return a.s }
func (a *Appka) stazeno() map[string]Soubor {
	a.mu.Lock()
	defer a.mu.Unlock()
	m := make(map[string]Soubor, len(a.st))
	for k, v := range a.st {
		m[k] = v
	}
	return m
}

func slozkaDat() string {
	if s := os.Getenv("PRAHA_SLOZKA"); s != "" {
		return s
	}
	d, err := os.UserConfigDir() // Mac: ~/Library/Application Support
	if runtime.GOOS == "windows" {
		d, err = os.UserCacheDir() // %LocalAppData%, ať se gigabajty nesynchronizují s firemním profilem
	}
	if err != nil {
		d = os.TempDir()
	}
	return filepath.Join(d, "3D-Mapa-Prahy")
}

func nova(slozka string) (*Appka, error) {
	for _, d := range []string{"soubory", "hlaseni", "kresby"} {
		if err := os.MkdirAll(filepath.Join(slozka, d), 0o700); err != nil {
			return nil, err
		}
	}
	prazdne, _ := filepath.Glob(filepath.Join(slozka, "kresby", "*")) // otevřené kreslení bez jediného tahu
	for _, f := range prazdne {
		os.Remove(f)
	}
	a := &Appka{slozka: slozka, naCase: map[string]time.Time{}, poslano: map[string]time.Time{}, st: map[string]Soubor{}, prace: &Prace{}, konec: make(chan struct{}), budik: make(chan struct{}, 1)}
	a.ticho.Store(time.Now().UnixNano())
	if b, err := os.ReadFile(filepath.Join(slozka, "stazeno.json")); err == nil {
		json.Unmarshal(b, &a.st)
	}
	a.nacitani.nacti(filepath.Join(slozka, "nacitani.json"))
	a.noveOd = a.posledniNove()
	a.identita() // vznikne při prvním spuštění; když to nejde, zkusí se to znovu u hlášení
	for j, f := range a.st {
		if !reCtverec.MatchString(j) || !reOtisk.MatchString(f.Sha256) || !a.mam(f) {
			delete(a.st, j)
		}
	}
	return a, a.nactiSeznam()
}

// nactiSeznam vezme novější podepsaný seznam. Bez internetu jede z toho, co je na disku.
func (a *Appka) nactiSeznam() error {
	a.mu.Lock()
	a.seznamOd = time.Now()
	a.mu.Unlock()
	f := filepath.Join(a.slozka, "seznam.json")
	var mam *Seznam
	if b, err := os.ReadFile(f); err == nil {
		mam, _ = overSeznam(b, klic)
	}
	b, err := stahniMaly("seznam.json", 4<<20)
	var novy *Seznam
	if err == nil {
		novy, err = overSeznam(b, klic)
	}
	if novy != nil && (mam == nil || novy.Poradi > mam.Poradi) { // starší seznam nikdy, ani správně podepsaný
		if e := zapis(f, b); e != nil {
			return e
		}
		mam = novy
	}
	if mam == nil {
		return fmt.Errorf("nepovedlo se stáhnout seznam mapy: %w", err)
	}
	a.mu.Lock()
	a.s = mam
	a.mu.Unlock()
	return nil
}

var (
	reHost    = regexp.MustCompile(`^(127\.0\.0\.1|(d[1-6]\.)?localhost)$`)
	reMapa    = regexp.MustCompile(`^/stranky/(e-\d{3}_n-\d{4})\.html$`)
	reStranka = regexp.MustCompile(`^/(hlaseni|zdroje|stranky/[^/]+)?$`)
	reId      = regexp.MustCompile(`^[a-z0-9]{8,40}$`)
	reVlozit  = []byte("<head>")
)

func (a *Appka) sluzba() http.Handler {
	m := http.NewServeMux()
	soubor := func(jmeno, typ string) http.HandlerFunc {
		return func(o http.ResponseWriter, q *http.Request) {
			b, _ := web.ReadFile("web/" + jmeno)
			o.Header().Set("Content-Type", typ)
			o.Write(b)
		}
	}
	const html = "text/html; charset=utf-8"
	m.HandleFunc("GET /{$}", soubor("prehled.html", html))
	m.HandleFunc("GET /hlaseni", soubor("hlaseni.html", html))
	m.HandleFunc("GET /zdroje", soubor("zdroje.html", html))
	m.HandleFunc("GET /spolecne.css", soubor("spolecne.css", "text/css; charset=utf-8"))
	m.HandleFunc("GET /spolecne.js", soubor("spolecne.js", "text/javascript; charset=utf-8"))
	m.HandleFunc("GET /ja", func(o http.ResponseWriter, q *http.Request) { io.WriteString(o, "3D-Mapa-Prahy") })
	m.HandleFunc("GET /zive", a.zivo)
	m.HandleFunc("GET /stav.json", func(o http.ResponseWriter, q *http.Request) {
		a.mu.Lock()
		obnov := time.Since(a.seznamOd) >= 600*krok && !a.prace.Bezi
		if obnov {
			a.seznamOd = time.Now()
		}
		a.mu.Unlock()
		if obnov { // mapa přibývá po částech, nové čtverce se nabídnou i bez nového spuštění
			go func() { a.nactiSeznam(); a.obnovStav(); a.obnovAdresy() }()
		}
		posli(o, a.prehled())
	})
	m.HandleFunc("GET /stranky/{jmeno}", a.mapa)
	m.HandleFunc("GET /nahledy/{jmeno}", a.nahled)
	m.HandleFunc("GET /ctverec/{jmeno}", func(o http.ResponseWriter, q *http.Request) {
		f, je := a.seznam().Ctverce[q.PathValue("jmeno")]
		posli(o, map[string]any{"je": je, "bajtu": f.Bajtu, "pripravuje": a.pripravuje(q.PathValue("jmeno"))})
	})
	m.HandleFunc("POST /stahni", func(o http.ResponseWriter, q *http.Request) {
		var z struct {
			Ctvrt, Ctverec  string
			Vse, Aktualizuj bool
		}
		if json.NewDecoder(io.LimitReader(q.Body, 2000)).Decode(&z) != nil {
			http.Error(o, "nerozumím", 400)
			return
		}
		s := a.seznam()
		nazev, co := z.Ctvrt, s.Ctvrti[z.Ctvrt]
		switch {
		case z.Vse:
			nazev, co = "Celá mapa", odStredu(s)
		case z.Aktualizuj:
			nazev, co = "Aktualizace", klice(a.stazeno())
		case z.Ctverec != "":
			nazev, co = "Čtverec "+z.Ctverec, []string{z.Ctverec}
		}
		if len(co) == 0 || z.Ctverec != "" && !reCtverec.MatchString(z.Ctverec) {
			http.Error(o, "toto v mapě není", 404)
			return
		}
		if err := a.spustStahovani(nazev, co); err != nil {
			http.Error(o, err.Error(), 409)
			return
		}
		posli(o, a.prehled())
	})
	m.HandleFunc("POST /zastav", func(o http.ResponseWriter, q *http.Request) {
		a.mu.Lock()
		if a.prace.zastav != nil {
			a.prace.zastav()
		}
		a.mu.Unlock()
		o.WriteHeader(204)
	})
	m.HandleFunc("POST /konec", func(o http.ResponseWriter, q *http.Request) {
		o.WriteHeader(204)
		a.jednou.Do(func() { close(a.konec) })
	})
	a.trasyHlaseni(m)
	a.trasyStavu(m)
	a.trasyIdentity(m)
	a.trasyAdres(m)
	a.trasyNacitani(m)
	return http.HandlerFunc(func(o http.ResponseWriter, q *http.Request) {
		h := o.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		ramce := "http://127.0.0.1:" + port + " http://localhost:" + port
		for i := range 6 {
			ramce += fmt.Sprintf(" http://d%d.localhost:%s", i+1, port)
		}
		// stránky smí mluvit jen s tímhle programem, ven ne
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self' 'unsafe-inline' 'unsafe-eval' blob:; worker-src blob:; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; media-src blob:; connect-src 'self' data: blob:; frame-src "+ramce+"; frame-ancestors "+ramce+"; base-uri 'none'; form-action 'none'")
		host, p, err := net.SplitHostPort(q.Host)
		if err != nil || p != port || !reHost.MatchString(host) {
			http.Error(o, "Jen z tohoto počítače.", 403)
			return
		}
		// cizí web nesmí ani číst obrázky a proudy: držel by program zapnutý; smí jen odkázat na stránku
		if w := q.Header.Get("Sec-Fetch-Site"); w == "cross-site" || w == "same-site" {
			d := q.Header.Get("Sec-Fetch-Dest")
			if !reStranka.MatchString(q.URL.Path) || d != "document" && d != "iframe" {
				http.Error(o, "Jen z mapy.", 403)
				return
			}
		}
		if q.Method == "POST" && q.Header.Get("Origin") != "http://"+q.Host { // cizí web nesmí nic spustit
			http.Error(o, "Jen z mapy.", 403)
			return
		}
		m.ServeHTTP(o, q)
	})
}

func klice[V any](m map[string]V) []string {
	k := make([]string, 0, len(m))
	for j := range m {
		k = append(k, j)
	}
	slices.Sort(k)
	return k
}

// odStredu vrátí všechny čtverce po čtvrtích od první, ať jde mapa brzo otevřít.
func odStredu(s *Seznam) (v []string) {
	bylo := map[string]bool{}
	pridej := func(c []string) {
		for _, j := range c {
			if !bylo[j] {
				bylo[j] = true
				v = append(v, j)
			}
		}
	}
	pridej(s.Ctvrti[s.Prvni])
	for _, n := range s.Nazvy {
		pridej(s.Ctvrti[n])
	}
	pridej(klice(s.Ctverce))
	return
}

func posli(o http.ResponseWriter, d any) {
	o.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(o).Encode(d)
}

func (a *Appka) prehled() map[string]any {
	a.mu.Lock()
	p := *a.prace // dřív než seznam stažených, jinak by po posledním čtverci chvilku hlásil konec, ale ne všechno
	a.mu.Unlock()
	s, st := a.seznam(), a.stazeno()
	type radek struct {
		Nazev   string `json:"nazev"`
		Ctvercu int    `json:"ctvercu"`
		Bajtu   int64  `json:"bajtu"`
		Chybi   int64  `json:"chybi"`
		Hotovo  bool   `json:"hotovo"`
		Mam     int    `json:"mam"`
		Ceka    int    `json:"ceka"` // kolik čtverců čtvrti teprve připravujeme
		Otevri  string `json:"otevri"`
	}
	udelej := func(n string, c []string) radek {
		r := radek{Nazev: n, Ctvercu: len(c), Hotovo: true}
		for _, j := range c {
			r.Bajtu += s.Ctverce[j].Bajtu
			if _, je := st[j]; !je {
				r.Hotovo = false
				continue
			}
			if r.Mam++; r.Otevri == "" {
				r.Otevri = j
			}
		}
		_, r.Chybi = a.chybejici(c)
		r.Ceka = len(s.Pripravujeme[n])
		return r
	}
	var ctvrti []radek
	hotove, pripravujeme := a.casti()
	for _, n := range hotove {
		ctvrti = append(ctvrti, udelej(n, s.Ctvrti[n]))
	}
	zmeneno, zmenaB := a.chybejici(klice(st))
	return map[string]any{"verze": s.Verze, "program": verzeProgramu, "prvni": s.Prvni, "ctvrti": ctvrti, "vse": udelej("Celá mapa", klice(s.Ctverce)), "stazeno": klice(st), "pripravujeme": pripravujeme, "svet": a.svet.Load(),
		"aktualizace": map[string]any{"ctvercu": len(zmeneno), "bajtu": zmenaB}, "volno": volno(a.slozka), "rezerva": rezerva, "prace": p, "slozka": a.slozka, "hlaseni": len(a.hlaseni()), "ceka": len(a.cekajici()), "nova": a.novyProgram()}
}

func (a *Appka) pripravuje(ctverec string) bool {
	for _, c := range a.seznam().Pripravujeme {
		if slices.Contains(c, ctverec) {
			return true
		}
	}
	return false
}

// casti rozdělí čtvrti na ty, ze kterých už něco vyšlo, a ty, které se teprve připravují.
func (a *Appka) casti() (hotove, pripravujeme []string) {
	s := a.seznam()
	pripravujeme = []string{}
	hotove = []string{}
	for _, n := range s.Nazvy {
		if _, je := s.Ctvrti[n]; je {
			hotove = append(hotove, n)
		} else if _, je := s.Pripravujeme[n]; je {
			pripravujeme = append(pripravujeme, n)
		}
	}
	return
}

// mapa podá obal, čtverec z disku, nebo stránku s nabídkou, že se čtverec stáhne. Sama nikdy nic nestahuje.
func (a *Appka) mapa(o http.ResponseWriter, q *http.Request) {
	m := reMapa.FindStringSubmatch(q.URL.Path)
	if m == nil {
		http.NotFound(o, q)
		return
	}
	o.Header().Set("Content-Type", "text/html; charset=utf-8")
	stranka, ram := strings.Contains(q.Header.Get("Accept"), "text/html"), q.URL.Query().Has("ram")
	if stranka && !ram {
		b, _ := web.ReadFile("web/obal.html")
		o.Write(b)
		return
	}
	f, je := a.stazeno()[m[1]]
	var g []byte
	if je {
		var err error
		if g, err = os.ReadFile(a.cesta(f)); err != nil || otisk(g) != f.Sha256 { // poškozený soubor zahodíme, nabídne se znovu
			a.mu.Lock()
			delete(a.st, m[1])
			a.ulozStazeno()
			a.mu.Unlock()
			os.Remove(a.cesta(f))
			je = false
		}
	}
	if !je {
		if stranka {
			b, _ := web.ReadFile("web/chybi.html")
			o.Write(b)
			return
		}
		http.Error(o, "čtverec není stažený", 404)
		return
	}
	if !stranka { // soused si čte jen data
		o.Header().Set("Content-Encoding", "gzip")
		o.Write(g)
		return
	}
	r, err := gzip.NewReader(bytes.NewReader(g))
	if err != nil {
		http.Error(o, "vadný čtverec", 500)
		return
	}
	h, err := io.ReadAll(io.LimitReader(r, 256<<20))
	if err != nil {
		http.Error(o, "vadný čtverec", 500)
		return
	}
	hlava, _ := web.ReadFile("web/hlava.js")
	hud, _ := web.ReadFile("web/hud.js")
	vrstva, _ := web.ReadFile("web/vrstva.js")
	hledani, _ := web.ReadFile("web/hledani.js")
	casti := strings.Split(f.Verze, "-")
	i := bytes.Index(h, reVlozit) + len(reVlozit)
	if i < len(reVlozit) {
		i = 0
	}
	o.Write(h[:i])
	fmt.Fprintf(o, "<script>%s</script>", hlava)
	o.Write(h[i:])
	fmt.Fprintf(o, "<script>const VERZE_MAPY=%q;%s</script><script>%s</script><script>%s</script>", casti[len(casti)-1], hud, vrstva, hledani)
}

func (a *Appka) nahled(o http.ResponseWriter, q *http.Request) {
	f, je := a.seznam().Drobne["nahledy/"+q.PathValue("jmeno")]
	if !je {
		http.NotFound(o, q)
		return
	}
	if !a.mam(f) {
		if err := a.stahni(q.Context(), f, func(int64) {}); err != nil {
			http.Error(o, "náhled není", 503)
			return
		}
	}
	o.Header().Set("Content-Type", "image/jpeg")
	http.ServeFile(o, q, a.cesta(f))
}

// zivo drží každé otevřené okno mapy. Když se zavře poslední a nic se nestahuje, program se po deseti minutách sám ukončí.
func (a *Appka) zivo(o http.ResponseWriter, q *http.Request) {
	o.Header().Set("Content-Type", "text/event-stream")
	io.WriteString(o, "data: ano\n\n")
	http.NewResponseController(o).Flush()
	spadlo, pryc := a.nacitani.zije(q.URL.Query().Get("mapa"))
	defer pryc()
	a.zive.Add(1)
	defer func() { a.ticho.Store(time.Now().UnixNano()); a.zive.Add(-1) }()
	for {
		select {
		case <-q.Context().Done():
			return
		case <-a.konec:
			return
		case okno := <-spadlo:
			fmt.Fprintf(o, "data: spadlo %s\n\n", okno)
			http.NewResponseController(o).Flush()
		}
	}
}

func (a *Appka) hlidejAktualizace() {
	t := time.NewTicker(max(60*krok, 50*time.Millisecond))
	defer t.Stop()
	for {
		select {
		case <-a.konec:
			return
		case <-t.C:
			a.mu.Lock()
			obnov := time.Since(a.seznamOd) >= 600*krok && !a.prace.Bezi
			if obnov {
				a.seznamOd = time.Now()
			}
			a.mu.Unlock()
			if obnov {
				a.nactiSeznam()
				a.obnovStav()
				a.obnovAdresy()
			}
		}
	}
}

func (a *Appka) hlidejKonec(po time.Duration) {
	for range time.Tick(max(po/20, 50*time.Millisecond)) {
		a.mu.Lock()
		bezi := a.prace.Bezi
		a.mu.Unlock()
		if bezi {
			a.ticho.Store(time.Now().UnixNano())
		}
		if a.zive.Load() == 0 && time.Since(time.Unix(0, a.ticho.Load())) > po {
			a.jednou.Do(func() { close(a.konec) })
			return
		}
	}
}

func bezim() bool {
	k := http.Client{Timeout: 2 * time.Second}
	o, err := k.Get("http://127.0.0.1:" + port + "/ja")
	if err != nil {
		return false
	}
	defer o.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(o.Body, 100))
	return string(b) == "3D-Mapa-Prahy"
}

// bezici vrátí verzi programu, který už tu běží.
func bezici() string {
	k := http.Client{Timeout: 5 * time.Second}
	o, err := k.Get("http://127.0.0.1:" + port + "/stav.json")
	if err != nil {
		return ""
	}
	defer o.Body.Close()
	var s struct{ Program string }
	json.NewDecoder(io.LimitReader(o.Body, 8<<20)).Decode(&s)
	return s.Program
}

func ukonci() {
	r, err := http.NewRequest("POST", "http://127.0.0.1:"+port+"/konec", nil)
	if err != nil {
		return
	}
	r.Header.Set("Origin", "http://127.0.0.1:"+port)
	k := http.Client{Timeout: 5 * time.Second}
	if o, err := k.Do(r); err == nil {
		o.Body.Close()
	}
	for i := 0; i < 50 && bezim(); i++ {
		time.Sleep(100 * time.Millisecond)
	}
}

func server() error {
	if !bezpecna(adresaMapy) || !bezpecna(adresaPrijmu) {
		return errors.New("úložiště i příjem hlášení musí být na https")
	}
	l, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		return err
	}
	a, err := nova(slozkaDat())
	if err != nil {
		// bez okna a bez terminálu by chyba zapadla, proto ji ukáže prohlížeč
		chyba := err.Error()
		s := &http.Server{Handler: http.HandlerFunc(func(o http.ResponseWriter, q *http.Request) {
			if q.URL.Path == "/ja" {
				io.WriteString(o, "3D-Mapa-Prahy")
				return
			}
			o.Header().Set("Content-Type", "text/plain; charset=utf-8")
			o.WriteHeader(503)
			io.WriteString(o, "Mapu se nepovedlo spustit.\n\n"+chyba+"\n\nKdyž nejsi připojený k internetu, připoj se a za minutu program spusť znovu.")
		})}
		time.AfterFunc(20*time.Second, func() { s.Close() })
		s.Serve(l)
		return err
	}
	po := 10 * time.Minute
	if ms, e := strconv.Atoi(os.Getenv("PRAHA_KONEC_MS")); e == nil {
		po = time.Duration(ms) * time.Millisecond
	}
	go a.hlidejKonec(po)
	go a.hlidejAktualizace()
	go a.dorucuj()
	go a.obnovStav()
	go a.obnovAdresy()
	s := &http.Server{Handler: a.sluzba(), ReadHeaderTimeout: 10 * time.Second}
	go func() { <-a.konec; time.Sleep(200 * time.Millisecond); s.Close() }()
	err = s.Serve(l)
	a.rozluc()
	if !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func main() {
	if v, _ := strconv.Atoi(os.Getenv("PRAHA_KROK_MS")); v > 0 {
		krok = time.Duration(v) * time.Millisecond
	}
	if len(os.Args) == 2 && os.Args[1] == "-server" {
		if err := server(); err != nil {
			fmt.Fprintln(os.Stderr, "Mapu se nepovedlo spustit:", err)
			os.Exit(1)
		}
		return
	}
	// Poklepání: pustí server na pozadí, otevře prohlížeč a skončí. Díky tomu jde poklepat znovu, i když mapa běží.
	if b := bezici(); b != "" && novejsi(strings.Split(verzeProgramu, "-")[0], b) { // člověk pustil novější program, starý mu uvolní místo
		ukonci()
	}
	if !bezim() {
		d := slozkaDat()
		os.MkdirAll(d, 0o700)
		log, _ := os.Create(filepath.Join(d, "zaznam.txt"))
		ja, err := os.Executable()
		if err != nil {
			os.Exit(1)
		}
		c := exec.Command(ja, "-server")
		c.Stdout, c.Stderr = log, log
		oddel(c)
		if err := c.Start(); err != nil {
			os.Exit(1)
		}
		for i := 0; i < 100 && !bezim(); i++ {
			time.Sleep(200 * time.Millisecond)
		}
	}
	if os.Getenv("PRAHA_BEZ_PROHLIZECE") == "" {
		otevriMapu("http://127.0.0.1:" + port + "/")
	}
}
