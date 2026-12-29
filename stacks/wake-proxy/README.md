# Homelab Wake Proxy

A small HTTP reverse proxy that starts an offline service through Home Assistant, waits for its health endpoint, then forwards the original request. It is designed to sit behind Caddy.

## How it works

1. Caddy forwards a hostname to `wake-proxy:8080`, preserving the original Host header.
2. The proxy selects a route by hostname.
3. It checks the configured health URL.
4. If unavailable, it calls Home Assistant's `script.turn_on` service for the configured script entity.
5. It polls the health URL until ready or the timeout expires.
6. It forwards the original HTTP request to the upstream.

Concurrent requests for the same hostname share a per-host startup lock, so the HA script is not repeatedly called while the first request is waiting. The proxy does not shut services down.

## Deploy in Portainer

Create a Git-based stack:

- Repository: `https://github.com/Cavecake/homelab-portainer-templates`
- Reference: `refs/heads/main`
- Compose path: `stacks/wake-proxy/docker-compose.yml`
- Stack name: `wake-proxy`

Set these environment variables:

- `HA_URL`: Home Assistant base URL reachable from this Docker container, e.g. `http://192.168.8.165:8123` (adjust to your HA address).
- `HA_TOKEN`: Home Assistant long-lived access token. Create it in the HA user profile. Keep it secret.
- `CADDY_NETWORK`: optional; defaults to `caddy-web-ui_caddy-network`. Set it to the actual external Caddy proxy network name if different.

The stack builds a small Go image locally and joins the existing Caddy proxy network. It does not publish a host port.

## Configure routes

Create the host directory and copy the example:

```sh
sudo mkdir -p /opt/homelab/wake-proxy
sudo cp stacks/wake-proxy/routes.example.json /opt/homelab/wake-proxy/routes.json
sudo nano /opt/homelab/wake-proxy/routes.json
```

If Portainer's Git checkout is not present on the Docker host, download the example directly:

```sh
sudo mkdir -p /opt/homelab/wake-proxy
sudo curl -fsSL https://raw.githubusercontent.com/Cavecake/homelab-portainer-templates/main/stacks/wake-proxy/routes.example.json -o /opt/homelab/wake-proxy/routes.json
```

Edit every example hostname, upstream address, health URL and HA script entity. The example uses documentation-only addresses and is not deployable unchanged.

Example:

```json
{
  "routes": {
    "ollama.example.com": {
      "upstream": "http://192.168.8.231:11436",
      "health_url": "http://192.168.8.231:11436/api/tags",
      "ha_script": "script.wake_ollama",
      "timeout_seconds": 600,
      "poll_seconds": 3
    }
  }
}
```

The `upstream` must be the actual service URL reachable from the Docker host/network. `health_url` should return any HTTP 2xx or 3xx status when the service is ready. `ha_script` must be a Home Assistant script entity ID (for example `script.wake_ollama`). The script should start the VM/CT and may wait for Proxmox guest startup; the proxy separately waits for the application health endpoint.

After changing routes, restart/redeploy the stack so the read-only config mount is reloaded.

## Caddy configuration

For each hostname, create a Caddy Proxy Manager host that forwards to:

- Upstream host: `wake-proxy`
- Upstream port: `8080`
- Scheme: `http`

Caddy must preserve the incoming Host header (normal reverse-proxy behavior). Do not point Caddy directly at the sleeping upstream.

## OpenAI and Ollama API support

The proxy is protocol-transparent HTTP forwarding. It preserves request method, path, query, headers and body. It does not rewrite API paths or payloads. It supports:

- OpenAI-compatible endpoints such as `/v1/models`, `/v1/chat/completions`, `/v1/embeddings`.
- Ollama endpoints such as `/api/tags`, `/api/chat`, `/api/generate`.
- Streaming responses / Server-Sent Events (SSE), including streamed chat completions.

Point clients at the public Caddy hostname, e.g. `https://ollama.example.com/v1` for an OpenAI-compatible base URL, or `https://ollama.example.com` for native Ollama. Use the same API key/authentication your upstream expects; this proxy does not add authentication.

## Security and limitations

- Protect the public Caddy host with an access policy or firewall if the upstream API is not meant to be public. The proxy itself has no user authentication.
- The Home Assistant token is stored as a container environment variable. Use Portainer secrets where supported, or restrict Portainer access and backups.
- Only configure trusted hostnames in `routes.json`; unknown Host values receive HTTP 421.
- The health check currently uses HTTP GET. Choose a safe lightweight endpoint.
- A client that times out while the service is booting may disconnect; the service startup continues.
- No automatic shutdown/idle timer is implemented.
- Long-running model generation streams are passed through without buffering; the Go server has no write timeout.
