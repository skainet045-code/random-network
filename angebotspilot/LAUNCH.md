# Start und Veröffentlichung

## Öffentliche App

AngebotsPilot wird über GitHub Pages aus dem Branch `main` veröffentlicht:

https://skainet045-code.github.io/random-network/

Der erfolgreiche Pages-Lauf vom 9. Dezember 2026:
https://github.com/skainet045-code/random-network/actions/runs/48215936292

Wenn die Seite nicht lädt, zuerst im Repository unter **Actions** den neuesten Lauf von **Deploy AngebotsPilot** prüfen. Die Workflow-Ausführung war erfolgreich; die öffentliche Seite sollte zusätzlich im Browser geöffnet und manuell getestet werden.

## Lokal starten

1. Repository herunterladen oder klonen.
2. Den Ordner `angebotspilot` öffnen.
3. `index.html` in einem aktuellen Browser öffnen.

Für Offline- und Service-Worker-Tests einen lokalen statischen Webserver oder die veröffentlichte Pages-Adresse verwenden; `file://` unterstützt Service Worker nicht zuverlässig.

## Was das MVP kann

- Angebotsentwürfe mit Absender, Kundendaten und Positionen erstellen.
- Netto-, Mehrwertsteuer- und Bruttobeträge rechnerisch anzeigen.
- Entwürfe lokal im Browser speichern und wieder öffnen.
- JSON-Backups exportieren und importieren.
- Drucken oder im Browser als PDF speichern.
- Nach dem ersten erfolgreichen Online-Aufruf in unterstützten Browsern offline öffnen.

## Vor dem Einsatz mit echten Kundendaten

- [ ] Datenschutzhinweise und Anforderungen für den konkreten Geschäftseinsatz prüfen.
- [ ] Keine vertraulichen oder echten Kundendaten in frühen Tests verwenden.
- [ ] Backups sicher aufbewahren: JSON-Backups sind nicht verschlüsselt.
- [ ] Pflichtangaben, Steuersatz, Kleinunternehmerregelung und Vertragsbedingungen fachlich prüfen.
- [ ] Druck/PDF, Mobilansicht, Speichern, Laden und Backup-Import anhand von `TESTING.md` testen.

## Erste Nutzer finden – ohne Werbebudget

1. Zehn passende Handwerksbetriebe recherchieren, die ihre geschäftlichen Kontaktdaten öffentlich angeben.
2. Jeden Betrieb einzeln und höflich kontaktieren; keine Massen-Nachrichten und kein Scraping.
3. Um einen kurzen Test mit Beispieldaten bitten.
4. Rückmeldungen notieren und nur wiederholt gewünschte Verbesserungen bauen.
5. Erst nach einem erfolgreichen Test einen klar begrenzten, einmaligen Anpassungsservice anbieten.

Vorlagen und ein einfaches Feedback-Protokoll stehen in `OUTREACH.md`.

## Mögliche erste Einnahme – nicht garantiert

Einmalige Einrichtung eines betriebsspezifischen Angebotslayouts und neutraler Standard-Leistungspositionen. Leistungsumfang und Preis vor Beginn schriftlich vereinbaren. Keine Rechts-, Steuer- oder Compliance-Zertifizierung versprechen.

AngebotsPilot hat derzeit keine bestätigten zahlenden Kunden und keine nachgewiesenen Einnahmen.
