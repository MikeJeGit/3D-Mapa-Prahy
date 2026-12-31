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

**Mapa vychází po částech.** Ke stažení je teď 12 km²: Staré Město, Nové Město (část), Malá Strana, Hradčany, Vinohrady (část), Karlín (část), Smíchov (část), Žižkov (část). Připravujeme: Bubeneč, Vyšehrad, Holešovice, Střešovice, Nusle, Vršovice, Dejvice, Podolí, Troja, Radlice a dalších 93 částí Prahy. Nové části ti program nabídne sám, znovu ho stahovat nemusíš.


Program má pár megabajtů, mapu si stáhne sám podle toho, co si vybereš. Napoprvé tě před ním počítač varuje, protože není podepsaný. [Jak ho pustit](#první-spuštění)

## Našel jsi chybu? Zakresli ji

Kvůli tomu to pouštíme ven. Trvá to půl minuty:

1. Klikni v mapě na **Zakreslit chybu**.
2. Zakroužkuj, co nesedí, a připiš větu.
3. Klikni na **Odeslat**.

Jde to rovnou k nám, bez účtu. Bez internetu hlášení počká a odejde samo. Co přesně se posílá, uvidíš předem.

![Zakreslení chyby v mapě](gify/zakreslit-chybu.gif)

## Jak na tom mapa je

Stav k 31. 12. 2026. Stejný seznam ukazuje program přímo v mapě pod tlačítkem Co se děje.

### Nahlášené chyby

Zatím žádná, najdi první. Neznamená to, že je mapa bez chyb.

### O čem víme

- Mapa začíná středem Prahy. Některé chyby níž jsou v částech, které teprve připravujeme.
- Některé zbořené domy v mapě pořád stojí, třeba CETIN na Žižkově, haly Avie v Letňanech nebo cukrovar v Modřanech. Výjimečně stojí dům i přes koleje.
- Některé domy postavené po roce 2020 chybí a je tam holá zem nebo staveniště, třeba nádraží Bubny nebo škola v Šeberově.
- Na několika mostech stojí na konci zeď nebo zábradlí přes silnici či chodník a svahy pod nimi jsou zmačkané.
- Rozdělené silnice mají místy přerušený střední pás a chybí jim svodidla. Pod některými mosty je místo vozovky dlažba.
- Zeleň, pole a půda na sebe tvrdě narážejí a na hranách kilometrových čtverců skáče odstín.
- Na letišti chybí dráhy, čáry i letadla, je tam jen plocha.
- Chybí přechody pro chodce, šipky a stopčáry, lavičky, přístřešky zastávek a vstupy do metra.
- Na křižovatce Vodičkovy a Jindřišské chybí oblouky tramvajových kolejí. Chybí i část menších mostů a vjezdů.
- Velké haly a obchodní centra jsou zjednodušené a mají flekaté střechy.
- Přístřešky nad čerpacími stanicemi se místy kreslí jako plná hala přes příjezd.
- Koruny některých stromů zasahují do silnice.
- Za hranicí Prahy je krajina jen hrubá a bez domů.
- Okna, barvy fasád, typy lamp, zahrady a lidé jsou z velké části odhad.
- Úplná data o dopravních značkách nemáme, vyžádali jsme si je od správců silnic.
- Mapa je náročná na výkon a slabší počítač se může zahřívat. Pomůže úsporný režim.

### Na co čekáme

- **Ředitelství silnic a dálnic.** Žádost podle zákona 106/1999 Sb. o data dopravních značek na dálnicích a silnicích I. třídy v Praze. Doručeno 31. 12. 2026. Odpověď má přijít do 15. 1. 2027. Úřad může lhůtu prodloužit nejvýš o 10 dní.
- **Technická správa komunikací hl. m. Prahy.** Žádost podle zákona 106/1999 Sb. o výpis dopravních značek na pražských ulicích. Dodáno datovou schránkou 31. 12. 2026. Odpověď čekáme nejdřív 15. 1. 2027.
- **Přijímač signálu letadel.** Už je objednaný a měl by přijít 5. 1. 2027. Umístíme ho v Praze a mapa pak ukáže letadla živě tam, kde zrovna opravdu letí.

### Na čem děláme

- Zbořené domy pryč, nové domy přidat. *(děláme na tom)*
- Stromy, které zasahují do silnice. *(děláme na tom)*
- Podrobnější voda: potoky, rybníky, fontány a bazény. *(data máme, v mapě ještě není)*
- Stálé radary na měření rychlosti. *(data máme, v mapě ještě není)*
- Plynulý přejezd mezi částmi města. *(hotové)*
- Úsporný režim. Když se mapou nehýbe, skoro nic nepočítá. *(hotové)*

### Co bude dál

Mapou to nekončí. Chystáme další projekty, které na ní budou stát, takže každá opravená chyba pomůže i jim.

A kdo nám s mapou pomůže, ať už opravou chyb nebo dobrým zdrojem dat, toho určitě odměníme. Schovej si číslo hlášení, podle něj poznáme, že jsi to byl ty.

## Jak to vypadá

| | |
|---|---|
| ![Západ slunce nad Pražským hradem](gify/zapad-slunce-nad-hradem.gif)<br>Západ slunce nad Pražským hradem | ![Tramvaj u Tančícího domu](gify/tramvaj-tancici-dum.gif)<br>Tramvaj u Tančícího domu |
| ![Vltava od podvečera do noci](gify/vltava-den-a-noc.gif)<br>Vltava od podvečera do noci | ![Staroměstské náměstí a Týnský chrám](gify/staromestske-namesti.gif)<br>Staroměstské náměstí a Týnský chrám |
| ![Let podél Vltavy](gify/let-podel-vltavy.gif)<br>Let podél Vltavy |  |

Animace jsou přímo z mapy. Data: © IPR Praha, ČÚZK, ROPID (CC BY 4.0), Hlavní město Praha a Overture Maps Foundation.

## Co potřebuješ

- Mac nebo Windows a prohlížeč z posledních let. My to zkoušíme v Chromu.
- Slušnou grafiku. Slabší počítač začne sám v úsporném režimu, na slabých noteboocích jsme ho ale ještě neměřili.
- Místo na disku podle toho, co si stáhneš. Velikost vidíš předem.

Nemáš výkonný komp? Na webu už jsou dvě podobné mapy, stačí je otevřít v prohlížeči: [tinyprague.cz](https://tinyprague.cz) s živou MHD a [tinyprague.com](https://tinyprague.com), celá Praha shora. Jmenují se stejně, ale každou dělá někdo jiný. Máme je rádi obě :)

## První spuštění

**Mac:** rozbal zip a poklepej na 3D Mapa Prahy. Mac ho napoprvé odmítne. Otevři Nastavení systému, Soukromí a zabezpečení, sjeď dolů a klikni na Přesto otevřít. Stačí to jednou.

**Windows:** poklepej na stažený soubor. Když se ukáže varování, klikni na Další informace a pak Přesto spustit. Firemní počítač to může zakázat. Program jsme zatím zkoušeli jen na strojích GitHubu. Když nepůjde, [napiš nám, co se stalo](../../issues/new?template=nejde-spustit.yml).

## Soukromí

Mapa běží jen u tebe v počítači a nic o tobě nesbírá. K nám se dostane jen to, co sám odešleš, tedy nahlášená chyba nebo fotka. IP adresu k tomu neukládáme.

Data leží na Macu v `~/Library/Application Support/3D-Mapa-Prahy`, ve Windows v `%LocalAppData%\3D-Mapa-Prahy`. Smaž tu složku i program a je pryč všechno.

## Licence

Mapu máš zdarma. Jen ji prosím neprodávej a nenahrávej jinam, kámošům pošli odkaz sem. Screenshoty a videa z ní dávej klidně kamkoli, třeba na YouTube, jen připiš, odkud jsou data. Podrobnosti najdeš v [LICENCE.md](LICENCE.md).

Datový podklad © IPR Praha a ČÚZK, 2026, [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/deed.cs), upraveno. Jízdní řády ROPID, Pražská integrovaná doprava, CC BY 4.0. Lampy Hlavní město Praha, otevřená data. Podniky Overture Maps Foundation, [CDLA Permissive 2.0](https://cdla.dev/permissive-2-0/). Poskytovatelé dat mapu neschválili ani za ni neručí.

Nápady a dotazy patří do [Issues](../../issues/new/choose), víc je v [Jak pomoct](CONTRIBUTING.md).
