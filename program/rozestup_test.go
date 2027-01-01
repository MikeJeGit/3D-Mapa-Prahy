package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// Místní příjem, který si pamatuje, kdy co přišlo.
type prijemTest struct {
	mu  sync.Mutex
	kdy []time.Time
	id  []string
}

func (p *prijemTest) prislo() ([]time.Time, []string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]time.Time{}, p.kdy...), append([]string{}, p.id...)
}

func rozestupTest(t *testing.T) (*Appka, *prijemTest, func(id string)) {
	t.Helper()
	p := &prijemTest{}
	s := httptest.NewServer(http.HandlerFunc(func(o http.ResponseWriter, q *http.Request) {
		b, _ := io.ReadAll(q.Body)
		var d struct{ Id string }
		json.Unmarshal(b[:bytes.IndexByte(b, '\n')], &d)
		if strings.HasSuffix(q.URL.Path, "/hlaseni") {
			p.mu.Lock()
			p.kdy, p.id = append(p.kdy, time.Now()), append(p.id, d.Id)
			p.mu.Unlock()
		}
		o.WriteHeader(201)
		io.WriteString(o, `{"cislo":"H-261231-ABCDEFGHJK"}`)
	}))
	stara, staryKrok := adresaPrijmu, krok
	adresaPrijmu, krok = s.URL, 40*time.Millisecond
	t.Cleanup(func() { s.Close(); adresaPrijmu, krok = stara, staryKrok })
	a := &Appka{slozka: t.TempDir(), naCase: map[string]time.Time{}, poslano: map[string]time.Time{}, budik: make(chan struct{}, 1), konec: make(chan struct{})}
	os.MkdirAll(a.slozka+"/hlaseni", 0o700)
	var v bytes.Buffer
	jpeg.Encode(&v, image.NewGray(image.Rect(0, 0, 8, 8)), nil)
	o := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(v.Bytes())
	return a, p, func(id string) {
		b, _ := json.Marshal(map[string]any{"id": id, "text": "zkouška", "znacky": []int{}, "obrazek": o, "cisty": o})
		f := a.cestaHlaseni(id)
		zapis(f+".verze", []byte("1"))
		zapis(f, b)
	}
}

func rozestupy(t *testing.T, k []time.Time) {
	t.Helper()
	for i := 1; i < len(k); i++ {
		if d := k[i].Sub(k[i-1]); d < meziNovymi*krok {
			t.Errorf("mezi %d. a %d. hlášením jen %v, má být aspoň %v", i, i+1, d, meziNovymi*krok)
		}
	}
}

// Čtyři hlášení najednou: žádné se neztratí, odejdou po jednom ve správném pořadí a s rozestupem.
func TestRozestupHlaseni(t *testing.T) {
	a, p, uloz := rozestupTest(t)
	ids := []string{"aaaaaaaa1", "aaaaaaaa2", "aaaaaaaa3", "aaaaaaaa4"}
	for _, i := range ids {
		uloz(i)
	}
	h := make(chan struct{})
	go func() { a.dorucuj(); close(h) }()
	defer func() { close(a.konec); <-h }()
	for t0 := time.Now(); len(a.fronta()) > 0 && time.Since(t0) < 5*time.Second; {
		time.Sleep(5 * time.Millisecond)
	}
	k, i := p.prislo()
	if strings.Join(i, ",") != strings.Join(ids, ",") {
		t.Fatal("přišlo", i)
	}
	rozestupy(t, k)
}

// Odpočet na tlačítku: první jde hned, další čekají po pěti vteřinách. Vzaté zpět ani odeslané nečeká.
func TestOdpocet(t *testing.T) {
	a, p, uloz := rozestupTest(t)
	krok = time.Second
	for _, i := range []string{"aaaaaaaa1", "aaaaaaaa2", "aaaaaaaa3"} {
		uloz(i)
	}
	f := a.cestaHlaseni
	if n := a.odpocet(f("aaaaaaaa1")); n != 0 {
		t.Fatal("první má jít hned", n)
	}
	a.doruc(true)
	if _, i := p.prislo(); len(i) != 1 {
		t.Fatal("napoprvé má odejít jen jedno", i)
	}
	if x, y, z := a.odpocet(f("aaaaaaaa1")), a.odpocet(f("aaaaaaaa2")), a.odpocet(f("aaaaaaaa3")); x != 0 || y != 5 || z != 10 {
		t.Fatal(x, y, z)
	}
	if _, err := a.dorovnej(f("aaaaaaaa2")); !errors.As(err, &brzy{}) || jeSoubor(f("aaaaaaaa2")+".zkuseno") || !jeSoubor(f("aaaaaaaa2")) {
		t.Fatal("má počkat na disku", err)
	}
	zapis(f("aaaaaaaa2")+".zpet", nil)
	if y, z := a.odpocet(f("aaaaaaaa2")), a.odpocet(f("aaaaaaaa3")); y != 0 || z != 5 {
		t.Fatal(y, z)
	}
	if b := (&Appka{slozka: a.slozka}).posledniNove(); time.Since(b) > 3*time.Second {
		t.Fatal("rozestup se po novém spuštění zapomněl", b)
	}
}

// Při zavírání programu odejde i to, co čeká na svých pět vteřin.
func TestRozlucSRozestupem(t *testing.T) {
	a, p, uloz := rozestupTest(t)
	uloz("aaaaaaaa1")
	uloz("aaaaaaaa2")
	a.rozluc()
	k, _ := p.prislo()
	if len(k) != 2 || len(a.fronta()) != 0 {
		t.Fatal(len(k), a.fronta())
	}
	rozestupy(t, k)
}
