# ALTCHA in andere Websites einbauen

Stand: **2026-12-03** · Bezug: PPCWeb [`VERSION`](../VERSION)  
Offizielle ALTCHA-Doku: https://altcha.org · Widget: https://github.com/altcha-org/altcha  
Go-Lib (wie in PPCWeb): https://github.com/altcha-org/altcha-lib-go  
**Reverse-Proxy (SeDat / Nginx / Apache):** [`PROXY_ALTCHA.md`](PROXY_ALTCHA.md)

Diese Anleitung beschreibt **wiederverwendbar**, wie das selbst gehostete ALTCHA-Captcha bei PPCWeb funktioniert und wie Sie es auf einer **anderen** Website nachbauen – ohne M-Con und ohne den gesamten `ppc-contact`-Stack.

PPCWeb-Implementierung zum Nachlesen:

| Rolle | Pfad |
|---|---|
| Widget + Formular | `theweb/kontakt.html` |
| Submit-JS | `theweb/assets/js/contact.js` |
| Vendored Widget | `theweb/assets/js/altcha.min.js` (ALTCHA 1.2.0) |
| Challenge + Verify | `server/contact-bridge/main.go` |
| Secret / Schwierigkeit | Config `altcha_secret`, `altcha_max_number` |

Architektur / Betrieb bei ppc.at: [`KONTAKTFORMULAR.md`](KONTAKTFORMULAR.md)

---

## 1. Prinzip (kurz)

ALTCHA ist ein **Proof-of-Work**-Captcha ohne Tracking-Cookies und ohne Drittanbieter-Call.

```
Browser                         Ihr Backend
───────                         ──────────
GET /api/altcha/challenge  →    CreateChallenge(secret) → JSON
Widget löst PoW
füllt input[name=altcha]
POST /api/… + Feld altcha  →    VerifySolution(payload, secret)
                                bei ok → Ihre Aktion (Mail, DB, …)
```

- Das **HMAC-Secret** liegt **nur** auf dem Server (nie im HTML/JS).
- Challenge und Verify müssen **dasselbe** Secret verwenden.
- Ideal: Website und API unter **derselben Origin** (`/api/…` per Reverse-Proxy).

---

## 2. Frontend (beliebige Seite)

### 2.1 Widget laden

Lokal (wie PPCWeb) oder per CDN:

```html
<!-- lokal: Datei aus theweb/assets/js/altcha.min.js kopieren -->
<script async defer src="/assets/js/altcha.min.js" type="module"></script>

<!-- oder CDN -->
<!--
<script async defer src="https://cdn.jsdelivr.net/npm/altcha@1.2.0/dist/altcha.min.js" type="module"></script>
-->
```

### 2.2 Widget im Formular

```html
<form id="contact-form">
  <label>Name <input name="name" required></label>
  <label>E-Mail <input name="email" type="email" required></label>
  <label>Nachricht <textarea name="message" required></textarea></label>

  <altcha-widget
    challengeurl="/api/altcha/challenge"
    name="altcha"
    language="de"
    hidelogo
    refetchonexpire
    strings='{"label":"Ich bin kein Bot","verifying":"Wird geprüft…","verified":"Geprüft","error":"Prüfung fehlgeschlagen"}'
  ></altcha-widget>

  <button type="submit">Senden</button>
  <p id="status" hidden></p>
</form>
```

Attribute:

| Attribut | Bedeutung |
|---|---|
| `challengeurl` | URL zum Challenge-Endpoint (relativ oder absolut) |
| `name` | Name des Hidden-Inputs (Standard sinnvoll: `altcha`) |
| `refetchonexpire` | neue Challenge nach Ablauf |

Das Widget legt nach erfolgreicher Prüfung ein Hidden-Feld `input[name="altcha"]` mit der Lösung an.

### 2.3 Submit-JS (Minimal)

```html
<script>
(() => {
  const form = document.getElementById('contact-form');
  const status = document.getElementById('status');
  if (!form) return;

  form.addEventListener('submit', async (ev) => {
    ev.preventDefault();
    const altcha = form.querySelector('input[name="altcha"]')?.value;
    if (!altcha) {
      status.hidden = false;
      status.textContent = 'Bitte zuerst die Bot-Prüfung abschließen.';
      return;
    }

    const res = await fetch('/api/contact', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      credentials: 'same-origin',
      body: JSON.stringify({
        name: form.name.value.trim(),
        email: form.email.value.trim(),
        message: form.message.value.trim(),
        altcha
      })
    });

    const data = await res.json().catch(() => ({}));
    status.hidden = false;
    if (!res.ok) {
      status.textContent = data.error === 'captcha_failed'
        ? 'Bot-Prüfung fehlgeschlagen – Seite neu laden.'
        : (data.error || 'Senden fehlgeschlagen');
      return;
    }
    form.reset();
    status.textContent = 'Danke, Nachricht angekommen.';
  });
})();
</script>
```

**Cross-Origin:** Wenn API auf anderer Domain liegt, `challengeurl` absolut setzen und CORS auf dem Challenge- und Submit-Endpoint erlauben.

---

## 3. Backend: Challenge + Verify

Secret erzeugen (einmalig):

```bash
openssl rand -hex 24
```

Mindestlänge bei PPCWeb: **16 Zeichen**. Secret nur in Env/Config, nicht ins Git (außer bewusst lokale Dev-Platzhalter).

### 3.1 Go (wie PPCWeb)

Modul:

```bash
go get github.com/altcha-org/altcha-lib-go@v0.2.2
```

Minimalbeispiel (`main.go`):

```go
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	altcha "github.com/altcha-org/altcha-lib-go"
)

func main() {
	secret := os.Getenv("ALTCHA_SECRET") // openssl rand -hex 24
	if len(secret) < 16 {
		log.Fatal("ALTCHA_SECRET missing or too short")
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/api/altcha/challenge", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		ch, err := altcha.CreateChallenge(altcha.ChallengeOptions{
			Algorithm: altcha.SHA256,
			HMACKey:   secret,
			MaxNumber: 100000, // höher = schwerer / langsamer
		})
		if err != nil {
			http.Error(w, "challenge failed", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(ch)
	})

	mux.HandleFunc("/api/contact", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			Name    string `json:"name"`
			Email   string `json:"email"`
			Message string `json:"message"`
			Altcha  string `json:"altcha"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid_json")
			return
		}
		ok, err := altcha.VerifySolution(body.Altcha, secret, true) // true = Einmalnutzung
		if err != nil || !ok {
			writeErr(w, http.StatusBadRequest, "captcha_failed")
			return
		}
		// hier: Mail senden, Ticket anlegen, …
		_ = body
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"status":"accepted"}`))
	})

	log.Println("listening on 127.0.0.1:8690")
	log.Fatal(http.ListenAndServe("127.0.0.1:8690", mux))
}

func writeErr(w http.ResponseWriter, code int, err string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err})
}
```

Referenzproduktion: `server/contact-bridge/main.go` (zusätzlich Rate-Limit, Honeypot, Origin-Check, M-Con).

### 3.2 Node.js (Minimal)

Paket: `@altcha/core` bzw. aktuelle Server-Lib laut https://altcha.org/docs (API kann je nach Major leicht abweichen – bei Zweifel Go-Beispiel oder PHP/Python aus der offiziellen Doku nehmen).

Pseudocode / typisches Muster:

```js
import express from 'express';
import { createChallenge, verifySolution } from 'altcha-lib'; // Paketname laut aktueller Doku

const secret = process.env.ALTCHA_SECRET;
const app = express();
app.use(express.json({ limit: '64kb' }));

app.get('/api/altcha/challenge', async (_req, res) => {
  const challenge = await createChallenge({
    hmacKey: secret,
    maxNumber: 100000,
  });
  res.set('Cache-Control', 'no-store');
  res.json(challenge);
});

app.post('/api/contact', async (req, res) => {
  const ok = await verifySolution(req.body.altcha, secret, true);
  if (!ok) return res.status(400).json({ error: 'captcha_failed' });
  // Mail / DB …
  res.status(202).json({ status: 'accepted' });
});

app.listen(8690, '127.0.0.1');
```

Vor dem Deploy Paketname und Funktionsnamen an die **aktuelle** ALTCHA-Server-Doku anpassen.

### 3.3 Andere Sprachen

Offizielle Server-Libs (PHP, Python, Java, …): https://altcha.org/docs/server-integration/  
Immer dasselbe Muster: **CreateChallenge** + **VerifySolution** mit demselben Key.

---

## 4. Reverse-Proxy / Routing

Öffentlich nur über TLS-Proxy; Backend auf Loopback.

Beispiel-Idee (beliebiger Proxy):

- `/*` → Static / App  
- `/api/altcha/challenge` und Ihr Submit-Pfad → Backend `127.0.0.1:8690`

Bei PPCWeb: SeDat Path-Prefix `/api/` → `http://127.0.0.1:8690` (siehe `server/deploy/sedat-ppc-snippet.toml`).

Challenge-URL im Browser testen:

```bash
curl -sS https://IHRE-DOMAIN/api/altcha/challenge | head -c 400
# Erwartung: JSON mit algorithm, challenge, salt, signature, maxNumber
# NICHT: HTML-404 der Static-Site
```

Lokal gegen das Backend:

```bash
curl -sS http://127.0.0.1:8690/api/altcha/challenge | head -c 400
```

---

## 5. Empfohlene Zusatzschutz (optional, wie PPCWeb)

ALTCHA allein reicht oft; Defense in Depth:

| Maßnahme | Idee |
|---|---|
| Honeypot-Feld | unsichtbares Feld; wenn gefüllt → still „ok“, keine Aktion |
| Mindestzeit | Formular erst nach z. B. 3 s akzeptieren |
| Rate-Limit | pro IP begrenzen |
| Origin-Check | nur erlaubte Frontends |
| Body-Limit | z. B. 64 KiB |

Umsetzung in PPCWeb: `contact.js` + `ppc-contact` (`form_min_seconds`, `website`-Honeypot, `rate_limit`, `allowed_origins`).

---

## 6. Schwierigkeit einstellen

| Parameter | Wirkung |
|---|---|
| `MaxNumber` / `altcha_max_number` | höher = mehr Arbeit für Bots und Nutzer |
| PPCWeb-Default | `100000` (Config), Dev oft niedriger |

Zu hoch → schlechte UX auf schwachen Geräten; zu niedrig → leichter für Bots.

---

## 7. Checkliste „läuft auf neuer Site“

- [ ] Secret ≥16 Zeichen, nur serverseitig  
- [ ] `GET /api/altcha/challenge` liefert JSON (`algorithm`, `challenge`, `signature`)  
- [ ] Widget `challengeurl` zeigt auf genau diesen Endpoint  
- [ ] Submit sendet `altcha` mit und Server ruft `VerifySolution` auf  
- [ ] Proxy/CORS: Browser sieht JSON, nicht Static-HTML  
- [ ] Nach Erfolg: eigene Aktion (Mail/DB); bei Fail: `captcha_failed`  

---

## 8. Was von PPCWeb kopieren – was nicht

| Kopieren / wiederverwenden | Nicht nötig für reines Captcha |
|---|---|
| `altcha.min.js` + Widget-Markup | M-Con, smtp-forward |
| Challenge-/Verify-Logik aus `main.go` | gesamter Mail-Stack |
| Idee Rate-Limit / Honeypot | SeDat/Seda-spezifische Pfade |

Lizenz / Abhängigkeiten: ALTCHA Open Source (siehe Upstream). PPCWeb-eigene Bridge-Dateien: Projektlizenz Proprietary – die **Idee und das Minimalbeispiel in dieser Doku** dürfen Sie in eigenen Projekten nachbauen; für Copy-Paste der PPC-Bridge den Repo-Kontext beachten.
