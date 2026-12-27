# Homelab Portainer templates

Portainer App Templates for Raspberry Pi OS Lite (64-bit) and Docker Compose.

## Add to Portainer
Open **Settings → App Templates** and set the URL to:
`https://raw.githubusercontent.com/Cavecake/homelab-portainer-templates/main/templates.json`

The templates deploy fresh stacks with persistent bind mounts below `/opt/homelab`. They do not migrate existing data.

## Included stacks
- AdGuard Home — DNS 53 TCP/UDP; setup 3000; UI 8000.
- Caddy with INWX DNS-01 — HTTP/HTTPS 80 and 443.
- Dispatcharr — 9191.
- Home Assistant — host networking.
- llama-router — 8090, 8080, 11434.
- Music Assistant — host networking.
- Uptime Kuma — 3001.

## Variables
**Caddy:** Set `DOMAIN`, `INWX_USERNAME`, and `INWX_PASSWORD` in Portainer. The included Dockerfile builds Caddy with `github.com/caddy-dns/inwx`; DNS-01 validation avoids the need for inbound ACME challenge connections.

**llama-router:** Set a strong unique `LLAMA_ROUTER_ADMIN_PASSWORD`. Username defaults to `admin`; `APP_VERSION` defaults to `latest`.

## Notes
- AdGuard needs host port 53; disable any other DNS listener on the Pi first.
- Home Assistant and Music Assistant use host networking for LAN discovery.
- Music Assistant does not assume `/dev/snd` exists. Add a device mapping only if local audio hardware is required.
- Home Assistant is privileged for broad hardware access; review whether this is needed.
- Ensure adequate disk space before deploying. Backups and external storage mounts are intentionally left for a later step.
- Never commit real `.env` files, passwords, API keys, certificates, or private configuration.
