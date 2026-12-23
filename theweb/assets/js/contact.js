(() => {
  const form = document.getElementById('contact-form');
  if (!form) return;

  const defaults = {
    privacy_unchecked: 'Bitte der Datenschutzhinweis-Zustimmung zustimmen.',
    altcha_incomplete: 'Bitte die Bot-Prüfung abschließen (Häkchen setzen / warten bis „Geprüft“).',
    sending: 'Wird gesendet …',
    sent_ok: 'Danke! Ihre Nachricht ist eingegangen. Wir melden uns persönlich.',
    network_error: 'Netzwerkfehler. Bitte Verbindung prüfen oder anrufen.',
    send_failed_generic: 'Senden fehlgeschlagen. Bitte später erneut versuchen.',
    err_captcha_failed: 'Bot-Prüfung fehlgeschlagen. Bitte Seite neu laden und erneut versuchen.',
    err_rate_limited: 'Zu viele Versuche. Bitte kurz warten.',
    err_too_fast: 'Bitte etwas langsamer absenden.',
    err_form_expired: 'Das Formular ist abgelaufen. Bitte Seite neu laden.',
    err_privacy_required: 'Datenzustimmung erforderlich.',
    err_send_failed: 'Versand vorübergehend nicht möglich. Bitte anrufen oder E-Mail schreiben.',
    err_invalid_email: 'Bitte eine gültige E-Mail-Adresse angeben.',
    err_invalid_message: 'Bitte eine Nachricht eingeben.',
    err_invalid_name: 'Bitte Ihren Namen angeben.',
    err_forbidden: 'Anfrage von dieser Origin nicht erlaubt (allowed_origins).',
    help_http_prefix: 'Bot-Prüfung: Challenge-API antwortet mit HTTP ',
    help_http_suffix: '. Bitte prüfen: ppc-contact läuft? SeDat routet /api/ → 127.0.0.1:8690?',
    help_not_json: 'Bot-Prüfung: /api/altcha/challenge liefert kein JSON (vermutlich 404 von Seda). SeDat-Pfad /api/ fehlt oder zeigt noch auf Static.',
    help_incomplete_json: 'Bot-Prüfung: Challenge-JSON unvollständig. ppc-contact/ALTCHA-Konfiguration prüfen.',
    help_unreachable: 'Bot-Prüfung: /api/altcha/challenge nicht erreichbar (Netzwerk).'
  };

  let i18n = defaults;
  const i18nEl = document.getElementById('contact-i18n');
  if (i18nEl && i18nEl.textContent) {
    try {
      i18n = Object.assign({}, defaults, JSON.parse(i18nEl.textContent));
    } catch (e) {}
  }

  const statusEl = document.getElementById('contact-status');
  const helpEl = document.getElementById('altcha-help');
  const submitBtn = document.getElementById('contact-submit');
  const issuedAt = document.getElementById('issued_at');
  issuedAt.value = String(Math.floor(Date.now() / 1000));

  const setStatus = (msg, kind) => {
    statusEl.textContent = msg || '';
    statusEl.dataset.kind = kind || '';
    statusEl.hidden = !msg;
  };

  const setHelp = (msg) => {
    if (!helpEl) return;
    helpEl.textContent = msg || '';
    helpEl.hidden = !msg;
  };

  // Frühdiagnose: ohne erreichbare Challenge schlägt ALTCHA immer fehl.
  (async () => {
    try {
      const res = await fetch('/api/altcha/challenge', {
        method: 'GET',
        headers: { Accept: 'application/json' },
        credentials: 'same-origin',
        cache: 'no-store'
      });
      const ct = (res.headers.get('content-type') || '').toLowerCase();
      if (!res.ok) {
        setHelp(i18n.help_http_prefix + res.status + i18n.help_http_suffix);
        return;
      }
      if (!ct.includes('application/json')) {
        setHelp(i18n.help_not_json);
        return;
      }
      const data = await res.json();
      if (!data.algorithm || !data.challenge || !data.signature) {
        setHelp(i18n.help_incomplete_json);
        return;
      }
      setHelp('');
    } catch (e) {
      setHelp(i18n.help_unreachable);
    }
  })();

  form.addEventListener('submit', async (ev) => {
    ev.preventDefault();
    setStatus('', '');

    if (!form.reportValidity()) return;

    const privacy = form.querySelector('#privacy');
    if (!privacy.checked) {
      setStatus(i18n.privacy_unchecked, 'error');
      return;
    }

    const altchaInput = form.querySelector('input[name="altcha"]');
    if (!altchaInput || !altchaInput.value) {
      setStatus(i18n.altcha_incomplete, 'error');
      return;
    }

    const payload = {
      name: form.name.value.trim(),
      email: form.email.value.trim(),
      phone: form.phone.value.trim(),
      topic: form.topic.value,
      message: form.message.value.trim(),
      privacy: true,
      website: form.website.value,
      altcha: altchaInput.value,
      issued_at: Number(issuedAt.value || 0)
    };

    submitBtn.disabled = true;
    setStatus(i18n.sending, 'info');

    try {
      const res = await fetch('/api/contact', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
        body: JSON.stringify(payload),
        credentials: 'same-origin'
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        const map = {
          captcha_failed: i18n.err_captcha_failed,
          rate_limited: i18n.err_rate_limited,
          too_fast: i18n.err_too_fast,
          form_expired: i18n.err_form_expired,
          privacy_required: i18n.err_privacy_required,
          send_failed: i18n.err_send_failed,
          invalid_email: i18n.err_invalid_email,
          invalid_message: i18n.err_invalid_message,
          invalid_name: i18n.err_invalid_name,
          forbidden: i18n.err_forbidden
        };
        setStatus(map[data.error] || i18n.send_failed_generic, 'error');
        submitBtn.disabled = false;
        return;
      }
      form.reset();
      issuedAt.value = String(Math.floor(Date.now() / 1000));
      setStatus(i18n.sent_ok, 'ok');
      submitBtn.disabled = false;
    } catch (err) {
      setStatus(i18n.network_error, 'error');
      submitBtn.disabled = false;
    }
  });
})();
