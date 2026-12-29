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


## Einrichtungsleitfaden

Diese Anleitung beschreibt die Reihenfolge für eine Neuinstallation bzw. Wiederherstellung des Homelabs. Die Portainer-Stacks werden einzeln deployt, damit Abhängigkeiten und Startfehler leichter erkannt werden können.

### 1. Grundinstallation

1. Raspberry Pi OS Lite (64-bit) auf dem Raspberry Pi installieren.
2. Raspberry Pi starten, per SSH verbinden und das im Repository bereitgestellte `setup.sh` ausführen. Das Skript richtet die grundlegende Docker-/Portainer-Umgebung ein. Falls der Dateiname oder Speicherort im Repository geändert wurde, den aktuellen Pfad aus dem Repository verwenden.
3. Nach Abschluss Portainer öffnen: `https://<PI-IP>:9443`. Bei Zugriff direkt auf dem Pi kann `localhost:9443` verwendet werden.
4. Den Portainer-Administrator einrichten bzw. anmelden.
5. Unter **Settings → App Templates** die Template-URL eintragen:
   `https://raw.githubusercontent.com/Cavecake/homelab-portainer-templates/refs/heads/main/templates.json`
6. Speichern und zurück zu **App Templates** wechseln.
7. Alle benötigten Applications einzeln deployen. Bei jedem Stack die benötigten Umgebungsvariablen setzen und vor dem nächsten Stack prüfen, ob der vorherige erfolgreich gestartet ist.

**Hinweis:** `localhost` bezeichnet immer das Gerät, auf dem der Browser läuft. Bei Zugriff von einem anderen PC die IP-Adresse oder den DNS-Namen des Raspberry Pi verwenden.

### 2. AdGuard Home

1. AdGuard Home öffnen (Standard-Weboberfläche: Port `8000`; die Ersteinrichtung kann über Port `3000` erfolgen).
2. Unter **Filters → DNS rewrites** die lokalen DNS-Rewrites anlegen:
   - `*.maxton-mail.de` → IP-Adresse des Caddy-Hosts
   - `maxton-mail.de` → IP-Adresse des Caddy-Hosts, sofern auch die Hauptdomain intern aufgelöst werden soll
   - `*.home.arpa.de` → IP-Adresse des Caddy-Hosts
   - `home.arpa.de` → IP-Adresse des Caddy-Hosts, sofern benötigt
3. Prüfen, dass die Wildcard-Rewrites nicht versehentlich interne Dienste überschreiben, die eine eigene DNS-Auflösung benötigen. Für Ausnahmen spezifische DNS-Einträge verwenden.
4. Unter **Filters → DNS blocklists** die gewünschten Blocklisten/Dienste hinzufügen und aktivieren.
5. DNS-Auflösung von einem Client testen, z. B. mit `nslookup dashboard.maxton-mail.de <ADGUARD-IP>`.

### 3. Caddy Proxy Manager

1. Weboberfläche öffnen: `http://<PI-IP>:3002` (bzw. den in der Portainer-Portzuordnung konfigurierten Host-Port).
2. Ersteinrichtung bzw. Anmeldung abschließen.
3. Das zuvor erstellte Caddy-Proxy-Manager-Backup über die dafür vorgesehene Import-/Restore-Funktion einspielen.
4. Nach dem Import alle Proxy Hosts kontrollieren und IP-Adressen bzw. Upstream-Ziele an die aktuelle Installation anpassen.
5. Bei Bedarf Zertifikate/DNS-Challenge-Einstellungen kontrollieren. Für INWX die Zugangsdaten und gegebenenfalls den 2FA-Shared-Secret-Wert in den Provider-Einstellungen hinterlegen.
6. In Portainer die Umgebungsvariablen `SESSION_SECRET` und `POSTGRES_PASSWORD` setzen. Beide Werte müssen dauerhaft sicher aufbewahrt werden; nicht bei jedem Neustart ändern.
7. Prüfen, dass der verwaltete Caddy die Ports 80 und 443 verwenden kann und kein alter Caddy-Container diese Ports belegt.

### 4. Dispatcharr

1. Dispatcharr öffnen: `http://<PI-IP>:9191`.
2. Unter den Sicherheit-/Netzwerkeinstellungen die **Trusted Domains** für die tatsächlich verwendeten Hostnamen setzen (z. B. den Dispatcharr-Domainnamen).
3. In Portainer bei Bedarf die Umgebungsvariable `TRUSTED_PROXIES` auf die IP-Adresse bzw. das CIDR des Reverse-Proxys setzen. Nur tatsächlich verwendete Proxy-Adressen freigeben.
4. Das Dispatcharr-Backup über die Backup-/Restore-Funktion der Anwendung importieren.
5. Nach dem Import kontrollieren, ob M3U-Quellen, EPG-Quellen, Benutzer, Sender und Zuordnungen vorhanden sind.
6. Falls sich die externe URL geändert hat, die URL-/Domain-Einstellungen und Caddy-Proxy-Host-Konfiguration aktualisieren.

### 5. Home Assistant

1. Home Assistant öffnen: `http://<PI-IP>:8123` (bei Host-Netzwerk ggf. über die LAN-IP des Hosts).
2. Unter **Settings → System → Logs** die Logmeldungen prüfen. Bei Reverse-Proxy-Fehlern die dort angezeigte Client-/Proxy-IP notieren.
3. Unter **Settings → System → Network → Reverse Proxy → Trusted Proxies** die ermittelte Proxy-IP bzw. das passende, möglichst enge CIDR hinzufügen. Keine pauschalen Netze freigeben, wenn eine konkrete Proxy-IP genügt.
4. Das Home-Assistant-Backup importieren und die Wiederherstellung vollständig abwarten.
5. Unter **Settings → System → Network** kontrollieren, ob Netzwerkmodus, interne URL und externe URL weiterhin stimmen.
6. MQTT-Integration kontrollieren bzw. neu verbinden, falls Mosquitto neu installiert wurde. Broker-Adresse ist die LAN-IP des Docker-Hosts mit Port `1883`; Zugangsdaten sind die für Home Assistant gesetzten MQTT-Zugangsdaten.
7. Integrationen und Geräte prüfen, insbesondere Proxmox, AdGuard, MQTT und alle Netzwerk-/Wake-Automationen.

### 6. Homelab Backup

1. Vor dem Deployment sicherstellen, dass das Backup-Ziel auf dem Raspberry Pi tatsächlich gemountet ist.
2. Den Stack **Homelab Backup** deployen.
3. `BACKUP_PATH` auf das absolute Verzeichnis des Backup-Ziels setzen. Standard: `/mnt/proxmox-backups/raspberry/full`.
4. Zeitplan über `BACKUP_CRON_EXPRESSION` prüfen (Standard: täglich um 02:00 Uhr).
5. Aufbewahrungsdauer über `BACKUP_RETENTION_DAYS` prüfen (Standard: 30 Tage).
6. Nach dem ersten Lauf kontrollieren, ob ein Archiv am Zielort erstellt wurde und die Größe plausibel ist.
7. Mindestens eine Wiederherstellung regelmäßig testen. Das Archiv ist ein Dateisystem-Backup und kein transaktionaler Datenbank-Snapshot; für konsistente Wiederherstellungen Datenbanken und Anwendungen nach Möglichkeit vorher sauber stoppen.

### 7. llama-router

1. llama-router-Weboberfläche öffnen: `http://<PI-IP>:8090` (alternativ den eingerichteten Caddy-Hostnamen verwenden).
2. Mit dem bei der Installation festgelegten Admin-Konto anmelden.
3. Unter **Providers** die Backends anlegen:
   - Dell CPU
   - Dell GPU
   - Tower CPU
   - Tower GPU
   - Google (Cloud-Provider)
4. Für jeden lokalen Provider die korrekte IP-Adresse, den jeweiligen Ollama-Port und die passende API-Basis-URL eintragen. CPU- und GPU-Endpunkte getrennt konfigurieren.
5. Unter **API Keys** getrennte Schlüssel für die jeweiligen Clients anlegen:
   - Agent-0
   - Continue (VS Code)
   - Web-Chat
6. Die Schlüssel direkt in den jeweiligen Clients hinterlegen und nicht in Git oder ungeschützten Dateien speichern.
7. Provider-Verbindungen und Modelllisten testen. Bei lokalen Ollama-Providern sicherstellen, dass die URLs direkt auf die jeweiligen Ollama-Instanzen zeigen und nicht versehentlich über llama-router selbst zurückrouten.

### 8. Music Assistant

1. Music Assistant öffnen: `http://<PI-IP>:8095`.
2. Unter **Settings → System → Network** die Music Assistant URL ergänzen. Die URL muss von den Clients und Integrationen aus erreichbar sein; bei Zugriff über Caddy die externe HTTPS-Adresse verwenden.
3. Unter **Settings → Providers** die gewünschten Musikquellen hinzufügen:
   - Spotify
   - Jellyfin
   - ARD-/Radio-Quelle (passenden verfügbaren Provider auswählen)
4. Bei Jellyfin die Serveradresse und ein Benutzerkonto mit den benötigten Musikbibliotheksrechten hinterlegen.
5. Bei Spotify anmelden und die Wiedergabe testen; sichtbare Playlists allein bestätigen noch keine funktionierende Wiedergabe.
6. Bibliotheken synchronisieren lassen und anschließend Wiedergabe auf den gewünschten Playern testen.

### 9. Uptime Kuma

1. Uptime Kuma öffnen: `http://<PI-IP>:3001`.
2. Administratorkonto einrichten bzw. anmelden.
3. Für jeden wichtigen Dienst einen Monitor anlegen.
4. Nach Möglichkeit HTTP(S)-Monitore für Webdienste und TCP-Monitore für reine Ports verwenden.
5. Für jeden Monitor sinnvolle Intervalle, Timeouts und Benachrichtigungen konfigurieren.
6. Dienste hinter Caddy über ihre externen Hostnamen testen; interne Dienste direkt über ihre LAN-IP und den jeweiligen Port überwachen.

### 10. Wake Proxy

1. In Portainer den Stack **Homelab Wake Proxy** deployen. Mosquitto muss bereits laufen und erreichbar sein.
2. Die Routen-Konfigurationsdatei auf dem Docker-Host vorbereiten:

   ```bash
   sudo mkdir -p /opt/homelab/wake-proxy
   sudo curl -fsSL \\
     https://raw.githubusercontent.com/Cavecake/homelab-portainer-templates/main/stacks/wake-proxy/routes.example.json \\
     -o /opt/homelab/wake-proxy/routes.json
   sudo nano /opt/homelab/wake-proxy/routes.json
   ```

3. In `routes.json` alle Beispielwerte durch die tatsächlichen Hostnamen, Upstream-Adressen, Health-URLs und MQTT-Topics ersetzen. Die Beispiel-Datei ist nicht unverändert produktiv verwendbar.
4. Das gesicherte Routen-Backup bei Bedarf zurückspielen bzw. den Inhalt in `/opt/homelab/wake-proxy/routes.json` übernehmen. Anschließend JSON-Syntax und alle Zieladressen kontrollieren.
5. In Portainer die Umgebungsvariablen setzen: `MQTT_BROKER`, `MQTT_USERNAME`, `MQTT_PASSWORD`, `MQTT_CLIENT_ID`, `MQTT_QOS`, `CADDY_NETWORK`.
6. Für jeden Wake-Proxy-Host in Caddy einen Proxy Host anlegen: Upstream `wake-proxy`, Port `8080`, Scheme `http`. Der ursprüngliche Host-Header muss erhalten bleiben.
7. In Home Assistant die MQTT-Automationen aus `stacks/wake-proxy/home-assistant-automation.yaml` übernehmen und die Script-Entity-IDs an die vorhandenen Start-Skripte anpassen.
8. **Wichtig:** Die MQTT-Nachricht für Ollama verwendet aktuell das gemeinsame Topic `homelab/wake/ollama`. Die Beispielautomation startet daher nur ein gemeinsames Ollama-Skript. Wenn Tower/Dell oder CPU/GPU getrennt gestartet werden sollen, muss die Automation den JSON-Payload (insbesondere `host`) auswerten oder es müssen getrennte Topics und passende Automationen eingerichtet werden.
9. Die `health_url` muss direkt auf den schlafenden Backend-Dienst zeigen. Sie darf nicht auf einen immer erreichbaren Router zeigen, sonst wird kein Wake ausgelöst. `upstream` ist das Ziel, an das die eigentliche Anfrage weitergeleitet wird.
10. Mit einem ausgeschalteten Zielsystem testen, ob MQTT-Nachricht, HA-Startskript, Health-Check und anschließende Weiterleitung funktionieren.

### 11. Mosquitto

1. Den Stack **Homelab Mosquitto MQTT Broker** deployen.
2. Die Umgebungsvariablen setzen: `MQTT_WAKE_USER`, `MQTT_WAKE_PASSWORD`, `MQTT_HA_USER`, `MQTT_HA_PASSWORD`, `CADDY_NETWORK`.
3. Für Wake Proxy und Home Assistant unterschiedliche, starke Passwörter verwenden.
4. Home Assistant mit der LAN-IP des Docker-Hosts und Port `1883 verbinden. Als Zugangsdaten die Werte von `MQTT_HA_USER` und `MQTT_HA_PASSWORD` verwenden.
5. Im Wake Proxy `MQTT_USERNAME` und `MQTT_PASSWORD` auf `MQTT_WAKE_USER` und `MQTT_WAKE_PASSWORD) abstimmen.
6. Prüfen, ob Home Assistant mit dem Broker verbunden ist und Wake Proxy Nachrichten publizieren kann. Die ACL erlaubt dem Wake-Proxy-Benutzer nur Schreibzugriff auf `homelab/wake/#); Home Assistant darf diese Topics lesen und `homeassistant/#` lesen/schreiben.

### 12. Homelab Dashboard

1. Dashboard öffnen: `http://<PI-IP>:3003` oder den eingerichteten Caddy-Hostnamen verwenden.
2. Prüfen, ob die Dienste aus der Caddy-Konfiguration automatisch erkannt werden.
3. Anzeigenamen, Beschreibungen und Kategorien bei Bedarf in `stacks/homelab-dashboard/services.json` anpassen. Der Schlüssel muss exakt dem jeweiligen Hostnamen entsprechen.
4. Bei Änderungen an Infrastruktur oder IP-Adressen die betroffenen Proxy Hosts und Service-Konfigurationen aktualisieren.

### Nacharbeiten: Gateway- und IP-Adressen

Nach einem Umzug, einer Neuinstallation oder einer Änderung der Netzwerkkonfiguration alle folgenden Stellen kontrollieren:

**Gateway-Änderungen**
- Proxmox: Gateway der betroffenen Hosts/VMs/Container und statische Routen prüfen.
- Raspberry Pi/Docker-Host: Standardgateway und DNS-Server prüfen.
- Home Assistant: Netzwerk- und Integrationskonfiguration prüfen.

**IP-Änderungen**
- Caddy Proxy Manager: Upstream-IP-Adressen aller Proxy Hosts aktualisieren.
- Wake Proxy: `/opt/homelab/wake-proxy/routes.json` (Upstream- und Health-URLs) aktualisieren.
- Home Assistant: Integrationen, Geräte, MQTT-Broker, Proxmox-Verbindungen und Automationen prüfen.
- AdGuard: DNS-Rewrites und gegebenenfalls DHCP-/DNS-Einstellungen prüfen.
- Uptime Kuma: interne Monitorziele aktualisieren.
- llama-router: lokale Provider-Endpunkte aktualisieren.
- Dispatcharr und Music Assistant: interne Server-/Quelladressen kontrollieren.

Nach jeder Änderung die betroffenen Container/Stacks neu starten, falls die Anwendung Konfigurationswerte nur beim Start einliest. Abschließend DNS-Auflösung, HTTPS-Zertifikate, Proxy-Zugriff, Monitoring und Backups testen.

**Sicherheit:** Backups und Konfigurationsdateien können Passwörter, API-Schlüssel, Tokens und Zertifikate enthalten. Nicht in Git einchecken und nur verschlüsselt bzw. zugriffsgeschützt speichern.
