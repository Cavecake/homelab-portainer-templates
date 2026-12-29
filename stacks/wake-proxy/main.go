package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

type Route struct {
	Upstream       string `json:"upstream"`
	HealthURL      string `json:"health_url"`
	HAScript       string `json:"ha_script"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	PollSeconds    int    `json:"poll_seconds"`
}

type Config struct {
	Routes map[string]Route `json:"routes"`
}

type WakeProxy struct {
	routes map[string]Route
	locks  map[string]*sync.Mutex
	haURL  string
	token  string
	client *http.Client
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		resp, err := http.Get("http://127.0.0.1:8080/healthz")
		if err != nil || resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		resp.Body.Close()
		return
	}

	path := env("CONFIG_FILE", "/config/routes.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("read config %s: %v", path, err)
	}
	var cfg Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		log.Fatalf("parse config: %v", err)
	}
	if len(cfg.Routes) == 0 {
		log.Print("WARNING: no routes configured; create /config/routes.json")
	}

	p := &WakeProxy{
		routes: cfg.Routes,
		locks:  make(map[string]*sync.Mutex),
		haURL:  strings.TrimRight(os.Getenv("HA_URL"), "/"),
		token:  os.Getenv("HA_TOKEN"),
		client: &http.Client{Timeout: 5 * time.Second},
	}
	for host := range p.routes {
		p.locks[host] = &sync.Mutex{}
	}
	if p.haURL == "" || p.token == "" {
		log.Fatal("HA_URL and HA_TOKEN are required")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/", p.handle)
	srv := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 15 * time.Second}
	log.Print("wake proxy listening on :8080")
	log.Fatal(srv.ListenAndServe())
}

func (p *WakeProxy) handle(w http.ResponseWriter, r *http.Request) {
	host := cleanHost(r.Host)
	route, ok := p.routes[host]
	if !ok {
		http.Error(w, "no wake-proxy route for host "+host, http.StatusMisdirectedRequest)
		return
	}
	target, err := url.Parse(route.Upstream)
	if err != nil || target.Host == "" || (target.Scheme != "http" && target.Scheme != "https") {
		http.Error(w, "invalid upstream configuration", http.StatusBadGateway)
		return
	}

	lock := p.locks[host]
	lock.Lock()
	err = p.ensureReady(r.Context(), host, route)
	lock.Unlock()
	if err != nil {
		log.Printf("wake failed host=%s: %v", host, err)
		http.Error(w, "upstream did not become ready: "+err.Error(), http.StatusGatewayTimeout)
		return
	}

	proxy := httputil.NewSingleHostReverseProxy(target)
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.Host = target.Host
	}
	proxy.FlushInterval = -1 // stream SSE and Ollama responses immediately
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("proxy error host=%s: %v", host, err)
		http.Error(w, "upstream proxy error", http.StatusBadGateway)
	}
	proxy.ServeHTTP(w, r)
}

func (p *WakeProxy) ensureReady(ctx context.Context, host string, route Route) error {
	healthURL := route.HealthURL
	if healthURL == "" {
		healthURL = strings.TrimRight(route.Upstream, "/") + "/"
	}
	if ready(healthURL, p.client) {
		return nil
	}
	if route.HAScript == "" {
		return errors.New("service is offline and no ha_script is configured")
	}
	if err := p.startHomeAssistant(ctx, route.HAScript); err != nil {
		return err
	}
	timeout := route.TimeoutSeconds
	if timeout <= 0 {
		timeout = 300
	}
	poll := route.PollSeconds
	if poll <= 0 {
		poll = 3
	}
	deadline := time.NewTimer(time.Duration(timeout) * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(time.Duration(poll) * time.Second)
	defer ticker.Stop()
	for {
		if ready(healthURL, p.client) {
			log.Printf("upstream ready host=%s", host)
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return fmt.Errorf("timed out after %ds waiting for %s", timeout, healthURL)
		case <-ticker.C:
		}
	}
}

func (p *WakeProxy) startHomeAssistant(ctx context.Context, script string) error {
	if !strings.HasPrefix(script, "script.") {
		return fmt.Errorf("ha_script must be a script entity_id, got %q", script)
	}
	body, _ := json.Marshal(map[string]string{"entity_id": script})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.haURL+"/api/services/script/turn_on", strings.NewReader(string(body)))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+p.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("call Home Assistant: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Home Assistant returned HTTP %d", resp.StatusCode)
	}
	return nil
}

func ready(rawURL string, client *http.Client) bool {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return false
	}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 400
}

func cleanHost(hostport string) string {
	host, _, err := net.SplitHostPort(hostport)
	if err == nil {
		return strings.ToLower(host)
	}
	return strings.ToLower(strings.TrimSuffix(hostport, "."))
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
