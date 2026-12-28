# Homelab Portainer templates

Portainer App Templates for Raspberry Pi OS Lite (64-bit) and Docker Compose.

## Add to Portainer

Open **Settings → App Templates** and set the URL to:

`https://raw.githubusercontent.com/Cavecake/homelab-portainer-templates/main/templates.json`

The catalogue uses Portainer's v3 format. Application data is stored below `/opt/homelab`.

## Included stacks

- AdGuard Home — DNS 53 TCP/UDP; setup 3000; UI 8000.
- Caddy Proxy Manager — web UI on 3000; managed Caddy uses HTTP/HTTPS 80 and 443.
- Dispatcharr — 9191.
- Home Assistant — host networking.
- Homelab Dashboard — 3003; discovers active Caddy hostnames automatically.
- llama-router — 8090, 8080, 11434.
- Music Assistant — host networking.
- Uptime Kuma — 3001.
- Homelab Backup — scheduled archive of `/opt/homelab`.

## Homelab Dashboard

Create **Homelab Dashboard** as a Git-based stack in Portainer:

- Repository: `https://github.com/Cavecake/homelab-portainer-templates`
- Reference: `refs/heads/main`
- Compose path: `stacks/homelab-dashboard/docker-compose.yml`

The dashboard reads Caddy's active JSON configuration through the internal admin API at `http://caddy-admin:2019/config/`. It only reads the configuration; it does not change Caddy or expose the admin API port. The container must run on the same Docker host as Caddy Proxy Manager and joins its internal admin network plus the Caddy proxy network. The Compose defaults are `caddy-web-ui_caddy-admin` and `caddy-web-ui_caddy-network`, matching the names referenced by the managed Caddy agent; verify the actual names with `docker network ls | grep caddy` and override `CADDY_ADMIN_NETWORK` / `CADDY_NETWORK` in Portainer if they differ. It is initially available on `http://HOST:3003`.

To publish it through Caddy, create a proxy host in Caddy Proxy Manager pointing to `homelab-dashboard:8080`. The app automatically discovers hostnames and uses HTTPS links. Friendly names, descriptions and categories can be edited in `stacks/homelab-dashboard/services.json`, keyed by the exact hostname. Unknown hostnames are still displayed with a generated name and generic description. The dashboard serves service logos locally from `stacks/homelab-dashboard/logos/`; it no longer depends on the individual applications exposing `/favicon.ico`. Known services have fixed local SVG marks, and unknown Caddy hostnames use a local fallback. The dashboard footer links back to this repository.

## Caddy Proxy Manager: Git-managed installation and updates

For Caddy Proxy Manager, use a **Git-based stack** if you want Portainer to retrieve updated Compose files from GitHub later. The local deployment copy uses the official published container images and omits the upstream Docker build contexts, so Portainer does not need the upstream `docker/web` or `docker/agent` source directories. The App Templates catalogue entry is only a shortcut/reference; deploying it as a normal App Template does not keep the resulting stack linked to the source repository.

1. In Portainer open **Stacks → Add stack → Repository**.
2. Stack name: `caddy-proxy-manager`.
3. Repository URL: `https://github.com/Cavecake/homelab-portainer-templates`.
4. Repository reference: `refs/heads/main`.
5. Compose path: `stacks/caddy-proxy-manager/docker-compose.yml`.
6. Add the environment variables `SESSION_SECRET` and `POSTGRES_PASSWORD`, each with a separate strong random value (for example generated with `openssl rand -base64 32`). Keep both values safe; do not rotate them casually after deployment.
7. Deploy the stack. Optionally enable GitOps polling/webhook updates in Portainer. For a manual update, open the stack and use its Git pull/redeploy action (the exact label depends on the Portainer version).

**Important:** The official deployment starts its managed Caddy service through its agent/setup flow. The old standalone Caddy must be stopped before the managed Caddy binds ports 80/443. Do not delete the old Caddy data directories until the migration is verified.

## Backup

The backup stack uses `offen/docker-volume-backup`. It archives the complete `/opt/homelab` tree read-only, including service data, Compose files, environment files, and Portainer data.

Set `BACKUP_PATH` to an **absolute directory on the backup destination**. The default is `/mnt/proxmox-backups/raspberry/full`. Make sure the intended disk/Proxmox storage is mounted there before deploying; otherwise Docker may create the directory on the Raspberry Pi's system disk. The stack runs daily at 02:00 by default and retains 30 days of archives. Both values are configurable in Portainer.

The backup is a filesystem archive, not a transactional database snapshot. Keep the backup destination separate from `/opt/homelab`; do not put it inside the source tree.

## Variables

**Dispatcharr:** Set `TRUSTED_PROXIES` to the IP address or CIDR of your reverse proxy (default `172.18.0.0/16`). Portainer passes it to Dispatcharr as `DISPATCHARR_TRUSTED_PROXIES`.

**llama-router:** Set a strong unique `LLAMA_ROUTER_ADMIN_PASSWORD`. Username defaults to `admin`; `APP_VERSION` defaults to `latest`.

**Caddy Proxy Manager:** Set `SESSION_SECRET` and `POSTGRES_PASSWORD` to strong unique values. Generate them on the Pi with `openssl rand -base64 32`. Complete the first-run administrator setup in the web UI on port 3000, then configure the INWX provider (username, password and optional 2FA shared secret) in Settings. The manager's Caddy service is started by its agent after pairing/setup; stop the legacy Caddy stack first so ports 80/443 are free. The manager uses the official `CaddyProxyManager/deploy` Git repository directly.

## Notes

- AdGuard needs host port 53; disable any other DNS listener on the Pi first.
- Home Assistant and Music Assistant use host networking for LAN discovery.
- Music Assistant does not assume `/dev/snd` exists. Add a device mapping only if local audio hardware is required.
- Home Assistant is privileged for broad hardware access; review whether this is needed.
- Ensure adequate disk space before deploying.
- Never commit real `.env` files, passwords, API keys, certificates, or private configuration.
