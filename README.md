<img src="gify/ikona.png" width="96" height="96" alt="Ikona 3D mapy Prahy">

# 3D mapa Prahy

Praha ve 3D, dům po domu. Začínáme středem města a další části postupně přidáváme. Stáhneš si čtvrť, otevřeš ji v prohlížeči a pak jede z tvého počítače i bez internetu. Je to zdarma a bez účtu.

[English](README.en.md)

![Karlův most a Pražský hrad](gify/karluv-most-a-hrad.gif)

[Data: zdroje dole](#licence)

## Stáhnout

| Počítač | Soubor |
|---|---|
| Mac (Apple i Intel) | [**3D-Mapa-Prahy-Mac.zip**](../../releases/latest/download/3D-Mapa-Prahy-Mac.zip) |
| Windows | [**3D-Mapa-Prahy.exe**](../../releases/latest/download/3D-Mapa-Prahy.exe) |
| Windows s procesorem ARM | [**3D-Mapa-Prahy-ARM.exe**](../../releases/latest/download/3D-Mapa-Prahy-ARM.exe) |

Windows je zkušební verze, na Windows ji zkoušíš mezi prvními. Když nejde spustit, [napiš nám to do Issues](../../issues/new?template=nejde-spustit.yml).

**Mapa vychází po částech.** Ke stažení je teď 459 km²: Staré Město, Nové Město, Malá Strana, Hradčany, Vinohrady, Bubeneč, Karlín, Vyšehrad, Holešovice, Smíchov a dalších 99 částí Prahy. Připravujeme: Sedlec, Hodkovičky. Nové části ti program nabídne sám, znovu ho stahovat nemusíš.


Program má pár megabajtů, mapu si stáhne sám podle toho, co si vybereš. Program pro Mac je podepsaný a zkontrolovaný Applem. Windows tě napoprvé varuje, tam podepsaný zatím není. [Jak ho pustit](#první-spuštění)

<!-- novinky:start -->
## Novinky

**1. ledna 2027: přes tři čtvrtiny Prahy**

- Ke stažení je 459 km² mapy a 109 částí města. Večer předtím to bylo 335 km².
- Nově třeba Háje, Modřany, Malá Chuchle, Horní Měcholupy, Kamýk, Lhotka a Libuš.
- Začali jsme počítat novou verzi celé mapy.

**31. prosince 2026: spuštění**

- Odpoledne vyšla verze 0.1 se středem města, pro Mac i Windows.
- V noci verze 0.2: najdeš svůj dům podle adresy, stáhneš všechno jedním tlačítkem a zakreslená chyba se pošle sama.
- Požádali jsme správce silnic o data dopravních značek.

[Všechny novinky a obrázky](NOVINKY.md) · [praha.games](https://praha.games/novinky)
<!-- novinky:konec -->

## Co je nového ve verzi 0.3

- **Přejezd mezi čtvrtěmi už mapu nezastaví.** Jedeš plynule dál.
- **Žádné hlášení se neztratí.** Když nakreslíš víc chyb za sebou, odejdou samy, aspoň 5 vteřin po sobě.
- **Máš svůj identifikátor.** Osm číslic najdeš v Moje hlášení. Podle nich poznáme, že jsou hlášení od jednoho člověka. Nikomu je neukazuj.
- **Mapa sama řekne, že má opravy** nebo že vyšla nová verze programu.
- **Najdi svůj dům.** Klikni v mapě na červenou ceduli s názvem ulice a napiš adresu. Mapa tam přeletí, překlepy nevadí. Hledá to náš [našeptávač adres](https://github.com/MikeJeGit/naseptavac-adres) přímo u tebe v počítači.

Co přinesly starší verze, je v [seznamu změn](program/CHANGELOG.md).

## Našel jsi chybu? Zakresli ji

Kvůli tomu to pouštíme ven. Trvá to půl minuty:

1. Klikni v mapě na **Zakreslit chybu**.
2. Zakroužkuj, co nesedí, a připiš větu.
3. To je všechno. Jak dokreslíš, pošle se to samo.

Jde to rovnou k nám, bez účtu. Bez internetu hlášení počká a odejde samo. Co přesně se posílá, uvidíš předem.

![Zakreslení chyby v mapě](gify/zakreslit-chybu.gif)

## Jak na tom mapa je

Stav k 31. 12. 2026. Seznam ukazuje i program přímo v mapě pod tlačítkem Co se děje, doplňuje se s novou verzí.

### Nahlášené chyby

Zatím žádná. Najdi první!

### O čem víme

- Mapa začíná středem Prahy. Některé chyby níž jsou v částech, které teprve připravujeme.
- Některé zbořené domy v mapě pořád stojí, třeba CETIN na Žižkově, haly Avie v Letňanech nebo cukrovar v Modřanech. Výjimečně stojí dům i přes koleje.
- Některé domy postavené po roce 2020 chybí a je tam holá zem nebo staveniště, třeba nádraží Bubny nebo škola v Šeberově.
- Na několika mostech stojí na konci zeď nebo zábradlí přes silnici či chodník a svahy pod nimi jsou zmačkané.
- Jiráskův most končí na smíchovské straně blokem nad silnicí a vozovka na něj nenavazuje.
- Železniční most u ulice Na Slupi je jen rám položený na trati, koleje vedou skrz něj a chybí podjezd pro ulici.
- Některé mosty a nájezdy na rychlostních silnicích leží na zemi jako deska a silnice pod nimi není níž.
- Rozdělené silnice mají místy přerušený střední pás a chybí jim svodidla. Pod některými mosty je místo vozovky dlažba.
- Na Hlávkově mostě a u Těšnova se tramvajové koleje ztrácejí v silnici, zídky jsou přerušené a přes vozovku leží kusy trávníku.
- Na nábřeží u Pobřežní ulice v Karlíně končí silnice v trávníku.
- Na Malostranském náměstí jsou potrhané obrubníky a ostrůvky a dlažba parkoviště končí zubatým okrajem.
- Zeleň, pole a půda na sebe tvrdě narážejí a na hranách kilometrových čtverců skáče odstín.
- Na hranách čtverců je místy i dlouhá rovná tmavá čára, třeba na Novém Městě a v Libuši.
- Dvory a zahrady mají místo skutečných cest a zeleně fleky hlíny, trávy a dlažby, hlavně na Malé Straně, u Hradu a na Novém Městě.
- Zámecké schody jsou hladká plocha bez stupňů. Chybí i další schody a část opěrných zdí.
- Na letišti chybí dráhy, čáry i letadla, je tam jen plocha.
- Chybí přechody pro chodce, šipky a stopčáry, lavičky, přístřešky zastávek a vstupy do metra.
- Na křižovatce Vodičkovy a Jindřišské chybí oblouky tramvajových kolejí. Chybí i část menších mostů a vjezdů.
- Velké haly a obchodní centra jsou zjednodušené a mají flekaté střechy.
- Kostel u ulice Na Slupi má špatně poskládanou střechu: komín na hřebeni, zapadlé vikýře a kus římsy ve vzduchu.
- Přístřešky nad čerpacími stanicemi a některé haly se kreslí přes příjezdovou cestu.
- Koruny některých stromů zasahují do silnice.
- Auta a autobusy někdy projíždějí skrz sebe, místo aby na sebe počkaly.
- Tramvajové smyčky na konečných jsou zjednodušené a neodpovídají skutečnosti.
- Hřiště nemají zábradlí a vypadají jinak než ve skutečnosti. Protihlukové stěny místy na nic nenavazují.
- Na Vltavě chybí kotvící lodě, mola a šlapadla.
- Za hranicí Prahy je krajina jen hrubá a bez domů.
- Okna, barvy fasád, typy lamp, zahrady a lidé jsou z velké části odhad.
- Úplná data o dopravních značkách nemáme, vyžádali jsme si je od správců silnic.
- Mapa je náročná na výkon a slabší počítač se může zahřívat. Pomůže úsporný režim.

### Na co čekáme

- **Ředitelství silnic a dálnic.** Žádost podle zákona 106/1999 Sb. o data dopravních značek na dálnicích a silnicích I. třídy v Praze. Doručeno 31. 12. 2026. Odpověď má přijít do 15. 1. 2027. Úřad může lhůtu prodloužit nejvýš o 10 dní.
- **Technická správa komunikací hl. m. Prahy.** Žádost podle zákona 106/1999 Sb. o výpis dopravních značek na pražských ulicích. Dodáno datovou schránkou 31. 12. 2026. Odpověď má přijít nejpozději 15. 1. 2027.
- **Přijímač signálu letadel.** Už je objednaný a měl by přijít 5. 1. 2027. Umístíme ho v Praze a mapa pak ukáže letadla živě tam, kde zrovna opravdu letí.

<!-- pracuje:start -->
### Na čem teď pracuje náš tým umělé inteligence

- **Kontrola Prahy po čtvercích.** Procházíme město kilometr po kilometru a porovnáváme ho s leteckými snímky.
- **Zbourané a nové domy.** Přes 4 800 zbouraných domů z mapy zmizí a nové přibudou.
- **Auta, která v Česku opravdu jezdí.** Nejprodávanější modely a barvy ve stejném poměru jako v registru vozidel.
- **Vlaky a lodě,** které znáš z Prahy.
- **Kruhové objezdy.** Prověřili jsme všech 157. Na pěti jezdily autobusy v protisměru, to opravujeme.
- **Cyklopruhy** podle městských dat.
- **Lidé.** Hezčí postavy, oblečení podle ročního období a míň davů.
- **Letenský metronom** se rozhýbe.

### Co bude dál

Nová verze celé mapy, aplikace pro iPhone a Mac, letadla živě nad Prahou a dopravní značky.

Mapou to nekončí. Chystáme další projekty, které na ní budou stát, takže každá opravená chyba pomůže i jim.

A kdo nám s mapou pomůže, ať už opravou chyb nebo dobrým zdrojem dat, toho určitě odměníme. Schovej si číslo hlášení, podle něj poznáme, že jsi to byl ty.
<!-- pracuje:konec -->

## Jak to vypadá

| | |
|---|---|
| ![Západ slunce nad Pražským hradem](gify/zapad-slunce-nad-hradem.gif)<br>Západ slunce nad Pražským hradem | ![Tramvaj u Tančícího domu](gify/tramvaj-tancici-dum.gif)<br>Tramvaj u Tančícího domu |
| ![Vltava od podvečera do noci](gify/vltava-den-a-noc.gif)<br>Vltava od podvečera do noci | ![Staroměstské náměstí a Týnský chrám](gify/staromestske-namesti.gif)<br>Staroměstské náměstí a Týnský chrám |
| ![Let podél Vltavy](gify/let-podel-vltavy.gif)<br>Let podél Vltavy |  |

Animace jsou přímo z mapy. Data: © IPR Praha, ČÚZK, ROPID (CC BY 4.0), Hlavní město Praha a Overture Maps Foundation.

## Co potřebuješ

- Mac nebo Windows a prohlížeč z posledních let. My to zkoušíme v Chromu. V Opeře může mapa zamrznout, program ji proto otevře v Chromu, Edge nebo Safari, když je máš.
- Slušnou grafiku. Slabší počítač začne sám v úsporném režimu, na slabých noteboocích jsme ho ale ještě neměřili.
- Místo na disku podle toho, co si stáhneš. Velikost vidíš předem.

Nemáš výkonný komp? Na webu už jsou dvě podobné mapy, stačí je otevřít v prohlížeči: [tinyprague.cz](https://tinyprague.cz) s živou MHD a [tinyprague.com](https://tinyprague.com), celá Praha shora. Jmenují se stejně, ale každou dělá někdo jiný. Máme je rádi obě :)

## První spuštění

**Mac:** rozbal zip a poklepej na 3D Mapa Prahy. Mac se napoprvé zeptá, jestli ho chceš otevřít, protože je stažený z internetu. Klikni na Otevřít.

**Windows:** poklepej na stažený soubor. Když se ukáže varování, klikni na Další informace a pak Přesto spustit. Firemní počítač to může zakázat. Program jsme zatím zkoušeli jen na strojích GitHubu. Když nepůjde, [napiš nám, co se stalo](../../issues/new?template=nejde-spustit.yml).

## Soukromí

Mapa běží jen u tebe v počítači. K nám se dostane jen nahlášená chyba nebo fotka a s ní tvůj identifikátor: osm náhodných číslic a jejich otisk. Jméno ani mail v něm nejsou. Chyba, kterou v mapě zakreslíš, se pošle sama, jak dokreslíš. Jde vzít zpět a pak ji smažeme i u nás. IP adresu k tomu neukládáme.

Data leží na Macu v `~/Library/Application Support/3D-Mapa-Prahy`, ve Windows v `%LocalAppData%\3D-Mapa-Prahy`. Smaž tu složku i program a je pryč všechno.

## Licence

Program je open source, zdroják najdeš ve složce [program](program/). Mapa je zdarma, ale open source není. Neprodávej ji prosím a nenahrávej jinam, kámošům pošli odkaz sem. Screenshoty a videa z ní dávej klidně kamkoli, třeba na YouTube, jen připiš, odkud jsou data. Podrobnosti najdeš v [LICENCE.md](LICENCE.md).

Datový podklad © IPR Praha a ČÚZK, 2026, [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/deed.cs), upraveno. Adresy v hledání: RÚIAN, © ČÚZK, CC BY 4.0. Jízdní řády ROPID, Pražská integrovaná doprava, CC BY 4.0. Lampy Hlavní město Praha, otevřená data. Podniky Overture Maps Foundation, [CDLA Permissive 2.0](https://cdla.dev/permissive-2-0/). Poskytovatelé dat mapu neschválili ani za ni neručí.

Nápady a dotazy patří do [Issues](../../issues/new/choose), víc je v [Jak pomoct](CONTRIBUTING.md).
