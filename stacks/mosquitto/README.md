# Homelab Mosquitto MQTT Broker

Portainer-ready Mosquitto broker. Configuration and password file are generated automatically when the container starts. No SSH, host directories, manual config files or shell commands on the Docker host are required.

## Deploy entirely through Portainer

1. Open Portainer -> Stacks -> Add stack.
2. Choose **Repository**.
3. Repository URL: `https://github.com/Cavecake/homelab-portainer-templates`
4. Reference: `refs/heads/main`
5. Compose path: `stacks/mosquitto/docker-compose.yml`
6. Set the environment variables below, then deploy the stack.

| Variable | Example / default | Purpose |
|---|---|---|
| `MQTT_WAKE_USER` | `wakeproxy` | Dedicated Wake Proxy account |
| `MQTT_WAKE_PASSWORD` | Set your own strong password | Required |
| `MQTT_HA_USER` | `homeassistant` | Home Assistant account |
| `MQTT_HA_PASSWORD` | Set a different strong password | Required |
| `CADDY_NETWORK` | `caddy-web-ui_caddy-network` | Shared Docker network |

The stack creates named volumes `mosquitto-config` and `mosquitto-data`. They persist across container recreation. The password file and ACL are generated on container start. Do not change the passwords casually after deployment: they are regenerated when the container is recreated, and clients must be updated to match.

## Connect Home Assistant

In Home Assistant, open Settings -> Devices & services -> Add integration -> MQTT. Configure:

- Broker: LAN IP of the Docker host running this Portainer stack.
- Port: `1883`.
- Username: value of `MQTT_HA_USER`.
- Password: value of `MQTT_HA_PASSWORD`.

If Home Assistant is already configured for another broker, use Reconfigure or add a new MQTT broker as appropriate. Home Assistant connects over the LAN; it does not need to be on the Docker network.

## Connect the Wake Proxy

Set these variables on the Wake Proxy stack:

- `MQTT_BROKER=tcp://mosquitto:1883`
- `MQTT_USERNAME` = value of `MQTT_WAKE_USER`
- `MQTT_PASSWORD` = value of `MQTT_WAKE_PASSWORD`
- `MQTT_QOS=1`

The Wake Proxy and Mosquitto must share the same external Docker network. Both stacks default to `caddy-web-ui_caddy-network`; override `CADDY_NETWORK` if your actual network has another name.

## Topics and permissions

The broker denies anonymous access. ACLs are generated automatically:

- Wake Proxy can publish to `homelab/wake/#`.
- Home Assistant can subscribe to `homelab/wake/#` and read/write `homeassistant/#`.

Port 1883 is published on the Docker host for Home Assistant's LAN connection. Do not expose it to the internet; restrict it to your trusted LAN with the host firewall.

## Persistence and password changes

The named volumes preserve the broker configuration and persistent message data. The startup command regenerates the config/password/ACL files from the Portainer environment variables on every container start. If you change credentials in Portainer, redeploy/recreate the container and update the corresponding client credentials at the same time.
