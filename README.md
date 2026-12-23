# PPCWeb – Penguin Power Communication

Statische Website für **Penguin Power Communication** ([ppc.at](https://ppc.at)).

Persönlicher IT-Dienstleister in Österreich: Administration und Security. Warmes Pinguin-Branding, Hell-/Dunkelmodus, Kontakt per Telefon und E-Mail.

**Aktuelle Version:** siehe Datei [`VERSION`](VERSION) (`0.2.0.4`, Schema `0.2.0.<Patchnummer>`)

**GitHub:** https://github.com/WPreier/PPCWeb · lokal unter `Meine Ablage\PPCNeu.2026\PPCWeb` (Remote `origin`)

**Mehrsprachigkeit (EU-22, `/<lang>/`-Struktur & Generator):** [`docs/MEHRSPRACHIGKEIT.md`](docs/MEHRSPRACHIGKEIT.md)  
**Neuinstallation / Update (Server):** [`docs/INSTALL_PPCWEB.md`](docs/INSTALL_PPCWEB.md)  
**ALTCHA in andere Sites:** [`docs/ALTCHA_EINBAU.md`](docs/ALTCHA_EINBAU.md)  
**Kontaktformular:** [`docs/KONTAKTFORMULAR.md`](docs/KONTAKTFORMULAR.md)  
**ppc-contact installieren / kmbhelp-Update:** [`docs/INSTALL_PPC_CONTACT.md`](docs/INSTALL_PPC_CONTACT.md)  
**tannbru ↔ ppc-contact Sync:** [`docs/BRIDGE_SYNC.md`](docs/BRIDGE_SYNC.md)  
**Proxy ALTCHA (SeDat/Nginx/Apache):** [`docs/PROXY_ALTCHA.md`](docs/PROXY_ALTCHA.md)  
**Security-Header:** [`docs/SECURITY_HEADERS.md`](docs/SECURITY_HEADERS.md)  
**Neues Design „Warm“ (`theweb2/`):** [`docs/DESIGN_WARM.md`](docs/DESIGN_WARM.md)

## Dokumentation

| Datei | Inhalt |
|---|---|
| [`docs/MEHRSPRACHIGKEIT.md`](docs/MEHRSPRACHIGKEIT.md) | 22 EU-Sprachen (`/<lang>/`), `i18n/*.json`, Generator `scripts/build-site.go`, SEO/hreflang |
| [`docs/INSTALL_PPCWEB.md`](docs/INSTALL_PPCWEB.md) | Neuer Server: installieren & updaten (Website + Vollstack) |
| [`docs/ALTCHA_EINBAU.md`](docs/ALTCHA_EINBAU.md) | ALTCHA-Captcha in andere Websites einbauen |
| [`docs/PROXY_ALTCHA.md`](docs/PROXY_ALTCHA.md) | SeDat / Nginx / Apache: `/api/` → ppc-contact |
| [`DOKUMENTATION.md`](DOKUMENTATION.md) | Aufbau, Pflege, Deploy, Checklisten |
| [`CHANGELOG.md`](CHANGELOG.md) | Alle Änderungen mit Datum und Versionsnummer |
| [`VERSION`](VERSION) | Aktuelle Versionsnummer (eine Zeile) |

## Features

- **22 europäische Sprachen** jeweils im eigenen ISO-639-1-Verzeichnis (`/<lang>/`, ohne Griechisch/Bulgarisch) mit Sprachumschalter & automatischer Spracherkennung
- Zwei vollständige Designs: `theweb/` (Classic) und `theweb2/` (Warm)
- Responsive Design, Light / Dark Theme
- Seiten pro Sprache: Start, Security, Administration, Referenzen, Partner, Kontakt (mit ALTCHA), Impressum/Datenschutz, 404
- Mehrsprachige `sitemap.xml` (154 URLs mit `hreflang`) und `.well-known/security.txt`

## Neue Patch-Version

1. Texte in `i18n/*.json` oder Code/Templates ändern  
2. `VERSION` erhöhen (z. B. `0.2.0.5`)  
3. `go run ./scripts/build-site.go` ausführen (baut & validiert `theweb/` + `theweb2/`)  
4. Eintrag in `CHANGELOG.md` mit Datum  
5. Commit / Merge in `main` / Tag / Deploy  

Details: [`DOKUMENTATION.md`](DOKUMENTATION.md)

## License

Proprietary – Penguin Power Communication / Ing. Wolfgang Preier
