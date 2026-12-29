# Homelab Mosquitto MQTT Broker

Standalone Mosquitto broker for Home Assistant and the Homelab Wake Proxy.

## 1. Prepare persistent directories on the Docker host

```sh
sudo mkdir -p /opt/homelab/mosquitto/config /opt/homelab/mosquitto/data
sudo chown -R 1883:1883 /opt/homelab/mosquitto
```

Download the configuration files:

```sh
sudo curl -fsSL https://raw.githubusercontent.com/Cavecake/homelab-portainer-templates/main/stacks/mosquitto/mosquitto.conf -o /opt/homelab/mosquitto/config/mosquitto.conf
sudo curl -fsSL https://raw.githubusercontent.com/Cavecake/homelab-portainer-templates/main/stacks/mosquitto/aclfile -o /opt/homelab/mosquitto/config/aclfile
sudo chown -R 1883:1883 /opt/homelab/mosquitto
```

Create two separate broker accounts. The commands prompt for passwords; do not put passwords in shell history:

```sh
sudo docker run --rm -it \
  -v /opt/homelab/mosquitto/config:/mosquitto/config \
  eclipse-mosquitto:2 \
  mosquitto_passwd -c /mosquitto/config/passwordfile wakeproxy

sudo docker run --rm -it \
  -v /opt/homelab/mosquitto/config:/mosquitto/config \
  eclipse-mosquitto:2 \
  mosquitto_passwd /mosquitto/config/passwordfile homeassistant

sudo chown 1883:1883 /opt/homelab/mosquitto/config/passwordfile
sudo chmod 600 /opt/homelab/mosquitto/config/passwordfile
```

The ACL grants the Wake Proxy write access only to `homelab/wake/#`. Home Assistant can read those wake topics and read/write its own `homeassistant/#` topics. Adjust the ACL if you later use MQTT for other devices.

## 2. Deploy in Portainer

Create a Git-based stack:

- Repository: `https://github.com/Cavecake/homelab-portainer-templates`
- Reference: `refs/heads/main`
- Compose path: `stacks/mosquitto/docker-compose.yml`
- Stack name: `mosquitto`

Set `CADDY_NETWORK` if your external Caddy Docker network has a different name. The broker joins that network so the Wake Proxy can reach it at `mosquitto:1883`. Port 1883 is also published on the Docker host so Home Assistant can connect over the LAN.

## 3. Connect Home Assistant

In Home Assistant:

1. Settings -> Devices & services -> Add integration -> MQTT.
2. Broker: the LAN IP address of the Docker host running this stack (not automatically the Home Assistant IP).
3. Port: `1883`.
4. Username: `homeassistant`.
5. Password: the password created above.

If the MQTT integration already exists, open it and choose Reconfigure. Home Assistant's MQTT integration supports configuring a broker hostname/IP, port and credentials. See the official guide: https://www.home-assistant.io/integrations/mqtt/

## 4. Configure the Wake Proxy

Set the Wake Proxy stack environment variables:

- `MQTT_BROKER=tcp://mosquitto:1883`
- `MQTT_USERNAME=wakeproxy`
- `MQTT_PASSWORD`: the password created above.
- `MQTT_QOS=1`

Both containers must be attached to the same external Docker network. The compose files use the Caddy network by default.

## Security

- Do not expose port 1883 to the internet. Restrict it to your trusted LAN with the host firewall.
- Keep the password file and passwords out of Git.
- The broker requires authentication and uses an ACL to limit the Wake Proxy to publishing wake commands.
- Persistent broker data is stored in `/opt/homelab/mosquitto/data`.
