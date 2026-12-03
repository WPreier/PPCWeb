# Reverse-Proxy für ALTCHA / ppc-contact (SeDat · Nginx · Apache)

Stand: **2026-12-03** · PPCWeb **0.2.0.3**

Damit ALTCHA und das Kontaktformular funktionieren, muss der öffentliche
Webserver **`/api/`** an **ppc-contact** (`127.0.0.1:8690`) weiterleiten.
Alles andere (HTML/CSS/JS) bleibt die Static-Site (Seda oder Document Root).

```
https://Ihre-Domain/
   ├── /*              → Static (Seda / Document Root)
   └── /api/*          → http://127.0.0.1:8690   (ppc-contact)
         ├── GET  /api/altcha/challenge
         └── POST /api/contact
```

**Fertige Beispiel-Dateien:** [`server/deploy/proxy/`](../server/deploy/proxy/)

| Datei | Ziel |
|---|---|
| [`sedat-ppc-altcha.toml`](../server/deploy/proxy/sedat-ppc-altcha.toml) | SeDat (empfohlen für ppc.at / kmbhelp) |
| [`nginx-ppc-altcha.conf`](../server/deploy/proxy/nginx-ppc-altcha.conf) | Nginx |
| [`apache-ppc-altcha.conf`](../server/deploy/proxy/apache-ppc-altcha.conf) | Apache `httpd` / `mod_proxy` |

---

## 1. Anforderungen (alle Proxies)

| Anforderung | Warum |
|---|---|
| Path `/api/` → `127.0.0.1:8690` | Widget lädt Challenge; Formular POSTet hier |
| Antwort = **JSON**, nicht HTML-404 | sonst „Prüfung fehlgeschlagen“ |
| Body-Limit ≥ ~64 KiB für `/api/contact` | Bridge-Limit; Proxy darf nicht kleiner sein |
| TLS nur am Edge | ppc-contact nur Loopback |
| Ports `8687`/`8688`/`8690` **nicht** öffentlich | M-Con / Bridge |
| `Host` / Client-IP sinnvoll setzen | Origin-Check + Rate-Limit |

Frontend erwartet relative URLs (`challengeurl="/api/altcha/challenge"`).  
CSP `connect-src 'self'` in `theweb/.htaccess` erlaubt Same-Origin-API – passt.

---

## 2. Client-IP: PROXY vs. `X-Real-IP`

ppc-contact (ab 0.1.1.10 / tannbru-Fixes):

| Setup | `trust_real_ip` in `/etc/ppc-contact/config.yaml` |
|---|---|
| **SeDat** mit `proxy_protocol.outbound = "v2"` | `false` (Default) – echte IP kommt per PROXY |
| **Nginx/Apache** ohne PROXY zum Backend | `true` – nur wenn Peer Loopback ist, wird `X-Real-IP` gelesen |
| Blindes Vertrauen auf Client-Header | **nie** – Spoofing |

---

## 3. SeDat (kmbhelp / ppc.at)

Vollständiger Ausschnitt: `server/deploy/proxy/sedat-ppc-altcha.toml`

Wichtig:

1. Pro Host **zwei** Path-Einträge: zuerst (oder zusätzlich) `prefix = "/api/"`, dann `prefix = "/"`.
2. SeDat wählt typischerweise den **längsten** passenden Prefix – `/api/` vor `/` halten.
3. Upstream API: `http://127.0.0.1:8690`
4. Upstream Static: Seda, z. B. `http://127.0.0.1:9080`
5. `proxy_protocol.outbound = "v2"` → Seda **und** ppc-contact erhalten PROXY (beide können das).
6. `limits.max_body_bytes` mindestens `65536` (besser etwas höher, z. B. 1 MiB global).

Validieren / Reload laut SeDat-Doku:

```bash
sedat --config /etc/sedat/sedat.toml --validate
# Admin-Socket reload laut docs/OPERATIONS.md
```

Test:

```bash
curl -sS http://127.0.0.1:8690/api/altcha/challenge | head -c 200
curl -sS -D- https://ppc.at/api/altcha/challenge | head -c 200
# Content-Type: application/json …
```

Upstream-Referenz: https://github.com/WPreier/sedat (`docs/CONFIG.md`).

---

## 4. Nginx

Datei: `server/deploy/proxy/nginx-ppc-altcha.conf`

Kern:

```nginx
location /api/ {
    proxy_pass http://127.0.0.1:8690;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    client_max_body_size 64k;
    proxy_request_buffering on;
}
```

- Static separat (`root` / `try_files` oder anderer `location /`).
- In ppc-contact: `trust_real_ip: true` (Nginx auf derselben Maschine, Loopback zum Backend).
- TLS: `listen 443 ssl http2;` + Zertifikate; HTTP→HTTPS Redirect.

```bash
sudo nginx -t && sudo systemctl reload nginx
```

---

## 5. Apache (`mod_proxy`)

Datei: `server/deploy/proxy/apache-ppc-altcha.conf`

Module: `proxy`, `proxy_http`, `headers`, `ssl` (und ggf. `rewrite`).

```apache
ProxyPreserveHost On
ProxyRequests Off
RequestHeader set X-Real-IP %{REMOTE_ADDR}s
RequestHeader set X-Forwarded-Proto "https" env=HTTPS

ProxyPass        /api/ http://127.0.0.1:8690/api/
ProxyPassReverse /api/ http://127.0.0.1:8690/api/

# Optional Body-Limit (mod_security / LimitRequestBody)
LimitRequestBody 65536
```

- Document Root = Inhalt von `theweb/` (ohne Repo-Markdown).
- `.htaccess` liefert Security-Header für Static; API-Antworten kommen von ppc-contact.
- ppc-contact: `trust_real_ip: true` bei lokalem Proxy.

```bash
sudo apachectl configtest && sudo systemctl reload apache2   # oder httpd
```

---

## 6. Smoke-Tests (Checkliste)

- [ ] `curl http://127.0.0.1:8690/healthz` → `ok`
- [ ] `curl http://127.0.0.1:8690/api/altcha/challenge` → JSON mit `algorithm`, `challenge`, `signature` (oft auch `expires`)
- [ ] `curl -D- https://DOMAIN/api/altcha/challenge` → **JSON**, nicht HTML
- [ ] Browser F12 → Network: Challenge `200` + `application/json`
- [ ] Kontaktformular: ALTCHA „Geprüft“, Absenden → Mail

### Typischer Fehler

| Symptom | Ursache | Fix |
|---|---|---|
| Challenge liefert HTML/404 | `/api/` zeigt auf Static | Prefix auf `:8690` |
| Widget hängt bei „Wird geprüft…“ trotz Challenge `200` | CSP blockiert `blob:`-Worker | CSP: `worker-src 'self' blob:` (Meta + ggf. Nginx/`add_header`) |
| `forbidden` beim POST | Origin fehlt in `allowed_origins` | Config ppc-contact |
| Rate-Limit alle Clients gleich | IP immer `127.0.0.1` | PROXY oder `trust_real_ip: true` |

---

## 7. Verwandte Doku

- ppc-contact Install/Update: [`INSTALL_PPC_CONTACT.md`](INSTALL_PPC_CONTACT.md)
- Architektur Kontakt: [`KONTAKTFORMULAR.md`](KONTAKTFORMULAR.md)
- ALTCHA Frontend: [`ALTCHA_EINBAU.md`](ALTCHA_EINBAU.md)
- ppc-contact Config: `server/contact-bridge/config.example.yaml`
