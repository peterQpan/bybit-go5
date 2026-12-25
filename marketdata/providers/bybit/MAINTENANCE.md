# Bybit-Adapter · Pflege- und Diagnoseablauf (A3-Skill)

Wiederverwendbare Beschreibung nach `06-umsetzung.md` §A3. Sie startet
keine Netzabrufe, keine Reparaturen und keine Rechteänderungen; sie
liefert einen lokalen Befund mit Belegen. Generierte Root-Dateien
(`models/`, `client_*.go`) werden nie manuell korrigiert.

## Eingaben

Provider-ID (`bybit`), Fähigkeit (z. B. `bybit.spot.bars.pt1m`), Umgebung
(local fixture / testnet / live — live nur mit ausdrücklicher Freigabe),
redigierter Fehlerbeleg (Status, Provider-Code, roher Body-Auszug ohne
Schlüssel), Dokumentationsstand (Gitlink-Pin in `libs/bybit-docs`) und
erlaubte Zugänge.

## Ablauf

1. **Offline zuerst:** bekannte Fixture gegen den Adapter laufen lassen
   (`providers/bybit/*_test.go`, lokaler `httptest`-Server). Erwartet/
   Beobachtet samt minimalem Reproduktionsfall festhalten.
2. **Quellenabgleich:** Endpoint/Topic in der gepinnten Doku
   (`docs/v5/market/kline.mdx`), generierte Methode/Typ im Root-Client,
   Fixture-Hash und Probezeit in der Inventarzeile verknüpfen
   (`inventory.go`, `BuildInventory`). Dokumentierte Angebote ohne
   generierte Methode bleiben als `dokumentiert-offen` sichtbar.
3. **Klassifikation:** Provideränderung / Zugang / Limit / temporäre
   Störung / echte Lücke / Parser / Discovery / ungeklärt. Wirkung bis
   Katalog, Feldauswahl, Chart, Rezept und Export verfolgen; nur den
   betroffenen Pfad einschränken (nie globale Sperrung).
4. **Befund ausgeben:** Beleg-IDs, Unsicherheit, betroffene Versionen,
   Reparaturvorschlag, Migrationsbedarf, erneut ausführbare Abnahme.

## Beispiele (verankerte Fälle)

- **Neues Antwortfeld:** bleibt im Roh-Capture (`Capture.Body`) und wird
  über `fields_list` sichtbar; typisierte Dekodierung ignoriert es, der
  Rohbeleg verliert es nie. Neuer Feldkatalog-Stand statt stiller
  Schemaänderung.
- **Geänderter Pflichttyp** (z. B. `list`-Elemente werden Zahlen statt
  Strings): Mapping sperrt mit benanntem Row-Fehler, alte Snapshots
  bleiben lesbar, kein Runden und kein stiller Typwechsel.

## Nach separat beauftragter Korrektur

Alten Fehlerfall **und** neue Probe wiederholen, aktualisierte
Inventarkarte mit Prüfstand (`offline-bedient` / `live NOT_RUN` getrennt)
vorlegen. Ungeprüfte Wege bleiben offen; eine Gesamtfreigabe entsteht
nie aus einer Fixture.
