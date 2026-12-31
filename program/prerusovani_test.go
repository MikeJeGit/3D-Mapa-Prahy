package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// trhac je úložiště, které spojení utíná. utni vrátí, po kolika bajtech; záporné číslo = nech být, nula = neposlat nic.
type trhac struct {
	mu       sync.Mutex
	data     map[string][]byte
	utni     func(cesta string, od, celkem int) int
	pozadavk map[string][]int // odkud si program řekl
	poslano  atomic.Int64
	ted, max atomic.Int64
	zdrz     time.Duration
	cizina   bool
}

func (u *trhac) ServeHTTP(o http.ResponseWriter, q *http.Request) {
	n := u.ted.Add(1)
	defer u.ted.Add(-1)
	for m := u.max.Load(); n > m && !u.max.CompareAndSwap(m, n); m = u.max.Load() {
	}
	time.Sleep(u.zdrz)
	if u.cizina && !strings.HasPrefix(q.URL.Path, "/praha3d-svet/") {
		o.WriteHeader(403)
		return
	}
	q.URL.Path = strings.TrimPrefix(strings.TrimPrefix(q.URL.Path, "/praha3d-svet"), "/praha3d")
	b, od := u.data[q.URL.Path], 0
	if b == nil {
		o.WriteHeader(404)
		return
	}
	if r := q.Header.Get("Range"); r != "" {
		od, _ = strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(r, "bytes="), "-"))
		o.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", od, len(b)-1, len(b)))
	}
	u.mu.Lock()
	u.pozadavk[q.URL.Path] = append(u.pozadavk[q.URL.Path], od)
	k := u.utni(q.URL.Path, od, len(b))
	u.mu.Unlock()
	o.Header().Set("Content-Length", strconv.Itoa(len(b)-od))
	if od > 0 {
		o.WriteHeader(206)
	}
	kus := b[od:]
	if k >= 0 && k < len(kus) {
		kus = kus[:k]
	}
	o.Write(kus)
	u.poslano.Add(int64(len(kus)))
	if len(kus) < len(b)-od {
		http.NewResponseController(o).Flush()
		panic(http.ErrAbortHandler) // tvrdé utnutí uprostřed, jako když Cloudflare ukončí požadavek
	}
}

func trhaniTest(t *testing.T, kolik, velikost int, utni func(string, int, int) int) (*Appka, *trhac, []string) {
	t.Helper()
	u := &trhac{data: map[string][]byte{}, utni: utni, pozadavk: map[string][]int{}}
	s := &Seznam{Ctverce: map[string]Soubor{}}
	var jmena []string
	for i := range kolik {
		b := make([]byte, velikost+i)
		for j := range b {
			b[j] = byte(rand.Uint32())
		}
		h := sha256.Sum256(b)
		c := fmt.Sprintf("v15a/%03d.gz", i)
		u.data["/"+c] = b
		j := fmt.Sprintf("e-7%02d_n-1043", i)
		s.Ctverce[j] = Soubor{Cesta: c, Bajtu: int64(len(b)), Sha256: hex.EncodeToString(h[:])}
		jmena = append(jmena, j)
	}
	srv := httptest.NewServer(u)
	stara, staryKrok := adresaMapy, krok
	adresaMapy, krok = srv.URL+"/praha3d", time.Millisecond
	t.Cleanup(func() { srv.Close(); adresaMapy, krok = stara, staryKrok })
	a := &Appka{slozka: t.TempDir(), s: s, st: map[string]Soubor{}, prace: &Prace{}}
	os.MkdirAll(a.slozka+"/soubory", 0o700)
	return a, u, jmena
}

func dobehni(t *testing.T, a *Appka) Prace {
	t.Helper()
	for range 6000 {
		a.mu.Lock()
		p := *a.prace
		a.mu.Unlock()
		if !p.Bezi {
			return p
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("stahování neskončilo")
	return Prace{}
}

// Skoro každé spojení spadne v náhodném místě. Stahování to samo dotáhne, nic neposílá dvakrát a nic nezkazí.
func TestSpojeniSeTrha(t *testing.T) {
	const kolik, velikost = 40, 200_000
	a, u, jmena := trhaniTest(t, kolik, velikost, func(_ string, od, celkem int) int {
		if rand.IntN(10) == 0 {
			return -1
		}
		return rand.IntN(60_000)
	})
	u.zdrz = 2 * time.Millisecond
	if err := a.spustStahovani("Celá mapa", jmena); err != nil {
		t.Fatal(err)
	}
	p := dobehni(t, a)
	if p.Chyba != "" || len(a.stazeno()) != kolik || p.Mam != p.Bajtu {
		t.Fatalf("chyba %q, staženo %d z %d, %d B z %d", p.Chyba, len(a.stazeno()), kolik, p.Mam, p.Bajtu)
	}
	for _, j := range jmena {
		f := a.s.Ctverce[j]
		if b, err := os.ReadFile(a.cesta(f)); err != nil || otisk(b) != f.Sha256 {
			t.Errorf("%s je poškozený: %v", j, err)
		}
	}
	pozadavku := 0
	for c, m := range u.pozadavk {
		pozadavku += len(m)
		for i := 1; i < len(m); i++ {
			if m[i] < m[i-1] {
				t.Errorf("%s začal znovu od %d, předtím byl na %d", c, m[i], m[i-1])
			}
		}
	}
	if pozadavku < 3*kolik {
		t.Errorf("server skoro netrhal, jen %d požadavků", pozadavku)
	}
	t.Logf("%d čtverců, %d požadavků, nejvíc %d najednou", kolik, pozadavku, u.max.Load())
}

// Tak to vypadalo na -svet: každé spojení utnuté po stejném kousku, výpadků na soubor je víc než povolených marných pokusů.
func TestVicVypadkuNezPokusu(t *testing.T) {
	a, u, jmena := trhaniTest(t, 1, 100_000, func(string, int, int) int { return 4_000 })
	if err := a.stahni(context.Background(), a.s.Ctverce[jmena[0]], func(int64) {}); err != nil {
		t.Fatal(err)
	}
	if n := len(u.pozadavk["/v15a/000.gz"]); n <= marne {
		t.Fatalf("jen %d požadavků", n)
	}
}

// Když nepřibude ani bajt, přestane to po daném počtu pokusů a řekne to lidsky. Co je na disku, zůstane.
func TestBezPostupuSkonci(t *testing.T) {
	a, u, jmena := trhaniTest(t, 1, 100_000, func(_ string, od, _ int) int {
		if od == 0 {
			return 30_000
		}
		return 0
	})
	err := a.spustStahovani("Celá mapa", jmena)
	if err != nil {
		t.Fatal(err)
	}
	p := dobehni(t, a)
	if !strings.Contains(p.Chyba, "vypadává") || !strings.Contains(p.Chyba, "keeps dropping") || strings.Contains(p.Chyba, "EOF") {
		t.Fatalf("hláška %q", p.Chyba)
	}
	if n := len(u.pozadavk["/v15a/000.gz"]); n != 1+marne-1 && n != 1+marne {
		t.Fatalf("%d požadavků", n)
	}
	if d := delka(a.cesta(a.s.Ctverce[jmena[0]]) + ".cast"); d != 30_000 {
		t.Fatalf("rozdělaný kus má %d B", d)
	}
}

// Zastavit musí zabrat hned, i když se zrovna čeká na další pokus.
func TestZastavitPriVypadku(t *testing.T) {
	a, _, jmena := trhaniTest(t, 4, 100_000, func(string, int, int) int { return 0 })
	krok = 10 * time.Second
	if err := a.spustStahovani("Celá mapa", jmena); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	a.mu.Lock()
	a.prace.zastav()
	a.mu.Unlock()
	t0 := time.Now()
	if p := dobehni(t, a); !strings.HasPrefix(p.Chyba, "Zastaveno") || time.Since(t0) > time.Second {
		t.Fatalf("%q za %v", p.Chyba, time.Since(t0))
	}
}

// Doma stačí tři spojení. V cizině má každé svůj strop rychlosti, proto jich je osm, a program na to přijde sám během prvního stahování.
func TestPocetSpojeni(t *testing.T) {
	for _, z := range []struct {
		cizina bool
		max    int64
	}{{false, primo}, {true, spojeni}} {
		a, u, jmena := trhaniTest(t, 40, 5_000, func(string, int, int) int { return -1 })
		u.cizina, u.zdrz = z.cizina, 20*time.Millisecond
		if err := a.spustStahovani("Celá mapa", jmena); err != nil {
			t.Fatal(err)
		}
		if p := dobehni(t, a); p.Chyba != "" || len(a.stazeno()) != 40 || a.svet.Load() != z.cizina {
			t.Fatalf("cizina %v: %q, staženo %d", z.cizina, p.Chyba, len(a.stazeno()))
		}
		if m := u.max.Load(); m != z.max {
			t.Errorf("cizina %v: najednou %d spojení, má být %d", z.cizina, m, z.max)
		}
	}
}
