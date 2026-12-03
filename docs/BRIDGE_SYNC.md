# Bridge-Sync: tannbru ↔ PPCWeb ppc-contact

Stand: **2026-12-03** · PPCWeb **0.1.1.10** · Referenz tannbru **0.1.0.2**

Ziel: Sicherheits- und Stabilitätsfixes aus dem wiederverwendbaren Dienst
[`tannbru`](https://github.com/WPreier/tannbru) **prüfen** und nach **expliziter Rücksprache**
in PPCWeb `server/contact-bridge` (Binary `ppc-contact`) übernehmen – nie blind auto-mergen.

---

## 1. Rollen

| Repo | Pfad | Binary | Zweck |
|---|---|---|---|
| **tannbru** | `contact/` | `tannbru-contact` | generische Bridge (Upstream für Fixes) |
| **PPCWeb** | `server/contact-bridge/` | `ppc-contact` | ppc.at-spezifische Instanz |

**Regel:** tannbru ist die **Referenz-Implementierung** für gemeinsame Logik
(Origin, Client-IP, ALTCHA-Expiry, Rate-Limit, E-Mail-Validierung, PROXY).  
PPCWeb behält eigene Defaults (`site_name`, Tags, Subject-Prefix, systemd-Pfade, Docs).

---

## 2. Was wird synchron gehalten (Shared Core)

Diese Bereiche sollen inhaltlich gleich bleiben (Namen/Defaults dürfen PPC-spezifisch sein):

1. PROXY Protocol Listener + `ConnContext`
2. `trust_real_ip` + sicheres `clientIP` (kein blindes `X-Real-IP`)
3. Strenges `originOK` (Origin **oder** passender Referer, sonst ablehnen)
4. ALTCHA `Expires` aus `altcha_expires_seconds`
5. Token-Bucket (`rps`/`burst`) **und** Fenster (`per_ip_max`) + Prune
6. E-Mail: nackte Adresse (`ParseAddress` + `EqualFold`), normalisiert an M-Con
7. HTML-Mail: Zeilenumbrüche → `<br>`
8. OPTIONS auf Challenge + Contact, `/version`, konfigurierbare Topics/Tags/Metadata

**Nicht** 1:1 kopieren:

- Modulpfad, Binary-Name, systemd Unit, Config-Pfade `/etc/ppc-contact`
- PPC-Defaults (`ppc.at`, `[PPCWeb]`, Tags `ppcweb`)
- Website-Frontend unter `theweb/`

---

## 3. Pflichtprozess bei jedem tannbru-Update

### Schritt A – Prüfen (Agent oder Entwickler)

1. tannbru und PPCWeb lokal aktuell (`git fetch` / Pull).
2. Sync-Skript ausführen (erzeugt Diff + Checkliste, **ändert nichts**):

```powershell
# Von PPCWeb aus; Pfad zu tannbru anpassen falls nötig
.\scripts\check-bridge-sync.ps1
# oder:
.\scripts\check-bridge-sync.ps1 -TannbruRoot "C:\Users\Preier.PPC\Meine Ablage\tannbru"
```

3. Ausgabe lesen: Shared-Funktionen, go.mod-Abhängigkeiten, Changelog tannbru seit letztem Sync.

### Schritt B – Rücksprache (Pflicht)

Vor dem Portieren dem Nutzer eine kurze Zusammenfassung vorlegen:

- Welche tannbru-Version / Commits?
- Welche Shared-Fixes betroffen?
- Risiken für ppc.at (z. B. strengeres Origin → `forbidden`)?
- Config-Änderungen nötig (`trust_real_ip`, neue Keys)?

**Erst nach Zustimmung** implementieren.

### Schritt C – Implementieren (nur nach OK)

1. Shared-Logik in `server/contact-bridge/main.go` portieren  
2. `config.example.yaml` um neue Keys ergänzen (bestehende Prod-Config **nicht** überschreiben)  
3. `go.mod` / `go.sum` aktualisieren, lokal bauen  
4. `CHANGELOG.md` + `VERSION` (PPCWeb-Patch)  
5. In diesem Dokument „Letzter Sync“ aktualisieren  
6. Backup, Commit, Push – Deploy auf kmbhelp separat (siehe Install-Doku)

### Schritt D – Nie automatisch

- Kein Auto-Merge, kein CI-Bot, der Code überschreibt  
- Kein Überschreiben von `/etc/ppc-contact/config.yaml` auf dem Server  
- Secrets bleiben unberührt

---

## 4. Letzter Sync

| Feld | Wert |
|---|---|
| Datum | 2026-12-03 |
| tannbru | `0.1.0.2` (`fb37064`) |
| PPCWeb | `0.1.1.10` |
| Übernommen | PROXY, trust_real_ip, originOK, ALTCHA expires, Token-Bucket, E-Mail-Normalisierung, HTML-`<br>`, /version, site/topics/tags Config |
| Offen | — |

---

## 5. Smoke-Test nach Port

```bash
curl -sS http://127.0.0.1:8690/healthz
curl -sS http://127.0.0.1:8690/version
curl -sS http://127.0.0.1:8690/api/altcha/challenge | head -c 300
# Challenge-JSON muss "expires" enthalten
```

Formular auf https://ppc.at/kontakt.html testen (ALTCHA + Absenden).
