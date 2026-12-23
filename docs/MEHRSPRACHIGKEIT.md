# Mehrsprachigkeit (EU-22) – PPCWeb

Stand: **2026-12-23** · Eingeführt in Version **0.2.0.4**

Die Website **ppc.at** ist mehrsprachig aufgebaut: Jede unterstützte Sprache besitzt ein eigenes Unterverzeichnis mit dem internationalen **ISO-639-1**-Kürzel (`/<lang>/`) – identisch in beiden Designs (`theweb/` Classic und `theweb2/` Warm).

---

## 1. Enthaltene Sprachen (22) & bewusst ausgelassene Sprachen (2)

Ausgangsbasis sind die 24 EU-Amtssprachen. **Griechisch (`el`)** und **Bulgarisch (`bg`)** wurden wegen der abweichenden Schriftsysteme (griechische bzw. kyrillische Schrift) derzeit bewusst ausgelassen, sodass alle **22 EU-Amtssprachen in lateinischer Schrift** enthalten sind:

| Kürzel | Sprache (Eigenname) | Deutsch | `og:locale` | Verzeichnis |
|---|---|---|---|---|
| `cs` | Čeština | Tschechisch | `cs_CZ` | `/cs/` |
| `da` | Dansk | Dänisch | `da_DK` | `/da/` |
| `de` | Deutsch *(Standard / `x-default`)* | Deutsch | `de_AT` | `/de/` |
| `en` | English | Englisch | `en_US` | `/en/` |
| `es` | Español | Spanisch | `es_ES` | `/es/` |
| `et` | Eesti | Estnisch | `et_EE` | `/et/` |
| `fi` | Suomi | Finnisch | `fi_FI` | `/fi/` |
| `fr` | Français | Französisch | `fr_FR` | `/fr/` |
| `ga` | Gaeilge | Irisch | `ga_IE` | `/ga/` |
| `hr` | Hrvatski | Kroatisch | `hr_HR` | `/hr/` |
| `hu` | Magyar | Ungarisch | `hu_HU` | `/hu/` |
| `it` | Italiano | Italienisch | `it_IT` | `/it/` |
| `lt` | Lietuvių | Litauisch | `lt_LT` | `/lt/` |
| `lv` | Latviešu | Lettisch | `lv_LV` | `/lv/` |
| `mt` | Malti | Maltesisch | `mt_MT` | `/mt/` |
| `nl` | Nederlands | Niederländisch | `nl_NL` | `/nl/` |
| `pl` | Polski | Polnisch | `pl_PL` | `/pl/` |
| `pt` | Português | Portugiesisch | `pt_PT` | `/pt/` |
| `ro` | Română | Rumänisch | `ro_RO` | `/ro/` |
| `sk` | Slovenčina | Slowakisch | `sk_SK` | `/sk/` |
| `sl` | Slovenščina | Slowenisch | `sl_SI` | `/sl/` |
| `sv` | Svenska | Schwedisch | `sv_SE` | `/sv/` |

**Ausgelassen (derzeit):**
- `el` – Griechisch (griechische Schrift)
- `bg` – Bulgarisch (kyrillische Schrift)

---

## 2. Verzeichnisstruktur (gilt für `theweb/` und `theweb2/`)

```text
PPCWeb/
├── VERSION                          ← 0.2.0.4
├── i18n/                            ← 22 Übersetzungsdateien (Quelle der Wahrheit)
│   ├── cs.json
│   ├── da.json
│   ├── de.json
│   └── … (alle 22 Kürzel)
├── scripts/
│   └── build-site.go                ← Statischer Generator + Integritätsprüfung (Go Stdlib)
└── theweb/  (bzw. theweb2/)         ← Auslieferbares Document Root
    ├── index.html                   ← Auto-Weiterleitung + klickbare 22-Sprachen-Übersicht
    ├── security.html                ← Legacy-Redirect → /<lang>/security.html
    ├── administration.html          ← Legacy-Redirect → /<lang>/administration.html
    ├── referenzen.html              ← Legacy-Redirect → /<lang>/referenzen.html
    ├── partner.html                 ← Legacy-Redirect → /<lang>/partner.html
    ├── kontakt.html                 ← Legacy-Redirect → /<lang>/kontakt.html
    ├── impressum.html               ← Legacy-Redirect → /<lang>/impressum.html (erhält #datenschutz)
    ├── 404.html                     ← Mehrsprachige Root-Fehlerseite mit allen 22 Links
    ├── sitemap.xml                  ← 154 URLs (22 × 7 Seiten) inkl. xhtml:link hreflang
    ├── robots.txt / humans.txt / site.webmanifest / .htaccess / _headers
    ├── .well-known/security.txt
    ├── assets/                      ← Einmal zentral geteilt (CSS, JS, Bilder, ALTCHA)
    │   ├── css/style.css
    │   ├── js/theme-init.js
    │   ├── js/lang-redirect.js      ← Spracherkennung & Weiterleitung für Root-Seiten
    │   ├── js/main.js               ← Menü, Theme, Sprachumschalter-Dropdown
    │   ├── js/contact.js            ← Kontaktformular + i18n-Status/Fehlermeldungen
    │   ├── js/altcha.min.js
    │   └── images/…
    ├── cs/                          ← 8 Seiten (index, security, administration, referenzen,
    │   └── …                           partner, kontakt, impressum, 404)
    ├── da/
    ├── de/
    └── … (insgesamt 22 Sprachverzeichnisse × 8 Seiten = 176 Dateien pro Theme)
```

**Vorteil der gemeinsamen Assets:** Bilder, Stylesheets, ALTCHA und JavaScript werden nur **einmal** unter `/assets/` gespeichert und aus allen Sprachordnern per `../assets/...` geladen – ideal für Seda (RAM-Cache) und Browser-Caching.

---

## 3. Sprachwahl, Weiterleitung & Kompatibilität bestehender URLs

1. **Aufruf von `/` (`index.html`):**
   - `assets/js/lang-redirect.js` prüft zuerst `localStorage.getItem('ppc_lang')` (explizite Wahl eines Nutzers über den Sprachumschalter).
   - Danach werden `navigator.languages` / `navigator.language` gegen die 22 unterstützten Kürzel abgeglichen (z. B. `fr-CH` → `fr`).
   - Falls keine Übereinstimmung gefunden wird, greift der Standard **`de`** (`/de/`).
   - Besucher ohne JavaScript werden per `<noscript><meta http-equiv="refresh" content="0; url=de/"></noscript>` weitergeleitet; Suchmaschinen und Besucher mit `/?choose=1` sehen die vollständige 22-Sprachen-Auswahlseite.
2. **Legacy-URLs im Root (`/kontakt.html`, `/impressum.html#datenschutz`, …):**
   - Bestehende Lesezeichen, externe Links und Suchmaschineneinträge bleiben funktionsfähig.
   - Die Root-Stubs leiten per `lang-redirect.js` (inkl. Erhalt von `location.hash`, z. B. `#datenschutz`) bzw. `<meta http-equiv="refresh">` auf `/<lang>/<seite>` weiter und verweisen per `<link rel="canonical">` auf `/de/<seite>`.
3. **Sprachumschalter im Header (`.lang-switcher`):**
   - Auf jeder Unterseite schaltet das Dropdown direkt auf die **entsprechende Seite** der gewünschten Sprache um (z. B. `/de/security.html` → `../en/security.html`).
   - Die gewählte Sprache wird lokal im Browser unter `localStorage['ppc_lang']` gespeichert (kein Cookie, keine Serverübermittlung – entsprechend im Datenschutztext erwähnt).

---

## 4. SEO (`hreflang`, Canonical, Sitemap, JSON-LD)

- Jede indexierbare Seite enthält:
  - `<html lang="<code>">`
  - `<link rel="canonical" href="https://ppc.at/<code>/...">`
  - Alle **22** `<link rel="alternate" hreflang="<l>" href="https://ppc.at/<l>/...">`
  - `<link rel="alternate" hreflang="x-default" href="https://ppc.at/de/...">`
  - Sprachspezifisches `og:locale`, `og:url`, `og:title`, `og:description`
- Auf jeder Sprach-Startseite (`/<code>/index.html`) enthält JSON-LD (`ProfessionalService`) zusätzlich `"inLanguage": "<code>"`.
- `sitemap.xml` nutzt den Namespace `xmlns:xhtml="http://www.w3.org/1999/xhtml"` und listet alle **154** öffentlichen URLs (22 Sprachen × 7 Seiten) jeweils mit allen `xhtml:link`-Alternativen.

---

## 5. Kontaktformular, ALTCHA & Backend (`ppc-contact`)

- **Keine Änderung am Server-Backend `ppc-contact` nötig:**
  - Die API-Endpunkte bleiben root-relativ (`/api/altcha/challenge`, `/api/contact`).
  - `allowed_origins` prüft nur den Origin (`https://ppc.at`, `https://www.ppc.at`), unabhängig vom Pfad `/<lang>/kontakt.html`.
  - Die technischen `<option value="...">`-Werte bleiben unverändert (`rueckruf`, `security`, `administration`, `sonstiges`), während die angezeigten Beschriftungen in jeder Sprache übersetzt sind.
- **ALTCHA & `contact.js` voll lokalisiert:**
  - Jedes `/<lang>/kontakt.html` setzt `<altcha-widget language="<code>" strings='{...}'>` in der jeweiligen Landessprache.
  - Die Status-, Fehler- und Diagnosemeldungen für `contact.js` stehen als CSP-sicherer JSON-Block `<script id="contact-i18n" type="application/json">` in der jeweiligen `kontakt.html`.
- **CSP unverändert sicher:** `worker-src 'self' blob:` bleibt auf allen 368 HTML-Seiten sowie in `.htaccess` und `_headers` aktiv.

---

## 6. Pflege & Neuerzeugung (Workflow)

Texte oder neue Patch-Versionen müssen **nicht** mehr manuell in Hunderten HTML-Dateien angepasst werden:

1. Texte in `i18n/<lang>.json` (oder Vorlagen in `scripts/build-site.go`) bearbeiten.
2. Bei einem Release `VERSION` erhöhen (z. B. `0.2.0.5`) und `CHANGELOG.md` ergänzen.
3. Generator + eingebaute Integritätsprüfung ausführen:
   ```bash
   go run ./scripts/build-site.go
   ```
   Der Generator (reine Go-Standardbibliothek, keine externen Module) erzeugt:
   - alle 22 Sprachordner × 8 Seiten + 8 Root-Dateien in `theweb/` (184 HTML-Dateien)
   - alle 22 Sprachordner × 8 Seiten + 8 Root-Dateien in `theweb2/` (184 HTML-Dateien)
   - beide `sitemap.xml`-Dateien (je 154 URLs)
   - und prüft automatisch alle internen Links/Assets, JSON-LD, `contact-i18n`, ALTCHA-Strings, Topics, CSP und Ausschluss von `el/`/`bg/`.

### Später weitere Sprachen (z. B. `el`, `bg`) ergänzen
1. Neue Datei `i18n/<code>.json` nach dem Schema von `i18n/de.json` anlegen.
2. Kürzel in `scripts/build-site.go` (`supportedLangs`) sowie in `theweb/assets/js/lang-redirect.js` und `theweb2/assets/js/lang-redirect.js` (`SUPPORTED`) eintragen (und ggf. aus der Verbot-Prüfung entfernen).
3. `go run ./scripts/build-site.go` ausführen.
