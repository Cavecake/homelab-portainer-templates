import json
import os
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import urlparse

ROOT = Path(__file__).parent
CADDY_API = os.environ.get("CADDY_API_URL", "http://caddy-admin:2019").rstrip("/")
METADATA_FILE = Path(os.environ.get("SERVICE_METADATA", str(ROOT / "services.json")))
CACHE_SECONDS = int(os.environ.get("CACHE_SECONDS", "30"))
cache = {"at": 0, "items": [], "error": None}

# Official brand marks where available through Simple Icons' SVG CDN.
# Unknown or unsupported projects keep the locally hosted fallback logo.
LOGO_URLS = {
    "ha": "https://cdn.simpleicons.org/homeassistant",
    "adguard": "https://cdn.simpleicons.org/adguard",
    "uptime": "https://cdn.simpleicons.org/uptimekuma",
    "music": "https://cdn.simpleicons.org/musicassistant",
    "dispatcharr": "https://cdn.simpleicons.org/dispatcharr",
    "llama": "https://cdn.simpleicons.org/ollama",
    "openai": "https://cdn.simpleicons.org/openai",
    "portainer": "https://cdn.simpleicons.org/portainer",
    "jellyfin": "https://cdn.simpleicons.org/jellyfin",
    "caddy": "https://cdn.simpleicons.org/caddy",
    "proxmox": "https://cdn.simpleicons.org/proxmox",
}


def metadata():
    try:
        return json.loads(METADATA_FILE.read_text(encoding="utf-8"))
    except Exception:
        return {}


def get_caddy_config():
    request = urllib.request.Request(CADDY_API + "/config/", headers={"Accept": "application/json"})
    with urllib.request.urlopen(request, timeout=4) as response:
        return json.loads(response.read())


def find_hosts(node, found):
    if isinstance(node, dict):
        matches = node.get("match")
        if isinstance(matches, list):
            for matcher in matches:
                if isinstance(matcher, dict):
                    hosts = matcher.get("host", [])
                    if isinstance(hosts, str):
                        hosts = [hosts]
                    if isinstance(hosts, list):
                        for host in hosts:
                            if isinstance(host, str):
                                host = host.strip().lower().rstrip(".")
                                if host and not host.startswith("*.") and not any(c in host for c in "/:*"):
                                    found.add(host)
        for value in node.values():
            find_hosts(value, found)
    elif isinstance(node, list):
        for value in node:
            find_hosts(value, found)


def services():
    import time
    now = time.time()
    if now - cache["at"] < CACHE_SECONDS:
        return cache["items"], cache["error"]
    try:
        config = get_caddy_config()
        hosts = set()
        find_hosts(config, hosts)
        descriptions = metadata()
        items = []
        for host in sorted(hosts):
            info = descriptions.get(host, {})
            items.append({
                "host": host,
                "name": info.get("name") or host.split(".")[0].replace("-", " ").title(),
                "description": info.get("description") or "Über Caddy Proxy Manager erreichbarer Dienst.",
                "url": info.get("url") or ("https://" + host),
                "category": info.get("category") or "Dienst",
                "section": info.get("section") or ("api" if "api" in host else "services"),
                "logo": info.get("logo") or LOGO_URLS.get(host.split(".")[0], "/logos/" + host.split(".")[0] + ".svg"),
            })
        cache.update({"at": now, "items": items, "error": None})
    except Exception as exc:
        cache.update({"at": now, "items": [], "error": str(exc)})
    return cache["items"], cache["error"]


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        path = urlparse(self.path).path
        if path == "/api/services":
            items, error = services()
            config = metadata()
            body = json.dumps({"services": items, "lists": config.get("_lists", {}), "error": error}, ensure_ascii=False).encode()
            self.send_response(200 if not error else 503)
            self.send_header("Content-Type", "application/json; charset=utf-8")
            self.send_header("Cache-Control", "no-store")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)
            return
        if path.startswith("/logos/"):
            filename = path.removeprefix("/logos/")
            if not filename or "/" in filename or "\\" in filename:
                self.send_error(404)
                return
            logo = ROOT / "logos" / filename
            if not logo.is_file() or logo.suffix.lower() != ".svg":
                logo = ROOT / "logos" / "default.svg"
            if not logo.is_file():
                self.send_error(404)
                return
            body = logo.read_bytes()
            self.send_response(200)
            self.send_header("Content-Type", "image/svg+xml")
            self.send_header("Cache-Control", "public, max-age=86400")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)
            return
        if path in ("/", "/index.html"):
            body = (ROOT / "index.html").read_bytes()
            self.send_response(200)
            self.send_header("Content-Type", "text/html; charset=utf-8")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)
            return
        self.send_error(404)

    def do_HEAD(self):
        path = urlparse(self.path).path
        if path in ("/", "/index.html"):
            body = (ROOT / "index.html").read_bytes()
            self.send_response(200)
            self.send_header("Content-Type", "text/html; charset=utf-8")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            return
        self.send_error(404)

    def log_message(self, fmt, *args):
        print("%s - %s" % (self.address_string(), fmt % args), flush=True)


if __name__ == "__main__":
    ThreadingHTTPServer(("0.0.0.0", 8080), Handler).serve_forever()
