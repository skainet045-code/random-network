# AngebotsPilot

Kostenloser deutschsprachiger Prototyp zum Erstellen einfacher Angebotsentwürfe für kleine Handwerksbetriebe in Deutschland.

## Funktionen

- Angebotsentwurf mit Betriebs- und Kundendaten erstellen.
- Positionen hinzufügen und entfernen; neutrale Leistungsbeschreibungen schnell übernehmen.
- Netto-, Mehrwertsteuer- und Bruttobetrag rechnerisch anzeigen.
- Angebot drucken oder über den Browser als PDF speichern.
- Bis zu 30 Entwürfe im aktuellen Browser speichern und wieder öffnen.
- JSON-Backup exportieren und importieren.
- App-Shell nach dem ersten erfolgreichen Online-Aufruf in unterstützten Browsern offline nutzen.
- Kein Konto, Server, externe API, Analytics oder kostenpflichtiger Dienst erforderlich.

## Direkt ausprobieren

https://skainet045-code.github.io/random-network/

## Als Testbetrieb mitmachen

Wir suchen Handwerksbetriebe in Deutschland für einen kurzen, unverbindlichen Test (15–20 Minuten). Keine Registrierung und keine Installation erforderlich.

**[Interesse anmelden oder Fragen stellen – öffentliche GitHub-Seite](https://github.com/skainet045-code/random-network/issues/8)**

Bitte dort keine Kundendaten oder anderen vertraulichen Angaben veröffentlichen. Für Tests ausschließlich Beispieldaten verwenden. Kommentare auf GitHub sind öffentlich sichtbar.

## Lokal starten

`angebotspilot/index.html` in einem aktuellen Browser öffnen. Es gibt keinen Build-Schritt und keine externen Abhängigkeiten.

Für Service-Worker- und Offline-Tests einen lokalen statischen Webserver oder die veröffentlichte Website verwenden; Service Worker funktionieren unter `file://` nicht zuverlässig.

## Datenschutz

Alle Angebotsentwürfe bleiben im lokalen Speicher des Browsers auf dem Gerät und werden nicht hochgeladen. Andere Personen mit Zugriff auf dasselbe Browserprofil können gespeicherte Entwürfe möglicherweise sehen. Exportierte Backups können Kundendaten enthalten und sind **nicht verschlüsselt**. Sichere Backups sorgfältig und verwende für frühe Tests ausschließlich Beispieldaten.

## Wichtige Grenzen

Dies ist ein früher Prototyp für **Angebotsentwürfe**, keine Buchhaltungssoftware und kein rechtlich oder steuerlich zertifizierter Dokumentengenerator. Das Tool prüft weder Pflichtangaben noch steuerliche Behandlung, Widerrufsrechte, Vertragsbedingungen oder branchenspezifische Anforderungen. Prüfe jedes Dokument vor dem Versand fachlich.

Die Mehrwertsteuer-Auswahl ist eine einfache Rechenfunktion und keine Empfehlung zum anzuwendenden Steuersatz.

## Erste Schritte

- `TESTING.md`: manuelle Test-Checkliste.
- `VALIDATION.md`: Plan zur Validierung mit ersten Betrieben.
- `OUTREACH.md`: deutsche Kontaktvorlagen, Testablauf und Feedback-Protokoll.
- `ERSTKUNDEN-ANGEBOT.md`: klar abgegrenztes einmaliges Einrichtungspaket für interessierte Betriebe.
- `LAUNCH.md`: Veröffentlichung und Start-Checkliste.

## Kosten und mögliche Monetarisierung

Die App bleibt statisch und benötigt keinen bezahlten Server. Als erster Umsatzkanal wird ein individuell vereinbarter Einrichtungsservice getestet: Firmenkopf, bis zu 15 neutrale Leistungspositionen, ein Beispiel-Angebot, Backup und kurze Einführung. Der vorgeschlagene Einführungspreis von 49 € ist eine Hypothese und muss mit echten Interessenten validiert werden. Es gibt bisher keine bestätigten zahlenden Kunden oder Einnahmen.

Kostenpflichtige Arbeit beginnt ausschließlich nach ausdrücklicher Beauftragung und schriftlicher Bestätigung des Umfangs. Vor Annahme von Zahlungen und Ausstellung von Rechnungen müssen die eigenen gewerblichen und steuerlichen Voraussetzungen geklärt sein.
