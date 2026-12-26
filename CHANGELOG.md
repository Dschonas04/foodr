# Änderungen

## Unveröffentlicht

- Sicherheit: Anmeldung und Konten ändern nur noch Verwalter und wer das Kennwort der App kennt. Vorher reichte jede SSO-Anmeldung.

- Aussehen nach dem Designsystem im Baukasten (0.14.0): Farben, Schrift, Abstände, Reiter, Schalter und Dialoge kommen jetzt direkt aus dessen `basis.css`, die eigene Kopie entfällt. Labels sind normaler Text, Zustände zeigt nur ein kleines Quadrat davor. Wochenplan dichter, Formulare höchstens 560 px breit, die SSO-Einstellungen stehen unter „Mehr“ in der Hauptspalte.
- Küchenansicht im selben Stil: Listen und Kalender mit dünnen Linien statt runder Karten.
- Aussehen wie Nexora: warmes Hellgrau, helle Seitenleiste, runde Ecken. Schwarz bleibt der Akzent, die Linien-Symbole bleiben. Grauweiß, Reinweiß und Dunkel sind wieder wählbar.
- SSO: eigene Keks-Namen je App. Apps auf demselben Host überschrieben sich Sitzung und Rückweg, die Anmeldung endete mit „Die Anmeldung ist abgelaufen“. Einmal neu anmelden nötig.
- Sicherheit: Wird SSO abgeschaltet, gilt keine bestehende SSO-Sitzung mehr.
- Sprachmodell über die OpenAI-Schnittstelle (`/v1/chat/completions`, `/v1/models`) statt der Ollama-eigenen: läuft mit llama-server, Ollama, vLLM und anderen. Neue Variablen `KI_ADRESSE` (ohne `/v1`) und `KI_MODELL`, `OLLAMA_ADRESSE`/`OLLAMA_MODELL` gelten weiter. Werkzeugaufrufe mit `tool_call_id`, Denkphase aus per `chat_template_kwargs`.
- Bedienung wie Nexora: Seitenleiste einklappen (Strg+\) und in der Breite ziehen, Kontomenü unten mit Grundton (wie System, grauweiß, reinweiß, dunkel) und Akzentfarbe.
- Rezepte haben eine feste Gruppe (Suppen, Eintöpfe, Nudeln, Aufläufe ...) und eine Küche (Deutsch, Italienisch, Indien ...). Rezeptlisten sind danach gegliedert und filterbar, die Küchenansicht startet mit Gruppenkacheln; der Chat sucht auch nach Gruppe und Küche.
- Neue Rezepte im Kochbuchstil: sachliche Beschreibung, Schritte im Infinitiv, keine Werbesprache; ohne Quellenvermerk und ohne freie Etiketten.
- Die Oberfläche nennt das Modell nicht mehr beim Namen.

- Chat mit Werkzeugen: der Kochassistent liest Plan, Rezepte, Vorrat und Lebensmitteldatenbank selbst nach und handelt (Tag belegen, tauschen, neu erfinden, abhaken, Einkaufsliste und Vorrat ergänzen, Woche planen). Die Küchenansicht zeigt, was er geändert hat, und lädt den Plan neu.
- Anfragen an denkende Modelle (gemma4) laufen ohne Denkphase (`think: false`): rund zehnmal schneller, und JSON-Antworten bleiben nicht mehr leer.
- Anweisungen an das Modell verlangen echte Umlaute; „Umlaute ausschreiben“ wurde als ae/oe verstanden.

- Küchenansicht `/kueche.html` zum Einbetten (Home Assistant): Woche mit Tauschen und Neu-Erfinden je Tag, Rezeptsuche mit Filter und „auf Tag legen“, Planen, Chat, Einkaufsliste; hell und dunkel, fürs Handy.
- Küchenansicht: Reiter „Lebensmittel“ mit Suche in BLS 4.0 und Open Food Facts samt allen Nährstoffen, Link auf das ganze Foodr; „Neu erfinden“ versucht es bei unbrauchbarer Modellantwort ein zweites Mal.
- `POST /api/chat`: Gespräch mit dem Modell über Plan, Pool und Vorrat.
- `POST /api/rezepte/erfinden`: neues Rezept nach Wunsch, auf Wunsch gleich in den Plan.
- `/kueche?k=…` öffnet die Ansicht mit einem aus dem Kennwort abgeleiteten Schlüssel, der als Kopfzeile nur die Wege der Ansicht öffnet; ohne Kekse, damit es eingebettet auch in Firefox und Safari geht.

## 1.0.0: 2026-11-16

Erste Version mit fertigen Container-Images auf GitHub Packages (amd64, arm64).

- Go 1.27.4
