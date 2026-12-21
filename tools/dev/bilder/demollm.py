# Demo-LLM für die Bilder in docs/bilder (Englisch/Deutsch über DEMO_LANG).
# Wie tools/dev/gifs/demollm.py, dazu Satz → Befehl, Steckbrief und Begleiter.
import json, re, time, os
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
EN = os.environ.get("DEMO_LANG", "en") == "en"
T = (lambda en, de: en) if EN else (lambda en, de: de)
STEPS = [
    {"befehl": "docker --version", "grund": T("Check whether Docker is already installed.", "Prüfen, ob Docker schon installiert ist."),
     "plan": [T("Check Docker", "Docker prüfen"), T("Start nginx container", "Nginx-Container starten"), T("Test with curl", "Test mit curl")]},
    {"befehl": "docker run -d --name proxy -p 80:80 -v ~/proxy/nginx.conf:/etc/nginx/conf.d/default.conf:ro nginx:stable",
     "grund": T("Start nginx as reverse proxy with its own config.", "Nginx als Reverse Proxy mit eigener Konfiguration starten."),
     "plan": [T("Start nginx container", "Nginx-Container starten"), T("Test with curl", "Test mit curl")]},
    {"befehl": "curl -sI http://localhost", "grund": T("Check that port 80 answers through the proxy.", "Prüfen, ob Port 80 über den Proxy antwortet."),
     "plan": [T("Test with curl", "Test mit curl")]},
    {"fertig": True, "grund": T("nginx is running and forwards port 80 to the app on :3000.", "Nginx läuft und leitet Port 80 an die App auf :3000 weiter.")},
]
ANSWER = T(
    "nginx does not start because port 80 is already in use (`bind() failed`). Check who is listening:\n\n```sh\nsudo ss -tlnp | grep :80\n```\n\nIf it is an old Apache, stop it:\n\n```sh\nsudo systemctl stop apache2\n```\n",
    "Nginx startet nicht, weil Port 80 schon belegt ist (`bind() failed`). Prüfe, wer lauscht:\n\n```sh\nsudo ss -tlnp | grep :80\n```\n\nIst es ein alter Apache, stoppe ihn:\n\n```sh\nsudo systemctl stop apache2\n```\n")

DISK = T(
    "`/` is 4% full, so the space is likely used by Docker images or logs. Find the biggest folders:\n\n```sh\nsudo du -xh / --max-depth=2 | sort -h | tail -15\n```\n\nOld images and stopped containers:\n\n```sh\ndocker system df\n```\n",
    "`/` ist zu 4 % belegt, der Platz steckt also eher in Docker-Images oder Logs. Die größten Ordner finden:\n\n```sh\nsudo du -xh / --max-depth=2 | sort -h | tail -15\n```\n\nAlte Images und gestoppte Container:\n\n```sh\ndocker system df\n```\n")

class H(BaseHTTPRequestHandler):
    def log_message(self, *a): pass
    def do_GET(self):
        if self.path.split("?")[0].rstrip("/").endswith("/models"):
            out = json.dumps({"object": "list", "data": [{"id": m, "object": "model"} for m in ["qwen3-coder:30b", "qwen3:8b", "gpt-oss:20b", "llama3.3:70b", "deepseek-r1:32b"]]}).encode()
            self.send_response(200); self.send_header("Content-Type", "application/json"); self.send_header("Content-Length", str(len(out))); self.end_headers(); self.wfile.write(out)
        else:
            self.send_response(404); self.end_headers()
    def do_POST(self):
        body = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        sysm = body["messages"][0]["content"]; user = body["messages"][-1]["content"]
        if sysm.startswith("Du vervollständigst"):
            typed = re.search(r"Bisher getippt: (.*)", user).group(1)
            table = ["docker ps --format 'table {{.Names}}\\t{{.Status}}'", "systemctl status nginx --no-pager", "journalctl -u nginx -n 50 --no-pager", "free -h"]
            out = typed
            for v in table:
                if typed and v.startswith(typed): out = v; break
            text = json.dumps({"zeile": out})
        elif "beschreibt in eigenen Worten" in sysm or "Einwände der Prüfung" in user:
            text = json.dumps({"befehl": "sudo du -ah /var/log | sort -rh | head -n 10"})
        elif "Steckbrief" in sysm[:120]:
            text = json.dumps({"zweck": T("Runs the shop: traefik → nginx → shop API with PostgreSQL and Redis, monitored by Prometheus and Grafana.",
                                          "Betreibt den Shop: traefik → nginx → Shop-API mit PostgreSQL und Redis, überwacht von Prometheus und Grafana."),
                               "dienste": {}, "skripte": {},
                               "offen": [T("Where does the nightly restic backup go?", "Wohin sichert der nächtliche restic-Job?"),
                                         T("Is node-exporter meant to restart in a loop?", "Soll node-exporter wirklich ständig neu starten?")]})
        elif sysm.startswith("Du bist eine zweite, unabhängige Prüferin") and "pruefungen" in sysm:
            text = json.dumps({"pruefungen": ["curl -sI http://localhost"]})
        elif sysm.startswith("Du bist eine zweite, unabhängige Prüferin"):
            text = json.dumps({"erreicht": True, "befund": T("Port 80 answers with nginx (HTTP 200), the proxy container is running.",
                                                             "Port 80 antwortet mit nginx (HTTP 200), der Proxy-Container läuft.")})
        elif sysm.startswith("Du bist der Begleiter") and "ss -tlnp" in user:
            text = json.dumps({"still": True})
        elif sysm.startswith("Du bist der Begleiter"):
            text = json.dumps({"kommentar": T("Port 80 is held by apache2 (pid 912), so nginx cannot bind. Stop Apache or move nginx to another port.",
                                              "Port 80 hält apache2 (PID 912), deshalb kann nginx nicht binden. Apache stoppen oder nginx auf einen anderen Port legen."),
                               "befehle": [{"befehl": "sudo systemctl disable --now apache2", "grund": T("free port 80 for good", "Port 80 dauerhaft frei machen")},
                                           {"befehl": "sudo systemctl restart nginx", "grund": T("then start nginx again", "danach nginx neu starten")}],
                               "merken": T("apache2 is installed and listens on :80", "apache2 ist installiert und lauscht auf :80")})
        elif sysm.startswith("Du schaust einem Admin"):
            text = json.dumps({"still": True})
        elif sysm.startswith("Du schlägst einem Admin"):
            text = json.dumps([{"befehl": "journalctl -u nginx -n 50 --no-pager", "grund": T("last log lines", "letzte Logzeilen")},
                               {"befehl": "sudo ss -tlnp | grep :80", "grund": T("who uses port 80", "wer belegt Port 80")},
                               {"befehl": "sudo nginx -t", "grund": T("check config", "Konfiguration prüfen")}])
        elif sysm.startswith(("Du begleitest einen Admin auf", "Du bist ein Agent")):
            n = sum(1 for st in STEPS if "befehl" in st and st["befehl"] in user)
            text = json.dumps(STEPS[min(n, len(STEPS)-1)])
        elif sysm.startswith("Antworte nur mit"):
            text = "OK"
        elif "disk" in user or "Platte" in user:
            text = DISK
        else:
            text = ANSWER
        if body.get("stream"):
            self.send_response(200); self.send_header("Content-Type", "text/event-stream"); self.end_headers()
            for i in range(0, len(text), 6):
                self.wfile.write(("data: " + json.dumps({"choices": [{"delta": {"content": text[i:i+6]}}]}) + "\n\n").encode()); self.wfile.flush(); time.sleep(0.03)
            self.wfile.write(b"data: [DONE]\n\n"); return
        time.sleep(0.25)
        out = json.dumps({"choices": [{"message": {"role": "assistant", "content": text}}]}).encode()
        self.send_response(200); self.send_header("Content-Type", "application/json"); self.send_header("Content-Length", str(len(out))); self.end_headers(); self.wfile.write(out)

ThreadingHTTPServer(("127.0.0.1", 11434), H).serve_forever()
