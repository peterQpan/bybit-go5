# 06 · Umsetzung in prüfbaren Arbeitspaketen

Nur für einen späteren ausdrücklichen Codingauftrag. Nummern bezeichnen Abhängigkeiten und Reihenfolge. Jede Stufe liefert Tests, dokumentierte Bedienung und einen Rückweg. Keine ungeprüfte Fähigkeit aktiv schalten.

| ID | Voraussetzung und Umfang | Fertig wenn |
|---|---|---|
| A0 | Zuerst Root, Generator, Beispiele, CSV-Verbraucher und zulässige Testumgebung inventarisieren | Baseline und fehlende Nachweise nach Abschnitt unten dokumentiert |
| A1 | Nach A0 Modulgrenze, domain, Ports, ID- und Zeitregeln, Operationsregister, Fixture-Uhr und lokales Berechtigungsmodell | Roundtrip für Dezimalwerte und UTC, unbekannte Felder in Requests abgelehnt, unerlaubte Aktion ohne Wirkung, Root-Diff leer |
| A2 | Nach A1 SQLite, Rohobjekte, Manifest, Checkpoint, Migration und Recovery | Absturz vor und nach jedem Veröffentlichungsschritt reproduzierbar, keine falsche Abdeckung, Restore aus Backup |
| A3 | Nach A2 minimaler Parquet-Writer, Bar-Mapping und Slotprüfung, erster Bybit-Adapter einschließlich Inventar, Generatorregister und Pflegeskill im selben Paket | synthetische Seiten einschließlich falschem Typ und neuem Feld verlustfrei. Status je Fähigkeit belegbar. Online-Abnahme separat kennzeichnen |
| A4 | Nach A3 Planung, Rechte, Budget, Jobautomat, Historie, Backfill und Reservierung | Testorakel aus 02, konkurrierende Starts, 429, Timeout, Pause, voller Datenträger und Wiederanlauf bestanden |
| A5 | Nach A4 familienübergreifende Normalisierung, vollständiger Qualitätsbericht, Snapshot-Lesezugriff, Feldkatalog und CSV/Parquet-Export | Teilprojektion verändert keine Quelle. Offline-Reproduktion und Legacy-Nachweis getrennt dokumentiert |
| A6 | Nach A5 Analyseadapter, Metriken, SMA, Chartfenster, Kuration und ML-Parquet | gleiche Revision und Masken, keine Zukunftswerte, Grenzwerte und Abbruch getestet |
| A7 | Nach A6 HTTP und MCP, gemeinsamer Registry-Abgleich, Audit, Verwaltungsjournal | jede Operation über beide Transporte mit identischer Berechtigung und gleichem Budget geprüft. Lösch- und Wiederanlaufmatrix vollständig |
| A8 | Nach A7 Dashboard zuerst Quellen → Abdeckung → Jobs → Bestand, dann Analyse/Chart, Kuration/Export, Verwaltung/Wartung | sämtliche Ansichten aus 05 einschließlich Fehlerzuständen, Einbettung und Messbericht. Endabnahme unten |
| B1 | Nach A8 Bybit-Familien und Zugänge systematisch vervollständigen. Live für Bars, dann Trades, Quotes, Buch und Derivate jeweils separat | pro Inventarzeile Belege und Status, Streambruch und Replay getestet. Keine Gesamtfreigabe bei Restlücken im Angebot |
| B2 | Nach A8 zweiter Provider, Quellenvergleich, zusätzliche Ausgabeprofile jeweils separat | gemeinsamer Vertrag ohne UI-Sonderfall, getrennte Einheiten und Provenienz, eigener Wiederholungstest je Adapter |

A3 und A4 nutzen bereits das minimale Bar-Mapping, den Parquet-Writer und Slotprüfung aus 02 für die Testlinie. A5 vervollständigt deren allgemeine Nutzung. A8 ist die erste vertikale Produktabnahme, keine Erklärung vollständiger Provider-Unterstützung.

## A0 · Bestandsprüfung

- Tatsächliche Modulpfade, Toolchain, Clientmethoden, Modelltypen, CSV-Leser und -Schreiber, Beispiele, Generator und vorhandene Tests gegen den beauftragten Stand prüfen. make check umfasst vet und build. make regen aktualisiert den Dokumentationsstand und gehört nicht zur Baseline. Vor dem Ausführen Tests auf externe Nebenwirkungen prüfen. Offline-Tests getrennt von ausdrücklich genehmigten Integrationsläufen.
- Für jeden CSV-Verbraucher Version, Aufruf, Dateipfad und Namensbildung, Encoding, Trennzeichen, Header, Spaltenfolge, Typen, Zeitzone, Präzision, Sortierung, Duplikate, Lücken, Teilfiles, Append und Resume erfassen. Anonymisierte Referenzdatei durch unveränderten Leser schicken, unterbrochenen Lauf fortsetzen, Ergebnis und möglichst Bytes vergleichen.
- Fehlt der Verbraucher, Legacy-Profil gesperrt und Kompatibilität ungeprüft melden. Unabhängige neue Profile in eigenem Ziel weiterführen. Keine externe Anwendung erraten oder ohne Auftrag anfassen. Migration nur separat beschlossen. Ohne Nachweis keine entsprechende Gesamtabnahme.

## A3 · Verbindliche Pflegeleistung

Im selben Lieferstand wie der erste Adapter eine wiederverwendbare Skill-Beschreibung mit Ein- und Ausgaben, Beispielen, Prüfprotokoll und Einbindung liefern. Für jede Fähigkeit offizielle Dokumentation, Changelog, zugängliche maschinenlesbare Quellen einschließlich offiziellem MCP soweit vorhanden, Submodulstand, Endpoint/Topic, generierte Methode und Typ, Fixture-Hash, Probezeit, Abweichung, Override mit Grund, Verantwortlichkeit und Regressionstest verknüpfen. Auch dokumentierte Angebote ohne generierte Methode inventarisieren. Generierte Dateien nicht manuell korrigieren.

1. Eingabe Provider-ID, Fähigkeit, Umgebung, redigierter Fehlerbeleg, Stand und erlaubte Zugänge. Offline zuerst bekanntes Fixture vergleichen. Bei genehmigtem Netz aktuellen Primärstand recherchieren und minimale Probe für Instrument, Grenzen, Seitenwechsel, Zeit und Fehler durchführen. Nutzungsbedingungen, Region, Kosten und Zugriff separat festhalten.
2. Erwartet/Beobachtet samt minimalem Reproduktionsfall erfassen. Ursache Provideränderung, Zugang, Limit, temporäre Störung, echte Lücke, Parser, Discovery oder ungeklärt. Wirkung bis Katalog, Feldpicker, Chart, Rezept und Export verfolgen. Nur betroffenen Pfad einschränken.
3. Ausgabe lokaler Befund mit Beleg-IDs, Unsicherheit, betroffenen Versionen, Reparaturvorschlag, Migrationsbedarf und erneut ausführbarer Abnahme. Beispiel neues Antwortfeld bleibt roh und im Feldkatalog erhalten. Beispiel geänderter Pflichttyp sperrt Mapping und lässt alte Snapshots lesbar. Keine automatische Reparatur, Veröffentlichung oder Rechteerweiterung.
4. Nach separat beauftragter Korrektur alten Fehlerfall und neue Probe wiederholen, aktualisierte Karte mit Prüfstand vorlegen. Betreiber prüft Freigabe. Ungeprüfte Wege bleiben offen.

## Übergreifende Abnahmematrix

| Fall | Nachweis |
|---|---|
| E1 Normalfall | bestätigtes Instrument wählen, Plan über Dashboard, Start über MCP, Fortschritt in beiden, Bestand mit allen Feldern, Qualitätsprofil und SMA über mindestens 21 finale Bars, kleineres Fenster und Teilfelder exportieren, offline identischen Fingerprint erhalten |
| E2 Revision | Testorakel aus 02, alter Chart und Export unverändert, neues Profil und Chart zeigen dieselben Lücken und Revisionsmarker. Strikte Mindestquote scheitert nur beim gewählten Export |
| E3 Isolation | eine Serie gestört, zweite erfolgreich. Wiederholter Start mit gleichem Schlüssel erzeugt einen Job. Identischer vollständiger Folgeauftrag verbraucht null Providerrequests |
| E4 Grenzen | ungültige Kombination, abgelaufener Plan, fremder Cursor, fehlendes Recht, zu großer Scan, komplettes Kleindataset als Stichprobe. Beide Kanäle verweigern oder begrenzen identisch bei gemeinsamem Budget |
| E5 Verwaltung | Pin oder Kind blockiert Löschung, geänderte Referenz entwertet Vorschau, bestätigter freier Fall übersteht Absturz. Wiederabruf plant gelöschten Abschnitt erneut |
| E6 Datenzeit | Monatswechsel, Schaltjahr, Listing, offene letzte Kerze, verspätete Revision und Label über Splitgrenze. Kein historisches Feature verwendet erst später bekannte Daten |
| E7 Betrieb | beschädigte Partition, Wiederherstellung, Netzwerkverlust und Limit. Buch nach Sequenzbruch ungültig bis Resync. Keine Secrets in Antworten, Audit oder Diagnose |
| E8 Bestandsschutz | unveränderter Root-Build und Beispiele gegen Baseline, CSV-Referenzlauf samt Resume, Dashboard-Start ohne Netz zum Provider, gemessene UI-Budgets |

Je Fall Eingangsstand, Fixture oder zulässiger Live-Beleg, Soll/Ist, Ergebnis und Restgrenze ablegen. Offline bestanden, live bestanden, blockiert und fehlgeschlagen strikt trennen. B1-spezifische Prüfungen vor B1 als ausstehend führen. Keine grünen Platzhalter.
