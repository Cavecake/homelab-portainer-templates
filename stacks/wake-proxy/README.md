# Homelab Wake Proxy

An HTTP reverse proxy that wakes offline services through MQTT/Home Assistant, waits until the application health endpoint responds, and then forwards the original request. It is designed to sit behind the existing Caddy Proxy Manager.

## Request flow

1. Caddy forwards the request to `wake-proxy:8080`, preserving the original Host header.
2. The proxy selects a route by hostname and checks its health URL.
3. If the service is offline, it publishes a non-retained MQTT message to the route's `mqtt_topic`.
4. A Home Assistant MQTT automation receives the message and starts the corresponding VM/CT through an existing HA script.
5. The proxy polls the application's health endpoint until ready or the configured timeout expires.
6. It forwards the original HTTP request, including method, path, query, headers and body.

Requests for the same hostname are serialized while waking, preventing repeated start messages. Requests for other hosts can proceed independently. The proxy never shuts services down.

## Deploy in Portainer

Create a Git-based stack:

- Repository: `https://github.com/Cavecake/homelab-portainer-templates`
- Reference: `refs/heads/main`
- Compose path: `stacks/wake-proxy/docker-compose.yml`
- Stack name: `wake-proxy`

Set these environment variables:

- `MQTT_BROKER`: broker address reachable from the container, e.g. `tcp://192.168.8.165:1883` (adjust to the actual Mosquitto address).
- `MQTT_USERNAME` and `MQTT_PASSWORD`: optional broker credentials, if authentication is enabled.
- `MQTT_CLIENT_ID`: optional; default `homelab-wake-proxy`. Must be unique on the broker.
- `MQTT_QOS`: optional 0, 1 or 2; default 1.
- `CADDY_NETWORK`: optional; defaults to `caddy-web-ui_caddy-network`. Set this to the actual external Caddy network name if different.

The stack builds a small Go image locally and joins the existing Caddy proxy network. It does not publish a host port.

## Configure routes

Create the host directory and copy the example:

```sh
sudo mkdir -p /opt/homelab/wake-proxy
sudo curl -fsSL https://raw.githubusercontent.com/Cavecake/homelab-portainer-templates/main/stacks/wake-proxy/routes.example.json -o /opt/homelab/wake-proxy/routes.json
sudo nano /opt/homelab/wake-proxy/routes.json
```

Edit every example hostname, upstream address, health URL and MQTT topic. The example uses documentation-only addresses and is not deployable unchanged.

Example using the always-on llama-router as the API upstream and a separate direct Ollama endpoint as the readiness check (replace the documentation IP with the real Ollama VM address):

```json
{
  "routes": {
    "ollama.example.com": {
      "upstream": "http://192.168.8.231:11436",
      "health_url": "http://192.0.2.20:11434/api/tags",
      "mqtt_topic": "homelab/wake/ollama",
      "timeout_seconds": 900,
      "poll_seconds": 5
    }
  }
}
```

The `upstream` and `health_url` must be reachable from the Docker network. They may intentionally be different: `upstream` is where the original request is sent (for example, your always-on llama-router), while `health_url` must check the actual sleeping backend that should trigger the wake action. Do not use an always-on router health endpoint as the wake check, or the proxy will consider the service ready and never publish MQTT. Use a lightweight endpoint that returns HTTP 2xx or 3xx only when the backend application is ready. For Ollama, `/api/tags` checks that the API is responding; it does not guarantee that a particular model is already loaded. Model loading happens after the API becomes available and may still take time.

## Home Assistant MQTT automations

A sample is provided in `home-assistant-automation.yaml`. Add the automations in Home Assistant and adjust the script entity IDs to your existing scripts.

The default topics are:

- `homelab/wake/ollama` -> `script.wake_ollama`
- `homelab/wake/jellyfin` -> `script.wake_jellyfin`

The proxy publishes a JSON payload containing `service`, `host`, `upstream`, `request_id` and `requested_at`. The automation should trigger by topic; it does not need to parse the payload.

Ensure the MQTT integration is connected to the same Mosquitto broker and that the broker ACL permits the proxy client to publish to the configured topics.

## Caddy Proxy Manager

For each hostname, create a proxy host forwarding to:

- Upstream host: `wake-proxy`
- Upstream port: `8080`
- Scheme: `http`

Caddy must preserve the incoming Host header (normal reverse-proxy behavior). Do not point Caddy directly at the sleeping upstream.

## OpenAI-compatible and Ollama API support

The proxy forwards HTTP transparently and does not rewrite API paths or payloads. It supports:

- OpenAI-compatible endpoints such as `/v1/models`, `/v1/chat/completions`, and `/v1/embeddings`.
- Ollama endpoints such as `/api/tags`, `/api/chat`, and `/api/generate`.
- Streaming responses and Server-Sent Events (SSE); response flushing is enabled.

Use the public Caddy hostname as the API base URL. Authentication is passed through but not added by this proxy.

## Security and operational notes

- Protect public Caddy hosts with an access policy or firewall if the API is not meant to be public. The proxy itself does not authenticate users.
- Restrict MQTT credentials to the required publish topics where broker ACLs are available.
- Do not use retained MQTT messages for wake commands; this proxy always publishes with retain=false.
- The MQTT broker must be reachable when the proxy starts. The MQTT client automatically reconnects after later connection loss.
- The health endpoint is polled with HTTP GET and a 5-second request timeout.
- The proxy has no write timeout so long-lived model streams are not cut off by the server.
- A client may time out during a long VM boot; in that case its HTTP request ends, but the MQTT wake and VM startup continue.
- No automatic shutdown or idle timer is implemented.
