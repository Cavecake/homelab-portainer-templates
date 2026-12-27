# Homelab Portainer templates

Public Portainer App Templates for a Raspberry Pi OS Lite (64-bit) Docker host.

## Add the template catalogue to Portainer

1. Open **Settings → App Templates**.
2. Set the App Templates URL to:

   `https://raw.githubusercontent.com/Cavecake/homelab-portainer-templates/main/templates.json`

3. Save and open **App Templates**. The stacks are grouped by service.

The catalogue points to Compose files in this repository. Deployments use fresh host directories below `/opt/homelab`; no existing application data is imported or migrated.

## Included stacks

| Stack | Host ports / network | Persistent host data |
|---|---|---|
| AdGuard Home | 53 TCP/UDP, 3000, 8000 | `/opt/homelab/adguard/{work,conf}` |
| Caddy | 80, 443 TCP/UDP | `/opt/homelab/caddy/{data,config}` |
| Dispatcharr | 9191 | `/opt/homelab/dispatcharr/data` |
| Home Assistant | Host networking | `/opt/homelab/homeassistant/config` |
| llama-router | 8090, 8080, 11434 | `/opt/homelab/llama-router/data` |
| Music Assistant | Host networking | `/opt/homelab/music-assistant/{data,music}` |
| Uptime Kuma | 3001 | `/opt/homelab/uptime-kuma/data` |

Docker creates missing bind-mount directories on the host. Ensure the Raspberry Pi has enough free disk space and that the listed ports are not already occupied before deploying.

## Required Portainer stack variables

### Caddy

Set these variables in the stack deployment form:

- `DOMAIN`: your public domain name.
- `INWX_USERNAME`: your INWX account username.
- `INWX_PASSWORD`: your INWX password.

The Caddy image is built from the included Dockerfile with `github.com/caddy-dns/inwx`. The Caddyfile uses DNS-01 validation; no inbound connection to the ACME challenge endpoint is needed. Credentials are supplied at deployment time and are not stored in this repository.

### llama-router

Set `LLAMA_ROUTER_ADMIN_PASSWORD` to a strong, unique password before deployment. The username defaults to `admin`; `APP_VERSION` defaults to `latest`.

## Notes

- All stacks use `Europe/Berlin` where the application supports a timezone setting.
- Music Assistant and Home Assistant use host networking for LAN discovery.
- The Music Assistant template does not assume that `/dev/snd` exists. If local audio hardware is required, add a suitable device mapping for the host.
- AdGuard binds DNS port 53. Disable or reconfigure any other DNS service already listening on the Pi before deployment.
- Home Assistant is configured as a privileged host-network container, matching a common supervised-hardware-access setup. Review the permissions if your installation does not need them.
- These are starter templates, not a backup or restore system. Backups and external storage mounts can be added separately.

## Security

Never commit `.env` files, API keys, passwords, certificates, or private configuration. The repository intentionally contains only public configuration and variable placeholders.
