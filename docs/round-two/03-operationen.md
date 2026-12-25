# 03 · Gemeinsamer Anwendungsvertrag v1

Ein Dienst, ein Operationsregister. Jede Zeile unten benennt verbindliche Operations-IDs für MCP und HTTP POST unter /api/v1/{operation}. Auch lesende Abfragen nutzen POST für strukturierte Filter. Je ID ein versioniertes JSON-Schema für Anfrage, Erfolg und Fehler, daraus OpenAPI 3.1, MCP-Werkzeuge und TypeScript-Typen ableiten. Unbekannte Eingabefelder ablehnen. Dynamische IDs serverseitig gegen dieselbe Kataloggeneration prüfen. Neue optionale Ausgabefelder kompatibel ergänzen, Bedeutungswechsel unter neuer Hauptversion. Keine direkte SQL-, Pfad-, URL- oder Befehlsübergabe.

## Aufruf und Ergebnis

Akteur aus authentifiziertem Kanal, requestId serverseitig. Eingabe enthält Parameter, bei Auswahl discoveryVersion, bei Bestandsabfragen snapshotId, bei Mutation zusätzlich idempotencyKey und erwartete Objektversion. Erste Katalogsuche liefert Snapshot-ID. Erfolg enthält requestId, contractVersion, Stand in UTC, generation, Ergebnis, Warnungen und optional nextCursor. Cursor opak an Akteur, Filter, Sortierung und Snapshot gebunden, 15 Minuten gültig. Stabile Sortierung nach Zeit und ID, bei Listen nach ID. Jobannahme HTTP 202 mit jobId, sonst 200. MCP gibt dasselbe fachliche Objekt strukturiert zurück.

| Operationen | Pflichtparameter → Ergebnis | Recht |
|---|---|---|
| capabilities_list, instruments_list, fields_list | übergeordnete Auswahl ab zweiter Stufe → Optionen, Belege, disabledReason, Einheiten | read |
| coverage_get | Serie, Bereich → lokale und entfernte Intervalle, Evidenz, Lücken | read |
| catalog_list, lineage_get | Filter bzw. Objekt-ID → Versionen, Eltern, Kinder, Bytes, Schutz | read |
| discovery_refresh, availability_probe | Provider bzw. Capability, Instrument und enges Fenster, Budget → Job | probe |
| fetch_plan | Serien-IDs, Bereich, Modus history/backfill/live/revalidate, Budget → Plan | plan |
| fetch_start | planId, planHash → Job | fetch, bei Live zusätzlich live |
| jobs_list, job_get | Filter bzw. jobId → Zustand, Revision, Fortschritt, Fehler, Checkpoint | read |
| job_pause, job_resume, job_cancel | jobId, Revision → quittierter Übergang | control plus ursprüngliches Ausführungsrecht |
| quality_get, profile_get, compare_get | Bestand, Bereich, Metrik-IDs, bei Vergleich Gegenstand → begrenzte Aggregate | read |
| sample_get | Bestand, Bereich, Feld-IDs, Offset und Anzahl → Ausschnitt | sample |
| chart_get, indicator_get | Bestand, Bereich, Raster, Punktbudget bzw. Indikatorversion und Parameter → Serien und Masken | read |
| curate_preview, export_preview | Eingangsstände, Rezept → Plan, Differenz, Qualitätsentscheid, Kosten | plan |
| curate_start, export_start | planId, planHash → Job, danach versionierte Referenz | curate bzw. export |
| artifact_get | artifactId → Metadaten, Hash, lokale Referenz | read |
| storage_get, delete_preview | Filter bzw. Objekt-IDs → Speicherkarte bzw. Wirkungsplan | read bzw. plan |
| delete_confirm | planId, planHash, einmalige Bestätigung → Löschjob | delete |
| maintenance_get, audit_list | Capability bzw. Filter → bereinigte Befunde und Verlauf | diagnose |
| maintenance_report | Capability, Beleg-IDs, Klassifikation → lokaler Befund | report |

Backup und Wiederherstellung sind lokale Betreiberverfahren außerhalb beider Oberflächen. Rein visuelle Aktionen wie Zoom oder Theme brauchen kein Tool. Daten für den Zoom kommen über chart_get. Lange Analysen verwenden dieselbe Operation mit explizitem Ausführungsmodus job und Zusatzrecht compute. Kein automatischer Wechsel zu kostenintensiven Jobs.

## Planung und Jobautomat

Plan = ID, Akteur, Ablauf nach 15 Minuten, Modus, Eingabe- und Evidenzversionen, aufgelöste Zeitgrenzen, je Serie wiederverwendbare, fehlende abrufbare, gesperrte und ungeklärte Intervalle, Seiten-, Zeilen-, Byte-, Zeit- und Kostenprognose mit Unsicherheit, harte Budgets, Warnungen und Hash über den gebundenen Inhalt. Keine Online-Probe durch Planung. Bereits vorhandene finale Slots abziehen, feldweise Defekte separat zeigen. Revalidate nur ausdrücklich mit Begründung. Ungeklärtes auslassen und Probe anbieten. Vollständig vorhandener Auftrag endet erfolgreich mit null Requests. Live verlangt Endzeit oder Laufzeitbudget.

Start prüft Rechte, Hash, Ablauf, betroffene Generationen und Reservierungen erneut. Änderungen zeigen Differenz und verlangen neuen Plan. Identische Wiederholung nach Authentifizierung zuerst über dauerhaft gespeichertes Tupel Akteur, Operation, Schlüssel beantworten, auch nach Ablauf. Abweichender Payload mit gleichem Schlüssel ist Konflikt. Job und Schlüssel atomar anlegen. Löschbestätigung an Akteur, exakte Objektversionen und Wirkung binden, fünf Minuten gültig, einmalig durch lokalen Betreiber im getrennten Freigabeschritt erteilt. Kein Tool kann sich selbst bestätigen.

- queued → running → succeeded, partial oder failed. Partial verlangt mindestens einen verwertbaren Teil und ausstehende oder fehlgeschlagene Teile. Fachliche Lücken allein sind Qualitätsbefunde. Fortschritt getrennt nach bearbeiteten Teilaufträgen und erzielter Abdeckung.
- running → retry_wait → queued bei Timeout, Limit oder temporärem Serverfehler. Maximal drei Wiederholungen mit exponentieller Wartezeit ab einer Sekunde und Jitter, Retry-After als Minimum. Gemeinsames Providerbudget je Limitbereich. Bei unbekanntem zulässigem Limit nur einzeln freigegebene Probe. Schema-, Auth- und Eingabefehler ohne automatische Wiederholung.
- queued, running oder retry_wait → pausing → paused → queued. Checkpoint an sicherer Seitengrenze. Platzmangel pausiert mit Grund. Nichtterminale Jobs → cancelling → cancelled, bestätigte Daten bleiben. Nach irreversibler Löschmarkierung nur Abschluss über Journal. Terminalzustände bleiben stabil, neuer Auftrag referenziert Vorgänger. Unzulässiger Übergang liefert Konflikt.
- Startprofil zwei Worker insgesamt, höchstens einer je Provider, 100 Requests und 512 MiB Eingang je historischem Job, 30 Sekunden je Request. Engere Anbietergrenze gewinnt. Unbekannte Größe zählt gegen harte Laufzeitlimits. Kein automatisches Nachbestellen von Budget.
- Live zuerst abonnieren und begrenzt puffern, Historie bis Überlappungsgrenze laden, nach Schlüssel zusammenführen. Letzte bestätigte Sequenz und Verbindungsepoche speichern. Bei Überlauf, Reconnect oder Sprung Lücke öffnen, Wiederaufnahme mit Backfill soweit belegt. Buch erst nach Snapshot und nach Providerregel lückenlos anschließenden Deltas gültig. Sonst Zustand verwerfen und neu synchronisieren. Ohne Sequenz keine Verlustfreiheit bescheinigen.

## Zugriff und Fehler

HTTP nur Loopback, gleicher Origin, Host- und Origin-Prüfung, lokale Einmalsitzung über Betreiberübergabe, HttpOnly SameSite=Strict, CSRF-Prüfung, keine Tokens in URLs. MCP über stdio als dünne Brücke zum selben Dienst über lokalen Unix-Socket mit Benutzerrechten und eigenem Akteurnachweis. Kein zweiter Writer. Rechte pro Akteur und Ressource standardmäßig leer. Rechteentzug bei Start, Wiederaufnahme und vor nächster Arbeitseinheit beachten. Audit je Aktion mit UTC, Akteur, Kanal, Request, bereinigtem Parameterhash, IDs, Entscheidung, Wirkung und Fehler. Keine Secrets oder Rohzeilen in Logs.

Fehlerkörper mit code, message, field, retryable, optional retryAt, currentVersion und requestId. 400 INVALID_INPUT, 401 UNAUTHENTICATED, 403 FORBIDDEN, 404 NOT_FOUND, 409 STALE_PLAN, INVALID_STATE, KEY_REUSE oder REFERENCED, 410 EXPIRED, 413 LIMIT, 422 UNAVAILABLE oder QUALITY_GATE, 429 RATE_LIMITED, 503 PROVIDER_DOWN oder STORAGE_BLOCKED. MCP bildet Fachfehler als isError mit gleichem Code ab. Jobfehler zusätzlich je Teilbereich. Keine internen Stacktraces.
