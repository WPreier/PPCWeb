# Design „Warm“ – theweb2/

Stand: 2026-12-23 · Aktuelle Version: siehe `VERSION` (`0.2.0.4`, mehrsprachig in 22 EU-Sprachen)

Neues, eigenständiges Web im Ordner `theweb2/`. Das bisherige `theweb/` bleibt unverändert.
Reines statisches HTML/CSS/JS – kein Build auf dem Server nötig.

## Farbwelt

| Rolle | Hell | Dunkel |
|---|---|---|
| Hintergrund | `#fbf6ef` (Creme) | `#1c1612` |
| Fläche alt | `#f4eadc` (Sand) | `#241c17` |
| Text | `#2b2420` (Espresso) | `#f4eadf` |
| Primär / CTA | `#b5532c` (Terrakotta) | `#e8946a` |
| Akzent | `#e9a94f` (Honig) | `#e9b060` |
| Ergänzung | `#5f7050` (Salbei) | `#a3b38c` |
| Dunkle Flächen | `#3b2b24` | `#120e0b` |

Alle Textfarben erfüllen WCAG AA (≥ 4,5 : 1). Variablen in `assets/css/style.css`.

Schriften: **Fraunces** (Überschriften) + **Figtree** (Text) über Bunny Fonts – CSP und Datenschutztext unverändert gültig.

## Bilder

| Datei | Herkunft |
|---|---|
| `penguin-warm.webp`, `penguin-warm-480.webp` | Original-Pinguin, Hintergrund von Blau auf warme Töne umgefärbt, freigestellt |
| `logo-light.png` | Original-Logo freigestellt (transparent), Farben Espresso/Honig; im Dunkelmodus auf hellem Badge |
| `malama-it-logo.jpg` | Partnerlogo, auf 800 px verkleinert (900 KB → 34 KB) |
| `illu-*.svg` | Eigene Vektor-Illustrationen (Security, Administration, Kontakt, Partner, Referenzen) |
| `favicon.svg` | Neues Favicon in Terrakotta |
| `penguin.jpg` | Original, nur für `og:image` |

## Kontaktformular (ppc-contact / M-Con)

Unverändert kompatibel:

- `assets/js/contact.js` und `assets/js/altcha.min.js` sind 1:1 aus `theweb/` übernommen
- Alle Formular-IDs und Feldnamen identisch (`contact-form`, `issued_at`, `website`-Honeypot, `name`, `email`, `phone`, `topic`, `message`, `privacy`, `altcha`)
- Endpunkte unverändert: `/api/altcha/challenge`, `/api/contact` → SeDat → ppc-contact (127.0.0.1:8690) → M-Con
- ALTCHA-Widget per CSS-Variablen an die Farbwelt angepasst

Server-seitig ist **keine** Änderung nötig. `.htaccess`, `_headers`, `.well-known/security.txt`, `robots.txt` übernommen; CSP identisch.

## Aktivieren

Inhalt von `theweb2/` statt `theweb/` nach Seda/Webroot deployen.
Lokal testen: `cd theweb2 && python -m http.server 8000`.

## Seiten-Generator (seit 0.2.0.4)

Alle 22 Sprachverzeichnisse (`cs/` … `sv/`), die Root-Weiterleitungen und `sitemap.xml` werden gemeinsam für `theweb/` und `theweb2/` aus `i18n/*.json` durch `go run ./scripts/build-site.go` erzeugt und validiert – Details siehe [`MEHRSPRACHIGKEIT.md`](MEHRSPRACHIGKEIT.md).
