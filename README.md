# Foodr

[![prüfen](https://github.com/Dschonas04/foodr/actions/workflows/pruefen.yml/badge.svg)](https://github.com/Dschonas04/foodr/actions/workflows/pruefen.yml)
[![Release](https://img.shields.io/github/v/release/Dschonas04/foodr?label=Version)](https://github.com/Dschonas04/foodr/releases/latest)
[![Go 1.27](https://img.shields.io/badge/Go-1.27-00ADD8)](https://go.dev)
[![PostgreSQL 16](https://img.shields.io/badge/PostgreSQL-16-4169E1)](https://www.postgresql.org)
[![Lizenz: MIT](https://img.shields.io/badge/Lizenz-MIT-blue.svg)](LICENSE)

<img src="docs/logo.svg" alt="" width="96" align="right">

Essensplaner mit Lebensmitteldatenbank für den eigenen Haushalt, als
Webanwendung. Rezepte wandern in einen Pool, ein lokales Sprachmodell (llama-server, Ollama oder ein anderer Server mit OpenAI-Schnittstelle)
wählt daraus die Woche aus, Foodr rechnet Einkaufsliste und Nährwerte. Nichts
davon verlässt das eigene Netz.

![Foodr in zwanzig Sekunden: der Wochenplan, ein Rezept mit Nährwerten, die Einkaufsliste und die Suche in der Lebensmitteldatenbank](docs/bilder/rundgang.gif)

*Zwanzig Sekunden: Wochenplan ansehen, ein Rezept öffnen, auf der
Einkaufsliste abhaken und in 7.140 Lebensmitteln nach Kürbis suchen.*

| Die Woche | Ein Rezept | Der Einkauf |
| --- | --- | --- |
| ![Wochenplan mit sieben Gerichten, Kost, Dauer und Kalorien je Portion](docs/bilder/woche.png) | ![Rezept mit Zutaten, Zuordnung zu Lebensmitteln und Nährwerten je Portion](docs/bilder/rezept.png) | ![Einkaufsliste nach Regalen sortiert](docs/bilder/einkauf.png) |
| Das Modell wählt aus dem Pool und sagt, warum. | Jede Zutat einem Lebensmittel zugeordnet, Nährwerte je Portion. | Hochgerechnet, zusammengefasst, nach Regal sortiert. |

| Lebensmitteldatenbank |
| --- |
| ![Suche in Grundlebensmitteln und Markenprodukten mit Kalorien und Makroverteilung](docs/bilder/lebensmittel.png) |
| BLS 4.0 mit 138 Nährstoffen und Millionen Markenprodukte, durchsuchbar nach Name, Marke oder Barcode. |

* **Wochenplan**: vom Modell gewählt, einzelne Tage tauschen oder selbst
  belegen, abhaken, was gekocht wurde.
* **Einkaufsliste**: auf die Personenzahl hochgerechnet, zusammengefasst,
  nach Regal sortiert, ohne das, was im Vorrat steht.
* **Rezepte**: einfügen und vom Modell einlesen lassen (Text oder Adresse)
  oder selbst tippen.
* **Lebensmitteldatenbank in PostgreSQL**: 7.140 Grundlebensmittel mit 138
  Nährstoffen je 100 g aus dem Bundeslebensmittelschlüssel (BLS 4.0) und
  mehrere Millionen Markenprodukte aus Open Food Facts mit Marke, Barcode,
  Nutri-Score, NOVA-Gruppe, Zutaten und Allergenen. Suche nach Name, Marke
  oder Barcode, Filter nach Herkunft und Gruppe, dazu eigene Lebensmittel.
* **Nährwerte**: je Portion für jedes Rezept und jeden Tag im Plan. Zutaten
  werden von selbst einem Lebensmittel zugeordnet; was falsch getroffen ist,
  legt man einmal von Hand fest.

## Starten

```bash
cp .env.beispiel .env            # Adresse des Sprachmodell-Servers und Modell eintragen
docker compose up -d --build
```

Danach läuft die Oberfläche auf `http://localhost:8300`. Ohne erreichbares
Sprachmodell funktioniert alles außer dem Einlesen von Rezepten; der Wochenplan
entsteht dann aus der eigenen Bewertung (siehe unten).

Zwölf Beispielrezepte liegen in [`beispiele/rezepte.json`](beispiele/rezepte.json):

```bash
python3 -c 'import json; [print(json.dumps(r)) for r in json.load(open("beispiele/rezepte.json"))]' |
  while read -r r; do curl -s -X POST -H 'Content-Type: application/json' -d "$r" localhost:8300/api/rezepte >/dev/null; done
```

## Einstellungen

| Variable | Vorgabe | Wozu |
|----------|---------|------|
| `FOODR_DB` | `postgres://foodr:foodr@db:5432/foodr?sslmode=disable` | Datenbank |
| `KI_ADRESSE` | `http://localhost:8080` (im Verbund `host.docker.internal`) | Sprachmodell-Server mit OpenAI-Schnittstelle (`/v1`), etwa llama-server, Ollama oder vLLM; Adresse ohne `/v1` |
| `KI_MODELL` | `qwen2.5-7b-instruct` | Modellname, wie ihn der Server unter `/v1/models` nennt |
| `FOODR_AUTOPLAN` | `an` | sonntägliche Planung |
| `FOODR_AUTOPLAN_STUNDE` | `17` | ab wann sonntags |
| `FOODR_KENNWORT` | leer | gesetzt: Anmeldung in der Oberfläche, Schnittstelle braucht Kopfzeile `X-Foodr` |
| `FOODR_OFF` | `an` | Markenprodukte aus Open Food Facts einlesen und monatlich auffrischen |
| `FOODR_OFF_ADRESSE` | Export von static.openfoodfacts.org | eigene Kopie des Exports |
| `FOODR_SSO_DATEI` | `./einstellungen/sso.json` | wo die SSO-Einstellung liegt |
| `FOODR_SSO_AUS` | leer | `1` schaltet SSO im Notfall ab |
| `FOODR_PORT` | `8300` | Port am Wirt (nur im Verbund) |
| `PORT` | `8300` | Port des Dienstes |

Ohne Kennwort ist Foodr offen für alle, die die Adresse erreichen, gedacht
für das eigene Netz. Wer es von außen erreichbar macht, setzt ein Kennwort
und stellt TLS davor.

**Anmeldung per SSO:** Unter *Mehr → Anmeldung (SSO)* lässt sich ein
OpenID-Connect-Anbieter wie Keycloak eintragen: Aussteller-URL, Client-ID,
Client-Geheimnis und auf Wunsch die erlaubten Konten. Beim Anbieter wird
`https://<foodr>/sso/zurueck` als Weiterleitung eingetragen. Ist SSO an,
kommt nur noch herein, wer sich dort anmeldet; Skripte mit `X-Foodr` gehen
weiter. Wer sich ausgesperrt hat, startet mit `FOODR_SSO_AUS=1`.

**Zur Modellwahl:** ein 7B-Modell, das vollständig in den Grafikspeicher
passt, antwortet in Sekunden. Ein größeres Modell, das nicht hineinpasst,
rechnet auf der CPU, braucht Minuten und liefert eher schlechtere Antworten.

## Wie geplant wird

Das Modell entscheidet, aber nur innerhalb dessen, was der Dienst erlaubt: es
bekommt die bestbewerteten 70 Rezepte mit Kostform, Aufwand, Dauer und dem
Datum des letzten Males auf dem Tisch, und muss Nummern daraus zurückgeben.
Antworten, die einen Tag doppelt belegen, eine unbekannte Nummer nennen oder
ein Datum erfinden, fliegen heraus; bleibt danach ein Tag offen, fragt der
Dienst ein zweites Mal nach. Was dann noch fehlt, füllt die eigene Bewertung:

* je länger nicht gekocht, desto besser (bis 120 Tage),
* was in den letzten sechs Wochen schon auf einem Plan stand, rutscht nach
  hinten,
* Bewertung des Rezepts, passende Jahreszeit, ein Schuss Zufall,
* montags bis freitags Abzug für alles über 45 Minuten, am Wochenende Zuschlag
  für Aufwendiges.

Sonntags ab 17 Uhr plant der Dienst die kommende Woche von selbst, mit den
Einstellungen des letzten Laufs: es sei denn, es steht schon ein Plan.

## Lebensmitteldatenbank

| Tabelle | Inhalt | Herkunft |
|---------|--------|----------|
| `lebensmittel` | BLS 4.0 und eigene Lebensmittel | BLS ist eingebettet und wird beim ersten Start eingelesen |
| `produkte` | Markenprodukte | Open-Food-Facts-Export, beim ersten Start und danach alle 30 Tage |
| `alle_lebensmittel` | Sicht über beide |: |
| `naehrstoffe` | 138 Nährstoffe mit Einheit und Gruppe | BLS |

Der Open-Food-Facts-Export ist rund 1,5 GB groß und hat gut vier Millionen
Zeilen. Übernommen wird, was einen Namen und plausible Nährwerte hat. Der
Import liest im Fluss, schreibt in eine neue Tabelle, baut danach die
Indizes (Trigramme für die Suche) und tauscht erst dann die Tabellen; die
Suche läuft solange mit dem alten Stand. Er dauert je nach Rechner eine
halbe bis eine Stunde und braucht einige GB Platten­platz. Mit
`FOODR_OFF=aus` bleibt es beim BLS; von Hand anstoßen lässt er sich unter
„Mehr“ oder mit `POST /api/lebensmittel/import`.

## Wie die Nährwerte entstehen

1. **Zuordnung.** Jede Zutat wird einem Lebensmittel zugeordnet: zuerst über
   eine Liste gängiger Zutaten („Ei“ → Hühnerei roh, „Karotte“ → Karotte/Möhre
   roh), dann über die Suche mit dem ganzen Namen, mit dem letzten Wort
   („geriebener Käse“ → Käse) und ohne Mehrzahlendung. Rohe Grundlebensmittel
   gehen vor Fertiggerichten. Eine Zuordnung von Hand gilt für alle Rezepte
   mit dieser Zutat; „nicht mitrechnen“ nimmt eine Zutat ganz heraus.
2. **Menge in Gramm.** g, kg, ml und l direkt (1 ml ≈ 1 g); EL 15 g, TL 5 g,
   Prise 0,4 g, Zehe 4 g, Bund 30 g, Dose 400 g, Packung 250 g; „Stück“ nach
   einer Tabelle üblicher Gewichte (Ei 60 g, Zwiebel 100 g …) oder dem
   Stückgewicht eines eigenen Lebensmittels bzw. einer Zuordnung.
3. **Rechnen.** Werte je 100 g mal Gramm, aufsummiert und durch die
   Portionen geteilt. Zutaten ohne Zuordnung oder ohne umrechenbare Menge
   zählen nicht mit; die Rezeptansicht zeigt, welche das sind.

Das sind Schätzungen für den Alltag, keine Ernährungsberatung.

## Schnittstelle

| Weg | Zweck |
|-----|-------|
| `GET /api/status` | Modell, Erreichbarkeit, Anzahl Rezepte und Lebensmittel |
| `POST /api/anmelden` | `{kennwort}` → Sitzungskeks |
| `GET/POST /api/rezepte`, `GET/PUT/DELETE /api/rezepte/{id}` | Pool |
| `POST /api/rezepte/einlesen` | Freitext oder Adresse → Rezept (ungespeichert) |
| `POST /api/rezepte/erfinden` | `{wunsch, tag_id, woche}` → das Modell erfindet ein Rezept, legt es in den Pool und mit `tag_id` gleich in den Plan |
| `POST /api/chat` | `{verlauf: [{role, content}]}` → `{antwort, geaendert, schritte}`; der Assistent nutzt Werkzeuge (Plan, Rezepte, Tage belegen/tauschen/erfinden, Einkauf, Vorrat, Nährwerte, Woche planen) |
| `GET /api/rezepte/{id}/naehrwerte` | Nährwerte gesamt und je Portion, je Zutat mit Zuordnung |
| `GET /api/plan?woche=YYYY-MM-DD` | Plan einer Woche (Montag) |
| `POST /api/plan/erzeugen` | `{woche, personen, tage, wuensche, nur_kost, ausschluss}` |
| `PUT /api/plan/tag/{id}` | `{rezept_id, hinweis, woche}` einen Tag selbst belegen |
| `POST /api/plan/tag/{id}/tauschen` | einen Tag neu würfeln |
| `POST /api/plan/tag/{id}/gekocht` | abhaken, merkt sich das Datum am Rezept |
| `GET /api/plan/{id}/naehrwerte` | je Tag eine Portion, dazu der Schnitt |
| `GET /api/plan/{id}/einkauf`, `…/einkauf.txt` | Einkaufsliste, auch als Text |
| `POST /api/plan/{id}/einkauf` | `{name, menge}` ergänzen |
| `PATCH /api/einkauf/{id}`, `DELETE /api/einkauf/{id}` | abhaken, entfernen |
| `GET/POST /api/vorrat`, `DELETE /api/vorrat/{name}` | was immer im Haus ist |
| `GET/PUT /api/regeln` | gemerkte Planungseinstellungen |
| `GET /api/lebensmittel?q=&quelle=&gruppe=&dach=1&ordnen=&grenze=&ab=` | Suche nach Name, Marke oder Barcode; `quelle` bls/off/eigen, `ordnen` kcal/kcal_ab/eiweiss/name |
| `GET /api/lebensmittel/kategorien` | Hauptgruppen |
| `GET /api/lebensmittel/quellen` | Bestand je Quelle, Stand des Imports |
| `POST /api/lebensmittel/import` | Open Food Facts neu einlesen |
| `GET /api/rezepte/naehrwerte` | je Rezept die Werte einer Portion |
| `GET /api/lebensmittel/{id}` | alle Nährstoffe, nach Gruppen |
| `POST /api/lebensmittel`, `PUT/DELETE /api/lebensmittel/eigen-{n}` | eigene Lebensmittel `{name, marke, gruppe, stueck_g, werte: {CODE: Wert}}` |
| `GET /api/naehrstoffe` | die 138 Nährstoffe mit Code, Einheit und Gruppe |
| `GET/PUT /api/zuordnung`, `DELETE /api/zuordnung/{zutat}` | Zuordnungen von Hand `{zutat, lebensmittel, stueck_g}` |

## Küchenansicht und Home Assistant

`/kueche.html` ist Foodr kompakt: Woche mit sofortigem Tauschen oder Neu-Erfinden
eines Tages, Rezeptsuche, Planen, Chat mit dem Modell und Einkaufsliste. Gedacht
zum Einbetten, etwa als Webseiten-Dashboard in Home Assistant.

Eine Anmeldeseite lässt sich nicht einbetten, und eingebettet blockieren
Browser oft Kekse. Mit gesetztem `FOODR_KENNWORT` öffnet `/kueche?k=SCHLÜSSEL`
die Ansicht; die Seite schickt den Schlüssel dann als Kopfzeile
`X-Foodr-Kueche`, und er öffnet nur die Wege der Ansicht (Plan, Rezepte lesen,
Erfinden, Chat, Einkauf), nie Einstellungen oder SSO. Ein neues Kennwort macht
ihn ungültig. Der Schlüssel ist HMAC-SHA256 des Kennworts über `foodr-kueche`,
als Hex:

```sh
printf foodr-kueche | openssl dgst -sha256 -hmac "$FOODR_KENNWORT" -r | cut -d' ' -f1
```

Sensoren in Home Assistant lesen `GET /api/plan` mit der Kopfzeile `X-Foodr`.

## Entwickeln

```bash
docker run -d --name foodr-test -e POSTGRES_USER=foodr -e POSTGRES_PASSWORD=foodr \
  -e POSTGRES_DB=foodr_test -p 127.0.0.1:55432:5432 postgres:16-alpine
FOODR_TEST_DB='postgres://foodr:foodr@127.0.0.1:55432/foodr_test?sslmode=disable' go test ./...
go build -o foodr .    # Dienst; braucht PostgreSQL unter FOODR_DB
```

Ohne `FOODR_TEST_DB` laufen nur die Tests, die keine Datenbank brauchen.

Die Lebensmitteldaten liegen aufbereitet in `daten/` und sind in das
Programm eingebettet. `werkzeug/bls_umwandeln.py` erzeugt sie aus den
Excel-Dateien des BLS neu (ohne weitere Python-Pakete).

## Fertige Images

Zu jedem Release liegen Images für amd64 und arm64 auf GitHub Packages und
auf Docker Hub (`docker.io/dschohnas/…`, gleiche Namen und Tags):

- `ghcr.io/dschonas04/foodr`

Tags: `latest`, die Version (`1.2.3`) sowie `1.2` und `1`. In `docker-compose.yml` genügt `image: ghcr.io/dschonas04/foodr:1` statt `build: .`.

## Lizenz und Quellen

Der Code steht unter der [MIT-Lizenz](LICENSE).

Die Nährwertdaten stammen aus dem Bundeslebensmittelschlüssel:
**Max Rubner-Institut (2025): Bundeslebensmittelschlüssel (BLS), Version 4.0:
Deutsche Nährstoffdatenbank. Karlsruhe. DOI:
[10.25826/Data20251217-134202-0](https://doi.org/10.25826/Data20251217-134202-0)**,
veröffentlicht unter [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
Foodr enthält die Werte unverändert bis auf das Format: Zahlen auf vier
signifikante Stellen gekürzt, Angaben unter der Nachweis- oder
Bestimmungsgrenze als „Spuren“ zusammengefasst, nicht bestimmte Werte leer.
Siehe [NOTICE](NOTICE).

Die Markenprodukte stammen aus **[Open Food Facts](https://world.openfoodfacts.org)**
und stehen unter der [Open Database License (ODbL)](https://opendatacommons.org/licenses/odbl/1-0/),
die einzelnen Inhalte unter der [Database Contents License](https://opendatacommons.org/licenses/dbcl/1-0/).
Foodr lädt sie beim Betrieb herunter; im Repository sind sie nicht enthalten.
