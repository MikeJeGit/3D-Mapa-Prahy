# 3D map of Prague

Prague in 3D, house by house. We are starting with the city centre and adding more parts step by step. Download a neighbourhood, open it in your browser, and from then on it runs from your own computer, even offline. It is free and needs no account.

[Česky](README.md)

![Charles Bridge and Prague Castle](gify/karluv-most-a-hrad.gif)

[Data: sources below](#licence)

## Download

| Computer | File |
|---|---|
| Mac (Apple and Intel) | [**3D-Mapa-Prahy-Mac.zip**](../../releases/latest/download/3D-Mapa-Prahy-Mac.zip) |
| Windows | [**3D-Mapa-Prahy.exe**](../../releases/latest/download/3D-Mapa-Prahy.exe) |
| Windows on ARM | [**3D-Mapa-Prahy-ARM.exe**](../../releases/latest/download/3D-Mapa-Prahy-ARM.exe) |

The Windows version is a trial, you are among the first to try it. If it does not start, [tell us in Issues](../../issues/new?template=nejde-spustit.yml).

**The map comes out in parts.** Available now, 31 km²: Staré Město, Nové Město (partly), Malá Strana, Hradčany, Vinohrady, Bubeneč (partly), Karlín (partly), Holešovice (partly), Smíchov (partly), Střešovice (partly) and 5 more parts of Prague. Coming: Vyšehrad, Podolí, Troja, Radlice, Košíře, Bohnice, Libeň, Michle, Vokovice, Kobylisy and 86 more parts of Prague. The program offers new parts by itself, you do not need to download it again.


The program is a few megabytes, it downloads the parts of the map you pick. The Mac version is signed and checked by Apple. Windows will warn you the first time, because that version is not signed yet. [How to open it](#first-start)

## What is new in version 0.2

- **Find your house.** Click the red street sign in the map and type an address. The map flies there, typos are fine. The search is our own [address autocomplete](https://github.com/MikeJeGit/naseptavac-adres) and runs right on your computer.
- **Download everything with one button.** If you stop it, it picks up where it left off.
- **Errors send themselves.** Once you finish drawing, it goes out. You can add a photo right in the map and take a report back.
- **Windows can be closed now.** With the cross, a second click or Esc.

## Found an error? Draw it

This is why we are letting it out. It takes half a minute:

1. Click **Zakreslit chybu** (Draw an error) in the map.
2. Circle what is wrong and add a sentence, in English is fine.
3. That is all. Once you finish drawing, it sends itself.

It goes straight to us, no account needed. Without internet the report waits and leaves by itself later. You see exactly what is sent beforehand.

![Drawing an error in the map](gify/zakreslit-chybu.gif)

## Where the map stands

As of 31 December 2026. The program also shows the list in the map under What's going on. It is updated with each new version.

### Reported errors

None yet. Find the first one!

### What we know about

- The map starts with the centre of Prague. Some of the errors below are in parts we are still preparing.
- Some demolished buildings still stand in the map, such as CETIN in Žižkov, the Avia halls in Letňany or the sugar factory in Modřany. A few even stand across tram tracks.
- Some buildings finished after 2020 are missing and there is bare ground or a building site instead, such as the Bubny station or the school in Šeberov.
- On a few bridges a wall or railing stands across the road or pavement at the end, and the slopes below are crumpled.
- On the Smíchov side Jirásek Bridge ends in a block above the road and the roadway does not connect to it.
- The railway bridge near Na Slupi is just a frame lying on the line, the tracks run through it and the underpass for the street is missing.
- Some bridges and slip roads on fast roads lie flat on the ground like a slab and the road below is not lower.
- Dual carriageways have gaps in the central reservation and no crash barriers. Under some bridges there is paving instead of a road.
- On Hlávka Bridge and at Těšnov the tram tracks vanish into the road, low walls are broken and patches of grass lie across the roadway.
- On the embankment near Pobřežní street in Karlín the road ends in the grass.
- On Malostranské náměstí the kerbs and islands are torn and the car park paving ends in a jagged edge.
- Greenery, fields and soil meet in hard edges, and the shade jumps at the borders of the kilometre squares.
- In places there is also a long straight dark line along the border of a square, for example in Nové Město and Libuš.
- Courtyards and gardens show patches of soil, grass and paving instead of real paths and greenery, mainly in Malá Strana, near the Castle and in Nové Město.
- The Castle Steps are a smooth surface without steps. Other steps and some retaining walls are missing too.
- The airport has no runways, lines or aircraft yet, only the surface.
- Pedestrian crossings, arrows and stop lines, benches, stop shelters and metro entrances are missing.
- The curved tram tracks at the Vodičkova and Jindřišská junction are missing, and so are some smaller bridges and driveways.
- Large halls and shopping centres are simplified and have blotchy roofs.
- The church near Na Slupi has a badly assembled roof: a chimney on the ridge, sunken dormers and a piece of cornice in mid-air.
- Canopies over petrol stations and some halls are drawn across the driveway.
- Some tree crowns reach into the road.
- Cars and buses sometimes drive through each other instead of waiting.
- Tram loops at the termini are simplified and do not match reality.
- Playgrounds and pitches have no railings and look different from reality. Noise barriers sometimes connect to nothing.
- Moored boats, jetties and pedal boats are missing on the Vltava.
- Beyond the city limits the landscape is only rough and has no buildings.
- Windows, facade colours, lamp types, gardens and people are largely estimated.
- We do not have complete data on traffic signs, we have requested it from the road administrators.
- The map is demanding and a weaker computer may heat up. Saving mode helps.

### What we are waiting for

- **Road and Motorway Directorate.** Freedom of information request for traffic sign data on motorways and class I roads in Prague. Delivered on 31 December 2026. Reply due by 15 January 2027. The authority may extend the deadline by up to 10 days.
- **Technical Road Administration of Prague.** Freedom of information request for an export of traffic signs on Prague streets. Sent to its official data box on 31 December 2026. Reply due by 15 January 2027 at the latest.
- **An aircraft signal receiver.** It is ordered and should arrive on 5 January 2027. We'll set it up in Prague, and the map will then show planes live, right where they are flying.

### What we are working on

- Removing demolished buildings, adding new ones. *(in progress)*
- Trees that reach into the road. *(in progress)*
- More detailed water: streams, ponds, fountains and pools. *(data ready, not in the map yet)*
- Fixed speed cameras. *(data ready, not in the map yet)*
- Smooth crossing between parts of the city. *(done)*
- Saving mode. When the map stands still, it does almost no work. *(done)*

### What comes next

It does not end with the map. We are preparing more projects that will be built on it, so every error you help us fix helps them too.

And if you help us with the map, by finding errors or pointing us to good data, we will reward you for it. Keep your report number, it is how we will know it was you.

## What it looks like

| | |
|---|---|
| ![Sunset over Prague Castle](gify/zapad-slunce-nad-hradem.gif)<br>Sunset over Prague Castle | ![Tram passing the Dancing House](gify/tramvaj-tancici-dum.gif)<br>Tram passing the Dancing House |
| ![The Vltava from evening to night](gify/vltava-den-a-noc.gif)<br>The Vltava from evening to night | ![Old Town Square and Týn Church](gify/staromestske-namesti.gif)<br>Old Town Square and Týn Church |
| ![Flying along the Vltava](gify/let-podel-vltavy.gif)<br>Flying along the Vltava |  |

The animations come straight from the map. Data: © IPR Praha, ČÚZK, ROPID (CC BY 4.0), City of Prague and Overture Maps Foundation.

## What you need

- A Mac or Windows and a browser from recent years. We test in Chrome.
- Decent graphics. A weaker computer starts in saving mode by itself, but we have not measured it on slow laptops yet.
- Disk space for what you download. You see the size first.

The program speaks English when your browser does, and the map itself has an EN button. Only the My reports page and the reporting buttons are in Czech for now.

No powerful computer? There are already two similar maps on the web, just open them in your browser: [tinyprague.com](https://tinyprague.com), the whole city from above, and [tinyprague.cz](https://tinyprague.cz) with live public transport (in Czech). They share a name, but different people make them. We love them both :)

## First start

**Mac:** unzip the file and double-click 3D Mapa Prahy. The first time, your Mac asks whether you want to open it, because it was downloaded from the internet. Click Open.

**Windows:** double-click the downloaded file. If a warning appears, click More info, then Run anyway. A work computer may block it. So far we have only tried it on GitHub's machines. If it does not work, [tell us what happened](../../issues/new?template=nejde-spustit.yml).

## Privacy

The map runs only on your computer and collects nothing about you. We only get an error report or a photo. An error you draw in the map sends itself once you finish drawing. You can take it back and then we delete it too. We do not store your IP address with it.

The data is in `~/Library/Application Support/3D-Mapa-Prahy` on a Mac and in `%LocalAppData%\3D-Mapa-Prahy` on Windows. Delete that folder and the program and everything is gone.

## Licence

The program is open source, the code is in the [program](program/) folder. The map is free but not open source. Please don't sell it or upload it elsewhere, send your friends a link here. Post screenshots and videos of it anywhere you like, YouTube included, just say where the data comes from. Details are in [LICENCE.md](LICENCE.md).

Base data © IPR Praha and ČÚZK, 2026, [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), modified. Addresses in the search: RÚIAN, © ČÚZK, CC BY 4.0. Timetables ROPID, Prague Integrated Transport, CC BY 4.0. Street lamps City of Prague, open data. Restaurants and bars Overture Maps Foundation, [CDLA Permissive 2.0](https://cdla.dev/permissive-2-0/). The data providers have not endorsed the map and are not liable for it.

Ideas and questions go to [Issues](../../issues/new/choose), more in [How to help](CONTRIBUTING.en.md).
