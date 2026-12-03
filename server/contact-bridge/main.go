// ppc-contact: Kontaktformular-Bridge für PPCWeb → M-Con
// Lauscht nur auf Loopback; SeDat proxied /api/* hierher.
// Sicherheits-/Verhaltensfixes ab 0.1.1.10 synchron zu tannbru 0.1.0.2
// (siehe docs/BRIDGE_SYNC.md).
package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/mail"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	altcha "github.com/altcha-org/altcha-lib-go"
	"github.com/pires/go-proxyproto"
	"gopkg.in/yaml.v3"
)

// Version wird per -ldflags gesetzt; Fallback aus Konstante.
var Version = "dev"

type Config struct {
	Listen            string   `yaml:"listen"`
	SiteName          string   `yaml:"site_name"`
	SubjectPrefix     string   `yaml:"subject_prefix"`
	AltchaSecret      string   `yaml:"altcha_secret"`
	AltchaMaxNumber   int      `yaml:"altcha_max_number"`
	AltchaExpiresSecs int      `yaml:"altcha_expires_seconds"`
	MCon              MConCfg  `yaml:"mcon"`
	AllowedTopics     []string `yaml:"allowed_topics"`
	RateLimit         RateCfg  `yaml:"rate_limit"`
	FormMinSeconds    int      `yaml:"form_min_seconds"`
	FormMaxSeconds    int      `yaml:"form_max_seconds"`
	AllowedOrigins    []string `yaml:"allowed_origins"`
	TrustRealIP       bool     `yaml:"trust_real_ip"`
}

type ctxProxyClient struct{}

type MConCfg struct {
	BaseURL        string            `yaml:"base_url"`
	KeyID          string            `yaml:"key_id"`
	HMACSecret     string            `yaml:"hmac_secret"`
	From           string            `yaml:"from"`
	To             []string          `yaml:"to"`
	Provider       string            `yaml:"provider"`
	TimeoutSeconds int               `yaml:"timeout_seconds"`
	Tags           []string          `yaml:"tags"`
	Metadata       map[string]string `yaml:"metadata"`
}

type RateCfg struct {
	RPS                float64 `yaml:"rps"`
	Burst              int     `yaml:"burst"`
	PerIPWindowSeconds int     `yaml:"per_ip_window_seconds"`
	PerIPMax           int     `yaml:"per_ip_max"`
}

type contactRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Topic    string `json:"topic"`
	Message  string `json:"message"`
	Privacy  bool   `json:"privacy"`
	Website  string `json:"website"` // honeypot
	Altcha   string `json:"altcha"`
	IssuedAt int64  `json:"issued_at"`
}

type ipBucket struct {
	times   []time.Time
	tokens  float64
	updated time.Time
}

func main() {
	cfgPath := flag.String("config", "", "Pfad zu config.yaml")
	showVersion := flag.Bool("version", false, "Version ausgeben")
	flag.Parse()
	if *showVersion {
		fmt.Println(Version)
		return
	}
	if *cfgPath == "" {
		*cfgPath = firstNonEmpty(os.Getenv("PPC_CONTACT_CONFIG"), os.Getenv("TANNBRU_CONTACT_CONFIG"))
	}
	if *cfgPath == "" {
		log.Fatal("config required: -config or PPC_CONTACT_CONFIG")
	}
	cfg, err := loadConfig(*cfgPath)
	if err != nil {
		log.Fatal(err)
	}
	applyEnvOverrides(&cfg)
	if err := validateConfig(cfg); err != nil {
		log.Fatal(err)
	}

	limiter := newIPLimiter(cfg.RateLimit)

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/version", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"version": Version, "service": "ppc-contact"})
	})
	mux.HandleFunc("/api/altcha/challenge", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			setCORS(w, cfg, r)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		setCORS(w, cfg, r)
		ch, err := newAltchaChallenge(cfg)
		if err != nil {
			log.Printf("altcha challenge: %v", err)
			http.Error(w, "challenge failed", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(ch)
	})
	mux.HandleFunc("/api/contact", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			setCORS(w, cfg, r)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		setCORS(w, cfg, r)
		if !originOK(cfg, r) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden"})
			return
		}
		ip := clientIP(r, cfg.TrustRealIP)
		if !limiter.allow(ip) {
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "rate_limited"})
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		var req contactRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
			return
		}
		if strings.TrimSpace(req.Website) != "" {
			writeJSON(w, http.StatusAccepted, map[string]string{"status": "accepted"})
			return
		}
		if !req.Privacy {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "privacy_required"})
			return
		}
		email, err := validateFields(cfg, req)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		req.Email = email
		now := time.Now().Unix()
		if req.IssuedAt <= 0 || now-req.IssuedAt < int64(cfg.FormMinSeconds) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "too_fast"})
			return
		}
		if now-req.IssuedAt > int64(cfg.FormMaxSeconds) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "form_expired"})
			return
		}
		ok, err := altcha.VerifySolution(req.Altcha, cfg.AltchaSecret, true)
		if err != nil || !ok {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "captcha_failed"})
			return
		}

		topic := safeTopic(cfg, req.Topic)
		prefix := cfg.SubjectPrefix
		if prefix == "" {
			prefix = "[PPCWeb]"
		}
		subject := fmt.Sprintf("%s %s – %s", prefix, topic, truncate(req.Name, 80))
		text := formatMail(cfg, req, ip)
		html := formatMailHTML(cfg, req)
		msgID, err := sendMCon(cfg, subject, text, html, req.Email)
		if err != nil {
			log.Printf("mcon send failed from %s: %v", ip, err)
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "send_failed"})
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]string{"status": "accepted", "id": msgID})
	})

	ln, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		log.Fatal(err)
	}
	ln = &proxyproto.Listener{Listener: ln}
	srv := &http.Server{
		Handler:           securityHeaders(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		ConnContext: func(ctx context.Context, c net.Conn) context.Context {
			if pc, ok := c.(*proxyproto.Conn); ok && pc.ProxyHeader() != nil {
				return context.WithValue(ctx, ctxProxyClient{}, true)
			}
			return ctx
		},
	}
	log.Printf("ppc-contact %s listening on %s (site=%s)", Version, cfg.Listen, cfg.SiteName)
	log.Fatal(srv.Serve(ln))
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func loadConfig(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var c Config
	if err := yaml.Unmarshal(b, &c); err != nil {
		return Config{}, err
	}
	if c.Listen == "" {
		c.Listen = "127.0.0.1:8690"
	}
	if c.SiteName == "" {
		c.SiteName = "ppc.at"
	}
	if c.SubjectPrefix == "" {
		c.SubjectPrefix = "[PPCWeb]"
	}
	if c.AltchaMaxNumber == 0 {
		c.AltchaMaxNumber = 100000
	}
	if c.AltchaExpiresSecs == 0 {
		c.AltchaExpiresSecs = 600
	}
	if c.FormMinSeconds == 0 {
		c.FormMinSeconds = 3
	}
	if c.FormMaxSeconds == 0 {
		c.FormMaxSeconds = 3600
	}
	if c.MCon.TimeoutSeconds == 0 {
		c.MCon.TimeoutSeconds = 15
	}
	if c.RateLimit.PerIPWindowSeconds == 0 {
		c.RateLimit.PerIPWindowSeconds = 60
	}
	if c.RateLimit.PerIPMax == 0 {
		c.RateLimit.PerIPMax = 5
	}
	if c.RateLimit.RPS > 0 && c.RateLimit.Burst <= 0 {
		c.RateLimit.Burst = 3
	}
	if len(c.MCon.Tags) == 0 {
		c.MCon.Tags = []string{"ppcweb", "contact"}
	}
	if c.MCon.Metadata == nil {
		c.MCon.Metadata = map[string]string{}
	}
	if _, ok := c.MCon.Metadata["form"]; !ok {
		c.MCon.Metadata["form"] = "kontakt"
	}
	if _, ok := c.MCon.Metadata["site"]; !ok {
		c.MCon.Metadata["site"] = c.SiteName
	}
	if len(c.AllowedTopics) == 0 {
		c.AllowedTopics = []string{"security", "administration", "rueckruf", "sonstiges"}
	}
	return c, nil
}

func applyEnvOverrides(c *Config) {
	if v := firstNonEmpty(os.Getenv("PPC_CONTACT_ALTCHA_SECRET"), os.Getenv("TANNBRU_ALTCHA_SECRET")); v != "" {
		c.AltchaSecret = v
	}
	if v := firstNonEmpty(os.Getenv("PPC_CONTACT_MCON_HMAC"), os.Getenv("TANNBRU_MCON_HMAC")); v != "" {
		c.MCon.HMACSecret = v
	}
	if v := firstNonEmpty(os.Getenv("PPC_CONTACT_MCON_URL"), os.Getenv("TANNBRU_MCON_URL")); v != "" {
		c.MCon.BaseURL = v
	}
}

func validateConfig(c Config) error {
	if len(c.AltchaSecret) < 16 {
		return fmt.Errorf("altcha_secret must be at least 16 characters")
	}
	if len(c.MCon.HMACSecret) < 16 {
		return fmt.Errorf("mcon.hmac_secret must be at least 16 characters")
	}
	if c.MCon.BaseURL == "" || c.MCon.KeyID == "" || c.MCon.From == "" || len(c.MCon.To) == 0 {
		return fmt.Errorf("mcon base_url, key_id, from and to are required")
	}
	host, _, err := net.SplitHostPort(c.Listen)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("listen must be loopback (got %s)", c.Listen)
	}
	return nil
}

func originOK(cfg Config, r *http.Request) bool {
	if len(cfg.AllowedOrigins) == 0 {
		return true
	}
	o := r.Header.Get("Origin")
	if o != "" {
		for _, a := range cfg.AllowedOrigins {
			if o == a {
				return true
			}
		}
		return false
	}
	ref := r.Header.Get("Referer")
	for _, a := range cfg.AllowedOrigins {
		if ref == a || strings.HasPrefix(ref, a+"/") || strings.HasPrefix(ref, a+"?") {
			return true
		}
	}
	return false
}

func setCORS(w http.ResponseWriter, cfg Config, r *http.Request) {
	o := r.Header.Get("Origin")
	if o == "" {
		return
	}
	allow := len(cfg.AllowedOrigins) == 0
	for _, a := range cfg.AllowedOrigins {
		if o == a {
			allow = true
			break
		}
	}
	if allow {
		w.Header().Set("Access-Control-Allow-Origin", o)
		w.Header().Set("Vary", "Origin")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	}
}

func validateFields(cfg Config, req contactRequest) (string, error) {
	name := strings.TrimSpace(req.Name)
	email := strings.TrimSpace(req.Email)
	msg := strings.TrimSpace(req.Message)
	if name == "" || len(name) > 120 {
		return "", fmt.Errorf("invalid_name")
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || len(email) > 200 || !strings.EqualFold(addr.Address, email) {
		return "", fmt.Errorf("invalid_email")
	}
	email = addr.Address
	if msg == "" || len(msg) > 5000 {
		return "", fmt.Errorf("invalid_message")
	}
	if len(req.Phone) > 40 {
		return "", fmt.Errorf("invalid_phone")
	}
	if strings.ContainsAny(name+req.Phone+req.Topic, "\r\n") {
		return "", fmt.Errorf("invalid_chars")
	}
	if req.Altcha == "" {
		return "", fmt.Errorf("captcha_required")
	}
	if len(cfg.AllowedTopics) > 0 {
		t := strings.TrimSpace(req.Topic)
		ok := false
		for _, a := range cfg.AllowedTopics {
			if t == a {
				ok = true
				break
			}
		}
		if !ok && t != "" {
			return "", fmt.Errorf("invalid_topic")
		}
	}
	return email, nil
}

func newAltchaChallenge(cfg Config) (altcha.Challenge, error) {
	exp := time.Now().Add(time.Duration(cfg.AltchaExpiresSecs) * time.Second)
	return altcha.CreateChallenge(altcha.ChallengeOptions{
		Algorithm: altcha.SHA256,
		HMACKey:   cfg.AltchaSecret,
		MaxNumber: int64(cfg.AltchaMaxNumber),
		Expires:   &exp,
	})
}

func safeTopic(cfg Config, t string) string {
	t = strings.TrimSpace(t)
	if t == "" {
		return "sonstiges"
	}
	if len(cfg.AllowedTopics) == 0 {
		if len(t) > 64 {
			return t[:64]
		}
		return t
	}
	for _, a := range cfg.AllowedTopics {
		if t == a {
			return t
		}
	}
	return "sonstiges"
}

func formatMail(cfg Config, req contactRequest, ip string) string {
	return fmt.Sprintf(
		"Neue Kontaktanfrage von %s\n\nName: %s\nE-Mail: %s\nTelefon: %s\nThema: %s\nIP: %s\nZeit: %s\n\nNachricht:\n%s\n",
		cfg.SiteName,
		strings.TrimSpace(req.Name),
		strings.TrimSpace(req.Email),
		strings.TrimSpace(req.Phone),
		safeTopic(cfg, req.Topic),
		ip,
		time.Now().Format(time.RFC3339),
		strings.TrimSpace(req.Message),
	)
}

func formatMailHTML(cfg Config, req contactRequest) string {
	esc := func(s string) string {
		r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
		return r.Replace(s)
	}
	msg := esc(strings.TrimSpace(req.Message))
	msg = strings.ReplaceAll(msg, "\r\n", "\n")
	msg = strings.ReplaceAll(msg, "\n", "<br>\n")
	return fmt.Sprintf(
		"<p><strong>Neue Kontaktanfrage</strong> (%s)</p><ul><li>Name: %s</li><li>E-Mail: %s</li><li>Telefon: %s</li><li>Thema: %s</li></ul><p>%s</p>",
		esc(cfg.SiteName),
		esc(strings.TrimSpace(req.Name)),
		esc(strings.TrimSpace(req.Email)),
		esc(strings.TrimSpace(req.Phone)),
		esc(safeTopic(cfg, req.Topic)),
		msg,
	)
}

func sendMCon(cfg Config, subject, text, html, replyTo string) (string, error) {
	bodyObj := map[string]any{
		"from":     cfg.MCon.From,
		"to":       cfg.MCon.To,
		"reply_to": replyTo,
		"subject":  subject,
		"text":     text,
		"html":     html,
		"tags":     cfg.MCon.Tags,
		"metadata": cfg.MCon.Metadata,
		"spam":     map[string]string{"hint": "website contact form"},
		"provider": cfg.MCon.Provider,
		"headers":  map[string]string{"X-PPC-Form": "kontakt"},
	}
	body, err := json.Marshal(bodyObj)
	if err != nil {
		return "", err
	}
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	nonce := randomNonce(16)
	path := "/v1/messages"
	sum := sha256.Sum256(body)
	canon := strings.Join([]string{"POST", path, ts, nonce, hex.EncodeToString(sum[:])}, "\n")
	mac := hmac.New(sha256.New, []byte(cfg.MCon.HMACSecret))
	_, _ = mac.Write([]byte(canon))
	sig := hex.EncodeToString(mac.Sum(nil))

	idem := "ppc-" + hex.EncodeToString(sum[:16]) + "-" + nonce[:8]
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(cfg.MCon.BaseURL, "/")+path, strings.NewReader(string(body)))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-MCon-Key", cfg.MCon.KeyID)
	req.Header.Set("X-MCon-Timestamp", ts)
	req.Header.Set("X-MCon-Nonce", nonce)
	req.Header.Set("X-MCon-Signature", sig)
	req.Header.Set("Idempotency-Key", idem)

	client := &http.Client{Timeout: time.Duration(cfg.MCon.TimeoutSeconds) * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode != http.StatusAccepted && res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("mcon status %d: %s", res.StatusCode, truncate(string(respBody), 200))
	}
	var parsed struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(respBody, &parsed)
	return parsed.ID, nil
}

func randomNonce(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func clientIP(r *http.Request, trustRealIP bool) string {
	host := remoteHost(r.RemoteAddr)
	if _, ok := r.Context().Value(ctxProxyClient{}).(bool); ok {
		return host
	}
	if trustRealIP {
		if peer := net.ParseIP(host); peer != nil && peer.IsLoopback() {
			if ip := singleIPHeader(r.Header.Get("X-Real-IP")); ip != "" {
				return ip
			}
		}
	}
	return host
}

func remoteHost(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	return host
}

func singleIPHeader(v string) string {
	v = strings.TrimSpace(v)
	if v == "" || strings.Contains(v, ",") {
		return ""
	}
	ip := net.ParseIP(v)
	if ip == nil {
		return ""
	}
	return ip.String()
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func newIPLimiter(cfg RateCfg) *ipLimiter {
	burst := cfg.Burst
	if cfg.RPS > 0 && burst < 1 {
		burst = 3
	}
	return &ipLimiter{
		window: time.Duration(cfg.PerIPWindowSeconds) * time.Second,
		max:    cfg.PerIPMax,
		rps:    cfg.RPS,
		burst:  burst,
		m:      map[string]*ipBucket{},
	}
}

type ipLimiter struct {
	mu     sync.Mutex
	window time.Duration
	max    int
	rps    float64
	burst  int
	m      map[string]*ipBucket
}

func (l *ipLimiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	l.prune(now)
	b := l.m[ip]
	if b == nil {
		start := float64(l.burst)
		if l.rps <= 0 {
			start = 0
		}
		b = &ipBucket{tokens: start, updated: now}
		l.m[ip] = b
	}
	cut := now.Add(-l.window)
	kept := b.times[:0]
	for _, t := range b.times {
		if t.After(cut) {
			kept = append(kept, t)
		}
	}
	b.times = kept
	if l.rps > 0 {
		refill(b, l.rps, l.burst, now)
		if b.tokens < 1 {
			return false
		}
	}
	if len(b.times) >= l.max {
		return false
	}
	if l.rps > 0 {
		b.tokens--
	}
	b.times = append(b.times, now)
	return true
}

func refill(b *ipBucket, rps float64, burst int, now time.Time) {
	elapsed := now.Sub(b.updated).Seconds()
	if elapsed > 0 {
		b.tokens += elapsed * rps
	}
	if b.tokens > float64(burst) {
		b.tokens = float64(burst)
	}
	b.updated = now
}

func (l *ipLimiter) prune(now time.Time) {
	cut := now.Add(-l.window)
	for ip, b := range l.m {
		fresh := false
		for _, t := range b.times {
			if t.After(cut) {
				fresh = true
				break
			}
		}
		idle := l.rps <= 0 || (b.tokens >= float64(l.burst) && b.updated.Before(cut))
		if !fresh && idle {
			delete(l.m, ip)
		}
	}
}
