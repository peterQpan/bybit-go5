# 05 · Dashboard als lokale Arbeitsfläche

## Technische Wahl

React mit TypeScript strict und Vite als statischer Build. Einstieg über eine Mount-Funktion mit Zielcontainer und Konfiguration für API-Basis, Sitzung und Theme, Rückgabe einer Aufräumfunktion. Dieselbe App eigenständig über optionalen Go-http.Handler mit eingebetteten Assets unter frei wählbarem Basispfad. Bestehende Go-Nutzer benötigen weder Node noch Frontend. Keine CDNs, Telemetrie oder externen Schriftarten.

Radix UI für zugängliche Dialoge und Auswahlkomponenten, Tailwind CSS mit gekapselten Theme-Variablen, TanStack Query für Serverzustand, TanStack Table und Virtual für große Listen. Lightweight Charts für Kerzen, Volumen und Indikatoren. Apache ECharts modular nur für Heatmaps und statistische Diagramme. Beide erst beim Öffnen laden. Versionen und Lockfile beim späteren Build festschreiben, Lizenz, NOTICE und erforderliche sichtbare TradingView-Attribution vor Auslieferung prüfen. Scheitert die Einbettungs- oder Lizenzprüfung, ECharts auch für Kerzen gegen dieselben Tests prüfen. Keine doppelte Berechnung von Indikatoren.

## Gestaltung und Bedienung

Links schmale Navigation, oben persistente Auswahlleiste mit Quelle, Instrument, Datenstand, UTC-Fenster und Frische. Darunter eine dominante Arbeitsfläche. Rechts kontextabhängiger Inspektor für Belege, Einheiten, Einschränkungen oder Vorschau. Unten eine aufklappbare Jobleiste, die beim Navigieren erhalten bleibt. Ab 1280 px drei Bereiche mit 216 px Navigation und 320 px Inspektor, darunter Inspektor als Drawer, unter 768 px einspaltig mit kompaktem Auswahlblatt. Keine horizontal scrollende Gesamtseite.

Graphitfarbene Flächen, helle tabellarische Ziffern, Türkis für aktive Auswahl, Amber für Unsicherheit, Rot für Fehler. Positive und negative Marktrichtung zusätzlich durch Form oder Vorzeichen unterscheiden. Helles Theme über dieselben semantischen Tokens. 8-px-Abstandsraster, dezente Trennlinien, keine dekorativen Kennzahlen ohne Einheit oder Zeitraum. Fokus sichtbar, Dialogfokus zurückgeben, Tastaturnavigation, reduzierte Bewegung, WCAG-AA-Kontrast. Chartbefunde zusätzlich als begrenzte Text- oder Tabellenansicht.

| Ansicht | Primäre Aufgabe und nächste Aktion |
|---|---|
| Quellen und Märkte | Providerliste mit bedient/offen/blockiert und letztem Beleg. Markt, Instrumenthistorie, Datenart, Felder, Raster, Kosten und Zugang im Inspektor. Explizit aktualisieren oder zur Abdeckung |
| Abdeckung und Abruf | Zeitachse mit zwei Spuren für Quelle und Bestand je Serie. Schraffur für ungeprüft, Umriss für abrufbar, Lücken mit Dauer. Auswahl per Kalender und Brush. Plan zeigt Einsparung, Requests, Volumen, Reserven und Ausschlüsse. Getrennte Starts für Historie, Backfill und Live |
| Jobs | Phasen, bearbeitete Seiten, gültige Abdeckung, Budget, letzter Checkpoint, Retry-Zeit, Teilfehler. Pause, Fortsetzen und Abbrechen nur bei gültigem Zustand |
| Bestand und Qualität | Hierarchie Rohdaten → Events → Features → Datasets. Größen, Hashes, Abhängigkeiten, Feldprofil, Duplikate, Lücken, Revisionen. Befund öffnet denselben Bereich im Chart oder in der Kuration |
| Analyse und Metadaten | Metrikdefinition neben Wert, Verteilung, Latenz, Fehlwerte, Vergleich zweier Quellen oder Versionen mit gemeinsamer Zeitachse. Rezept speichern und kleines Ergebnis über Exportvorschau ausgeben |
| Chart | Große Kerzenfläche, synchrones Volumenpaneel, Indikatorauswahl, Fadenkreuz mit UTC, Revision, Herkunft und Einheit. Trades nur bei vorhandener Serie. Vergleich als synchrones zweites Paneel bei anderer Einheit |
| Kuration und Dataset | Ausgangsbestand links, geordnete Schritte mittig, Vorher/Nachher rechts. Separates Exportfenster, Feldauswahl, Teilsegmente, Splits, Qualitätsschwelle, Format, Manifestvorschau und explizite Publikation |
| Verwaltung | Roh-, abgeleitete und geteilte Bytes, Reserven, Backupstand, Abhängigkeiten und Löschwirkung. Gesperrte Aktion erklärt jede Referenz. Bestätigung getrennt von Vorschau |
| Wartung | Dokumentationsdiff, betroffene Fähigkeiten, letzte Probe, Diagnose, Einschränkungen, Review und Wiederholungsnachweis |

## Interaktionsvertrag

Nur kaskadierende ID-Auswahl aus Discovery oder lokalem Bestand. Suche filtert vorhandene Optionen. Keine Freitexteingabe für Provider, Instrument, Intervall, Zeitraum oder Felder. Bei Elternwechsel unvereinbare Folgeauswahl und alte Vorschau verwerfen. Historische lokale Daten bei gestörter Quelle weiter anbieten. Standardmäßig zusammenhängende Bereiche, über Lücken nur mit bewusster Wahl. Fehlende Berechtigung und fehlende Providerfähigkeit unterschiedlich erklären.

Abfrage-Schlüssel enthalten Akteur, Snapshot, Auswahl, Zeitachse, Raster und Rezeptversion. Späte Antworten nach Wechsel verwerfen. Bei neuer Revision Hinweis mit explizitem Wechsel, kein Sprung im laufenden Vergleich. Polling nur bei sichtbaren aktiven Jobs alle zwei Sekunden, sonst aus. Start und Refresh laden nur lokale Metadaten. Zustände Laden, leer, ungeprüft, veraltet, eingeschränkt, offline, partiell und Fehler mit jeweils passender Aktion prüfen.

Chart fordert sichtbaren Ausschnitt plus maximal 10 % Rand innerhalb des Budgets an. Zoom nach 150 ms Ruhe, ältere Anfrage abbrechen. Bei zu vielen Punkten serverseitig geeignetes gröberes Raster vorschlagen und anzeigen. OHLC nach Fachregel aggregieren, keine Ausdünnung durch jeden n-ten Wert. Lücken trennen Linien und bleiben auch in Teilbuckets markiert. Indikatorraster explizit anzeigen, native Berechnung und Anzeigeaggregation unterscheiden. Live nur nach ausdrücklichem Start, vorläufige Bar erkennbar. Zoom und Seitennavigation lösen keinen Providerabruf aus.

## Messentscheidung vor Freigabe

Feste Referenzmaschine und Browser dokumentieren. Lokaler Bestand mit einer Million Bars, 100 Instrumentoptionen und 10.000 Katalogeinträgen, getrennte Kalt- und Warmläufe. Ziel nach 30 warmen Wiederholungen p95 für sichtbaren Chartwechsel unter 500 ms und lokale Auswahlreaktion unter 100 ms. Erster bedienbarer Bildschirm kalt unter 2 s als Ziel. Netzwerkmitschnitt prüft Antwortgrenzen und fehlende Fremdaufrufe. Zehn Mount/Unmount-Zyklen ohne verbleibende Listener, Timer oder Chartinstanzen. Bei Verfehlung Serverzeit, Transfer und Rendering separat messen. Erst dann Bibliothek wechseln.
