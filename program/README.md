# Program

[English below](#english)

Malý server v Go. Stáhne části mapy, zkontroluje jejich podpis a ukáže je v prohlížeči. Poslouchá jen na tvém počítači. Žádné cizí knihovny nepotřebuje, stačí [Go](https://go.dev/dl/) 1.27 nebo novější.

**Zkusit:** v této složce napiš `go run .` a otevře se prohlížeč.

**Mac:** `./sestav.sh` udělá na Macu aplikaci pro Apple i Intel a oba programy pro Windows. Najdeš je ve složce `hotovo`.

**Windows:** `go build -ldflags "-H windowsgui" -o 3D-Mapa-Prahy.exe .`

**Testy:** `go test ./...`

Mapa v této složce není, stáhne si ji program sám. Má [vlastní podmínky](../LICENCE.md). Kód je pod licencí [MIT](LICENSE).

Co je kde: `main.go` server a stránky, `stahovani.go` stahování, `seznam.go` kontrola podpisu, `adresy.go` hledání domů, `kresba.go` a `hlaseni.go` hlášení chyb, `identifikator.go` osm číslic v Moje hlášení, `web/` stránky a ovládání v mapě.

## English

A small server written in Go. It downloads parts of the map, checks their signature and shows them in your browser. It only listens on your own computer. No third-party libraries, you just need [Go](https://go.dev/dl/) 1.27 or newer.

**Try it:** run `go run .` in this folder and your browser opens.

**Mac:** `./sestav.sh` on a Mac builds the app for Apple and Intel plus both Windows programs into the `hotovo` folder.

**Windows:** `go build -ldflags "-H windowsgui" -o 3D-Mapa-Prahy.exe .`

**Tests:** `go test ./...`

The map is not in this folder, the program downloads it. It has [its own terms](../LICENCE.md). The code is under the [MIT](LICENSE) licence. Comments are in Czech.
