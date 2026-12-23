# Dokumentation – PPCWeb (ppc.at)

Stand: **2026-12-23** · Aktuelle Version: siehe Datei [`VERSION`](VERSION) (`0.2.0.4`) und Footer aller generierten Seiten (`theweb/<lang>/`, `theweb2/<lang>/`).

**Mehrsprachigkeit (EU-22, Generator, SEO):** [`docs/MEHRSPRACHIGKEIT.md`](docs/MEHRSPRACHIGKEIT.md)  
**Design „Warm“ (`theweb2/`):** [`docs/DESIGN_WARM.md`](docs/DESIGN_WARM.md)  
**Neuinstallation / Update auf einem Server:** [`docs/INSTALL_PPCWEB.md`](docs/INSTALL_PPCWEB.md)  
**ALTCHA in andere Websites:** [`docs/ALTCHA_EINBAU.md`](docs/ALTCHA_EINBAU.md)  
**Kontaktformular / M-Con / Captcha:** [`docs/KONTAKTFORMULAR.md`](docs/KONTAKTFORMULAR.md)  
**ppc-contact auf kmbhelp:** [`docs/INSTALL_PPC_CONTACT.md`](docs/INSTALL_PPC_CONTACT.md)  
**tannbru ↔ ppc-contact Sync (nur nach Rücksprache):** [`docs/BRIDGE_SYNC.md`](docs/BRIDGE_SYNC.md)  
**Proxy ALTCHA (SeDat / Nginx / Apache):** [`docs/PROXY_ALTCHA.md`](docs/PROXY_ALTCHA.md)  
**Security-Header (HTML + Server):** [`docs/SECURITY_HEADERS.md`](docs/SECURITY_HEADERS.md)

Diese Dokumentation beschreibt Aufbau, Versionierung, Pflege und Deployment der Website von **Penguin Power Communication**.

---

## 0. Lokal ↔ GitHub (Verbindung)

| | |
|---|---|
| **Lokaler Pfad** | `…\Meine Ablage\PPCNeu.2026\PPCWeb` (Google Drive / Meine Ablage) |
| **Remote** | `origin` → https://github.com/WPreier/PPCWeb.git |
| **Branch** | `main` (tracked: `origin/main`) |
| **Web-Inhalt** | Ordner `theweb/` (Classic) und `theweb2/` (Warm) – jeweils mit 22 Sprachverzeichnissen |
| **Versionierung** | aktiv (Schema `0.2.0.<Patch>`, Dateien unten) |

Prüfung (PowerShell im Projektordner):

```bash
git remote -v
git status -sb
Get-Content VERSION
```

Wenn `origin` auf `WPreier/PPCWeb` zeigt und `main...origin/main` ohne „ahead/behind“ ist, sind lokal und GitHub synchron.

**Hinweis:** Ein verschachtelter Ordner `PPCWeb/PPCWeb/` (Duplikat durch Sync) gehört **nicht** zum Repo und steht in `.gitignore`. Arbeiten Sie immer im äußeren Projektordner mit `theweb/`, `VERSION` und `.git`.

---

## 1. Was ist dieses Projekt?

Statische Website (HTML / CSS / JS) für **https://ppc.at** – persönlicher IT-Dienstleister (Administration, Security) in Ostösterreich.

- Reines statisches Ergebnis auf dem Webserver (kein Server-Framework, kein Node-Build)
- **22 europäische Sprachen** jeweils im eigenen ISO-639-1-Unterverzeichnis (`/<lang>/`), Deutsch (`de`) als Standard (`x-default`); Griechisch (`el`) und Bulgarisch (`bg`) vorerst ausgelassen – siehe [`docs/MEHRSPRACHIGKEIT.md`](docs/MEHRSPRACHIGKEIT.md)
- Reproduzierbare Erzeugung aus `i18n/*.json` per `go run ./scripts/build-site.go` für beide Designs (`theweb/` Classic und `theweb2/` Warm)
- Hell-/Dunkelmodus
- Kontakt per **Telefon**, **E-Mail** und **Kontaktformular** mit selbst gehostetem ALTCHA (`ppc-contact` → M-Con)

Inhaber / Ansprechpartner: **Ing. Wolfgang Preier** · `preier@ppc.at` · `+43 664 8585826`

---

## 2. Verzeichnisstruktur

```
PPCWeb/                          ← Projekt / Git-Repo
├── VERSION                      Aktuelle Versionsnummer (eine Zeile: 0.2.0.4)
├── CHANGELOG.md                 Alle Änderungen mit Datum & Version
├── DOKUMENTATION.md             Diese Datei
├── README.md                    Kurzüberblick
├── .gitignore
├── i18n/                        22 Sprachdateien (<lang>.json)
├── scripts/
│   └── build-site.go            Statischer Generator + Integritätsprüfung (Go Stdlib)
├── docs/                        Spezialdokumentationen (u. a. MEHRSPRACHIGKEIT.md)
├── server/                      Kontakt-Bridge (ppc-contact), Proxy-/systemd-Vorlagen
├── theweb/                      ← Document Root Classic (oder theweb2/ für Warm)
│   ├── index.html               Sprach-Weiterleitung & 22-Sprachen-Auswahl
│   ├── *.html                   Legacy-Redirects auf /<lang>/<seite> + Root-404
│   ├── robots.txt / sitemap.xml / humans.txt / site.webmanifest / .htaccess / _headers
│   ├── .well-known/security.txt
│   ├── assets/                  Gemeinsame CSS, JS (inkl. lang-redirect.js, ALTCHA), Bilder
│   ├── cs/ da/ de/ en/ es/ …    22 Sprachverzeichnisse (je 8 Seiten)
└── theweb2/                     ← Document Root Design „Warm“ (identische EU-22-Struktur)
```

| Datei / Ordner | Aufgabe |
|---|---|
| `theweb/` | Alles, was öffentlich ausgeliefert wird |
| `theweb/index.html` | Einstieg; Hero; Version im `<meta>` und Footer |
| `theweb/assets/css/style.css` | Gesamtes Styling (CSS-Variablen für Theme) |
| `theweb/assets/js/main.js` | Mobiles Menü, Light/Dark, `localStorage` |
| `theweb/.well-known/security.txt` | Offizieller Sicherheitskontakt (siehe unten) |
| `VERSION` | Maschinenlesbare Versionsnummer (nur im Repo) |
| `CHANGELOG.md` | Historie jeder Patch-Version (nur im Repo) |

### Was ist `.well-known` / `security.txt`?

Das ist **kein** geheimes Systemverzeichnis, sondern ein **Internet-Standard**:

- URL: `https://ppc.at/.well-known/security.txt`
- Inhalt: Wohin Sicherheitsforscher eine Lücke melden sollen (E-Mail, Telefon, Sprachen, Policy)
- Gehört zu den **Web-Dateien** und muss im Document Root liegen (bei uns also in `theweb/`)
- Für Besucher der normalen Website unsichtbar; Tools und Suchende erwarten genau diesen Pfad

### Weitere Profi-Dateien in `theweb/`

| Datei | Zweck |
|---|---|
| `robots.txt` | Suchmaschinen: was crawlen darf + Link zur Sitemap |
| `sitemap.xml` | Liste aller öffentlichen Seiten für Google & Co. |
| `humans.txt` | Menschliche Projektinfos (Autor, Kontakt) |
| `site.webmanifest` | Name, Farben, Icon (Browser / „Zum Home-Bildschirm“) |
| `assets/images/favicon.svg` | Browser-Tab-Icon |
| `404.html` | Freundliche Fehlerseite |
| `.htaccess` | Apache: Security-Header, Kompression, 404 (nur Apache) |

---

## 3. Versionierung

### Schema

```
0.1.1.<Patchnummer>
 │ │ │ └─ Patch: jede konkrete Änderung / Veröffentlichung (1, 2, 3, …)
 │ │ └─── festgehaltene Basis-Linie (Minor-Fix-Ebene)
 │ └───── Produktlinie 0.1
 └─────── Major 0 (Aufbau / Redesign-Phase)
```

Aktuell: **0.2.0.4** (Mehrsprachigkeit EU-22 mit eigenem `/<lang>/`-Verzeichnis in `theweb/` und `theweb2/`, Generator `scripts/build-site.go`)

### Wo steht die Version?

| Ort | Inhalt |
|---|---|
| `VERSION` | Nur die Nummer, z. B. `0.2.0.4` |
| Alle generierten HTML-Seiten (`theweb/`, `theweb2/`) | `<meta name="version" content="…">` und Footer (automatisch durch `build-site.go`) |
| `CHANGELOG.md` | Abschnitt `## [0.2.0.x] – JJJJ-MM-TT` |
| Git-Tag | `v0.2.0.4` |

### Neue Version veröffentlichen (Checkliste)

1. Texte in `i18n/<lang>.json` bzw. Templates/CSS/JS anpassen
2. In `VERSION` die Patchnummer erhöhen (z. B. `0.2.0.4` → `0.2.0.5`)
3. `go run ./scripts/build-site.go` ausführen (erzeugt und prüft alle 368 HTML-Seiten + Sitemaps)
4. In `CHANGELOG.md` neuen Abschnitt mit **Datum** und **Nummer** oben einfügen
5. Optional: diese Doku aktualisieren
6. Git committen, in `main` mergen, pushen und Tag `v0.2.0.x` setzen/pushen
7. **Inhalt von `theweb2/` (Warm) bzw. `theweb/` (Classic)** auf den Webserver deployen (siehe Abschnitt 5)

---

## 4. Design & Technik (Kurz)

### Farben (CSS-Variablen in `theweb/assets/css/style.css`)

- Hintergrund hell: `--bg` / warm: `--bg-warm`
- Text: `--text`, gedämpft: `--text-muted`
- Marken-Ink: `--ink` (Nachtblau)
- Akzent / CTA: `--accent` (Pinguin-Gelb)
- Dark Mode: `[data-theme="dark"]` setzt dieselben Variablen neu

### Interaktion

- Theme: Button im Header; Speicherung in `localStorage` (`theme`)
- Beim ersten Besuch: Systemeinstellung `prefers-color-scheme` berücksichtigen
- Mobiles Menü: Hamburger, schließt bei Link-Klick und Escape

### Schriften

Nunito über [Bunny Fonts](https://fonts.bunny.net) (Datenschutzhinweis im Impressum).

---

## 5. Deployment auf den eigenen Webserver

**Ausführliche Neuinstallation und Updates (inkl. Vollstack Seda/SeDat/M-Con/ppc-contact):**  
→ [`docs/INSTALL_PPCWEB.md`](docs/INSTALL_PPCWEB.md)

Kurzfassung (nur Website): Die Seite ist **fertig zum Hochladen** – keine Installation, kein `npm build`.

1. Lokal prüfen:
   ```bash
   cd theweb
   python -m http.server 8000
   ```
2. Per FTP/SFTP/Panel bzw. `rsync` **nur den Inhalt von `theweb/`** hochladen:
   - alle `*.html`
   - Ordner `assets/`
   - Ordner `.well-known/`
3. Document Root = Ordner, in dem `index.html` liegt (also der hochgeladene `theweb`-Inhalt)
4. Prüfen: Startseite, Telefon-Links, Dark Mode, Mobilmenü  
   und optional: `https://ppc.at/.well-known/security.txt`

**Tipp:** Nach dem Upload hart neu laden (Strg+F5).

Markdown-Dateien (`README`, `CHANGELOG`, …) gehören **nicht** auf den öffentlichen Document Root.

---

## 6. Inhalte pflegen – was wo ändern?

| Ziel | Datei |
|---|---|
| Startseite / Hero / CTA | `theweb/index.html` |
| Security-Leistungen | `theweb/security.html` |
| Administration | `theweb/administration.html` |
| Kundenliste | `theweb/referenzen.html` |
| Partner / Malama | `theweb/partner.html` |
| Telefon, E-Mail, Standort | `theweb/kontakt.html` (+ Footer auf allen Seiten) |
| Rechtliches | `theweb/impressum.html` |
| Farben, Abstände, Layout | `theweb/assets/css/style.css` |
| Menü / Theme-Verhalten | `theweb/assets/js/main.js` |
| Logo / Pinguin / Partnerlogo | `theweb/assets/images/` |
| Security-Kontakt | `theweb/.well-known/security.txt` |

**Telefonnummer ändern:** Suche in `theweb/` nach `+436648585826` und `+43 664 8585826`.

**Header/Footer:** In jeder HTML-Datei kopiert – Nav-Änderungen auf allen Seiten in `theweb/`.

---

## 7. Rechtliches & Sicherheit

- Impressum: Adresse Pilgersdorf, UID `ATU44653709`, Kontaktdaten
- Datenschutz: kein Formular, kein Marketing-Tracking; Theme nur lokal
- `.well-known/security.txt`: Kontakt für Sicherheitsmeldungen (Ablaufdatum beachten)

---

## 8. Git / Sicherung

- Änderungen versionieren: Commit mit aussagekräftiger Message
- Remote (GitHub): `https://github.com/WPreier/PPCWeb.git`
- Empfohlen: nach jeder Patch-Version committen **und** deployen
- ZIP-Sicherungen außerhalb des Repo-Ordners, z. B.  
  `..\PPCWeb_Backup_0.1.1.x_JJJJ-MM-TT.zip`

Siehe auch `README.md` und `CHANGELOG.md`.

---

## 9. Offene optionale Erweiterungen

- Porträtfoto „Ihr Ansprechpartner“ (noch kein Bild im Projekt)
- Logo als SVG (hell/dunkel) statt JPG
- Bilder weiter komprimieren / WebP
- Gemeinsame Header-/Footer-Includes

---

## 10. Schnellreferenz Versionen

| Version | Datum | Kurzbeschreibung |
|---|---|---|
| 0.2.0.4 | 2026-12-23 | Mehrsprachigkeit (22 EU-Sprachen in `/<lang>/`, ohne `el`/`bg`), Generator `scripts/build-site.go`, [`docs/MEHRSPRACHIGKEIT.md`](docs/MEHRSPRACHIGKEIT.md) |
| 0.2.0.3 | 2026-12-03 | CSP `worker-src … blob:` – ALTCHA hing bei „Wird geprüft…“ |
| 0.2.0.2 | 2026-12-03 | Proxy-Beispiele SeDat/Nginx/Apache für ALTCHA (`docs/PROXY_ALTCHA.md`) |
| 0.2.0.1 | 2026-12-03 | Neues Design „Warm“ in `theweb2/` ([`docs/DESIGN_WARM.md`](docs/DESIGN_WARM.md)) |
| 0.1.1.10 | 2026-12-03 | ppc-contact = tannbru-Sicherheitsfixes + Bridge-Sync-Prozess |
| 0.1.1.9 | 2026-12-03 | ALTCHA-Einbau-Doku für andere Websites |
| 0.1.1.8 | 2026-11-27 | Security-Header/CSP, Install-Dokus ppc-contact & PPCWeb-Server |
| 0.1.1.6 | 2026-11-25 | ALTCHA Challenge-Diagnose / API-Routing-Hinweis |
| 0.1.1.5 | 2026-11-25 | Kontaktformular + ALTCHA + M-Con-Bridge |
| 0.1.1.4 | 2026-11-22 | GitHub-Verbindung dokumentiert, Sync-Duplikat ignoriert |
| 0.1.1.3 | 2026-11-20 | Profi-Erweiterungen (SEO, security.txt, 404, …) |
| 0.1.1.2 | 2026-11-20 | Web-Dateien nach `theweb/` |
| 0.1.1.1 | 2026-11-20 | Redesign warm, Phone-first, Doku & Versionierung |
| 1.0.0 | 2026-11-20 | Erster Entwurf (altes Schema, abgelöst) |

Vollständige Details: [`CHANGELOG.md`](CHANGELOG.md)
