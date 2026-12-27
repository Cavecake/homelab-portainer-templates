FROM caddy:2-builder AS builder
RUN xcaddy build --with github.com/caddy-dns/inwx

FROM caddy:2
COPY --from=builder /usr/bin/caddy /usr/bin/caddy

RUN cat > /etc/caddy/Caddyfile <<'EOF'
{
    admin off
    acme_dns inwx {
        username {$INWX_USERNAME}
        password {$INWX_PASSWORD}
    }
}

ha.{$DOMAIN} {
    reverse_proxy host.docker.internal:8123
}
dispatcharr.{$DOMAIN} {
    reverse_proxy host.docker.internal:9191
}
portainer.{$DOMAIN} {
    reverse_proxy host.docker.internal:9000
}
uptime.{$DOMAIN} {
    reverse_proxy host.docker.internal:3001
}
llama.{$DOMAIN} {
    reverse_proxy host.docker.internal:8090
}
openai.{$DOMAIN} {
    reverse_proxy host.docker.internal:8080
}
music.{$DOMAIN} {
    reverse_proxy host.docker.internal:8095
}
EOF
