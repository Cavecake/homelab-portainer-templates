package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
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

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type Route struct {
	Upstream       string `json:"upstream"`
	HealthURL      string `json:"health_url"`
	MQTTTopic      string `json:"mqtt_topic"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	PollSeconds    int    `json:"poll_seconds"`
}

type Config struct {
	Routes map[string]Route `json:"routes"`
}

type WakeMessage struct {
	Service    string `json:"service"`
	Host       string `json:"host"`
	Upstream   string `json:"upstream"`
	RequestID  string `json:"request_id"`
	RequestedAt string `json:"requested_at"`
}

type WakeProxy struct {
	routes map[string]Route
	locks  map[string]chan struct{}
	mqtt   mqtt.Client
	client *http.Client
	qos    byte
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		resp, err := (&http.Client{Timeout: 2 * time.Second}).Get("http://127.0.0.1:8080/healthz")
		if err != nil {
			os.Exit(1)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		return
	}

	configPath := env("CONFIG_FILE", "/config/routes.json")
	raw, err := os.ReadFile(configPath)
	if err != nil {
		log.Fatalf("read config %s: %v", configPath, err)
	}
	var cfg Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		log.Fatalf("parse config: %v", err)
	}
	if len(cfg.Routes) == 0 {
		log.Fatal("no routes configured")
	}

	routes := make(map[string]Route, len(cfg.Routes))
	locks := make(map[string]chan struct{}, len(cfg.Routes))
	for host, route := range cfg.Routes {
		host = cleanHost(host)
		if host == "" {
			log.Fatal("route contains an empty hostname")
		}
		target, err := url.Parse(route.Upstream)
		if err != nil || target.Host == "" || (target.Scheme != "http" && target.Scheme != "https") {
			log.Fatalf("route %s has invalid upstream %q", host, route.Upstream)
		}
		if strings.TrimSpace(route.MQTTTopic) == "" {
			log.Fatalf("route %s has no mqtt_topic", host)
		}
		if route.HealthURL == "" {
			route.HealthURL = strings.TrimRight(route.Upstream, "/") + "/"
		}
		if _, err := url.ParseRequestURI(route.HealthURL); err != nil {
			log.Fatalf("route %s has invalid health_url: %v", host, err)
		}
		routes[host] = route
		lock := make(chan struct{}, 1)
		lock <- struct{}{}
		locks[host] = lock
	}

	broker := strings.TrimSpace(os.Getenv("MQTT_BROKER"))
	if broker == "" {
		log.Fatal("MQTT_BROKER is required (for example tcp://192.168.8.165:1883)")
	}
	qosValue := env("MQTT_QOS", "1")
	var qosInt int
	if _, err := fmt.Sscanf(qosValue, "%d", &qosInt); err != nil || qosInt < 0 || qosInt > 2 {
		log.Fatalf("MQTT_QOS must be 0, 1 or 2; got %q", qosValue)
	}
	clientID := env("MQTT_CLIENT_ID", "homelab-wake-proxy")
	opts := mqtt.NewClientOptions().
		AddBroker(broker).
		SetClientID(clientID).
		SetCleanSession(true).
		SetAutoReconnect(true).
		SetConnectRetry(true).
		SetConnectRetryInterval(5 * time.Second).
		SetConnectTimeout(10 * time.Second).
		SetKeepAlive(30 * time.Second)
	if username := os.Getenv("MQTT_USERNAME"); username != "" {
		opts.SetUsername(username)
	}
	if password := os.Getenv("MQTT_PASSWORD"); password != "" {
		opts.SetPassword(password)
	}
	opts.SetConnectionLostHandler(func(_ mqtt.Client, err error) {
		log.Printf("MQTT connection lost: %v", err)
	})
	mqttClient := mqtt.NewClient(opts)
	if token := mqttClient.Connect(); !token.WaitTimeout(20*time.Second) {
		log.Fatal("timed out connecting to MQTT broker")
	} else if token.Error() != nil {
		log.Fatalf("connect to MQTT broker: %v", token.Error())
	}
	log.Printf("connected to MQTT broker %s", broker)

	p := &WakeProxy{
		routes: routes,
		locks:  locks,
		mqtt:   mqttClient,
		qos:    byte(qosInt),
		client: &http.Client{Timeout: 5 * time.Second},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/", p.handle)
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	log.Printf("wake proxy listening on :8080 with %d routes", len(routes))
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func (p *WakeProxy) handle(w http.ResponseWriter, r *http.Request) {
	host := cleanHost(r.Host)
	route, ok := p.routes[host]
	if !ok {
		http.Error(w, "no wake-proxy route for host "+host, http.StatusMisdirectedRequest)
		return
	}
	target, _ := url.Parse(route.Upstream)

	lock := p.locks[host]
	select {
	case <-r.Context().Done():
		return
	case <-lock:
	}
	err := p.ensureReady(r.Context(), host, route)
	lock <- struct{}{}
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
	proxy.FlushInterval = -1 // do not buffer SSE or streamed model responses
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("proxy error host=%s: %v", host, err)
		http.Error(w, "upstream proxy error", http.StatusBadGateway)
	}
	proxy.ServeHTTP(w, r)
}

func (p *WakeProxy) ensureReady(ctx context.Context, host string, route Route) error {
	if ready(route.HealthURL, p.client) {
		return nil
	}
	if !p.mqtt.IsConnected() {
		return errors.New("MQTT broker is not connected")
	}

	requestID := randomID()
	message := WakeMessage{
		Service:     strings.Split(route.MQTTTopic, "/")[len(strings.Split(route.MQTTTopic, "/"))-1],
		Host:        host,
		Upstream:    route.Upstream,
		RequestID:   requestID,
		RequestedAt: time.Now().UTC().Format(time.RFC3339),
	}
	payload, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("encode MQTT wake message: %w", err)
	}
	token := p.mqtt.Publish(route.MQTTTopic, p.qos, false, payload)
	if !token.WaitTimeout(10 * time.Second) {
		return errors.New("timed out publishing MQTT wake message")
	}
	if token.Error() != nil {
		return fmt.Errorf("publish MQTT wake message: %w", token.Error())
	}
	log.Printf("wake requested host=%s topic=%s request_id=%s", host, route.MQTTTopic, requestID)

	timeout := route.TimeoutSeconds
	if timeout <= 0 {
		timeout = 600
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
		if ready(route.HealthURL, p.client) {
			log.Printf("upstream ready host=%s request_id=%s", host, requestID)
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return fmt.Errorf("timed out after %ds waiting for %s", timeout, route.HealthURL)
		case <-ticker.C:
		}
	}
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
		return strings.ToLower(strings.TrimSuffix(host, "."))
	}
	return strings.ToLower(strings.TrimSuffix(hostport, "."))
}

func randomID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
