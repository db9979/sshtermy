"""Bilder für README und Webseite (docs/bilder) aus der echten App.

Die App läuft in tmux gegen den Test-SSH-Server (tools/dev/devsshd), den
Fake-Switch (tools/dev/fakeswitch) und das Demo-LLM (demollm.py). Jede Szene
wird als ANSI-Bild abgegriffen, mit tools/dev/ansi2html.py in HTML gewandelt und
von Chromium (Playwright) als PNG fotografiert. Ablauf siehe README.md hier.
"""
import os, subprocess as sp, sys, time, shutil

S = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.abspath(os.path.join(S, "..", "..", ".."))
BIN = os.environ.get("SSHTERMY_BIN", "/tmp/st/sshtermy")
COLS, ROWS = 140, 40
lang = sys.argv[1] if len(sys.argv) > 1 else "de"
OUT = os.environ.get("BILDER_OUT", os.path.join(ROOT, "docs", "bilder") + ("" if lang == "de" else "/en"))
HOME = f"/tmp/st/bilder-{lang}"
L = lambda en, de: en if lang == "en" else de
TMUXCONF = os.path.join(S, "tmux.conf")


def tm(*a):
    return sp.run(["tmux", "-f", TMUXCONF, *a], capture_output=True, text=True).stdout


def start(args="--no-intro"):
    tm("kill-session", "-t", "g")
    for f in ("restore-tabs.json", "known_hosts"):  # keine Frage „Tabs vom letzten Mal“, Test-Server mit neuem Host-Key
        try: os.remove(os.path.join(HOME, f))
        except OSError: pass
    loc = "en_US.UTF-8" if lang == "en" else "de_DE.UTF-8"
    tm("new-session", "-d", "-s", "g", "-x", str(COLS), "-y", str(ROWS),
       f"HOME=/srv/demo/local NO_PROXY=localhost,127.0.0.1 HTTPS_PROXY=http://127.0.0.1:9 HTTP_PROXY=http://127.0.0.1:9 SSHTERMY_HOME={HOME} LANG={loc} LC_ALL={loc} COLORTERM=truecolor TERM=xterm-256color {BIN} {args}")
    time.sleep(2)


def k(*keys, d=0.4):
    for key in keys:
        tm("send-keys", "-t", "g", key)
        time.sleep(d)


def ty(text, d=0.02, after=0.4):
    for ch in text:
        tm("send-keys", "-t", "g", "-l", ch)
        time.sleep(d)
    time.sleep(after)


def screen():
    return tm("capture-pane", "-p", "-t", "g")


def until(text, timeout=15):
    end = time.time() + timeout
    while time.time() < end:
        if text in screen():
            return True
        time.sleep(0.15)
    print("TIMEOUT", repr(text)); print(screen())
    return False


def snap(name, title):
    os.makedirs("/tmp/st/ans", exist_ok=True)
    time.sleep(0.6)
    ans, html = f"/tmp/st/ans/{lang}-{name}.ans", f"/tmp/st/ans/{lang}-{name}.html"
    open(ans, "w").write(tm("capture-pane", "-e", "-p", "-t", "g"))
    sp.run([sys.executable, os.path.join(ROOT, "tools", "dev", "ansi2html.py"), ans, html, title], check=True)
    os.makedirs(OUT, exist_ok=True)
    env = dict(os.environ, NODE_PATH=sp.run(["npm", "root", "-g"], capture_output=True, text=True).stdout.strip())
    sp.run(["node", os.path.join(S, "snap.js"), html, os.path.join(OUT, name + ".png")], check=True, env=env)
    print("✓", name)


def unlock():
    start()
    ty("demo1234"); k("Enter", d=1.5)


def prepare():
    shutil.rmtree(HOME, ignore_errors=True)
    start()
    ty("demo1234"); k("Tab"); ty("demo1234"); k("Enter", d=2); k("Escape", d=0.8)
    csv = f"/tmp/st/conns-{lang}.csv"  # Ordnernamen je Sprache
    src = open(os.path.join(S, "conns.csv")).read()
    if lang == "en":
        src = src.replace(",Produktion,", ",Production,").replace(",Netzwerk,", ",Network,")
    open(csv, "w").write(src)
    k("i", d=1); k("f"); ty(csv); k("Enter", d=1.2); k("Enter", d=1.5)
    # Tunnel an DGX Spark (erste Verbindung unter Homelab)
    k("Down", "t"); ty("Open WebUI"); k("Tab", "Tab", "Tab"); ty("8080"); k("Tab", "Tab"); ty("3000")
    k("Tab", "Right", "Tab", "Tab", "Tab", "Right", "C-s", d=0.6)
    k("t"); ty("vLLM API"); k("Tab", "Tab", "Tab"); ty("8000"); k("Tab", "Tab"); ty("8000"); k("C-s", d=0.8)
    k("t"); ty("SOCKS-Proxy"); k("Tab", "Right", "Right", "Tab", "Tab"); ty("1080"); k("C-s", d=0.8)
    print(screen())




def pick(name):
    """Im Manager eine Verbindung auswählen (Suche, dann erste Zeile darunter)."""
    k("/"); k("C-u"); ty(name); k("Enter", "Down", d=0.5)


def connect(name, trust=True):
    pick(name); k("Enter", d=2)
    if trust and until(L("trust", "vertrauen"), 4):
        k("j", d=2)
    time.sleep(2.5)


def load(sec=170):
    """Wechselnde CPU-Last, damit die Live-Graphen etwas zeigen."""
    sp.Popen(["bash", "-c", f"end=$((SECONDS+{sec})); while [ $SECONDS -lt $end ]; do "
              "n=$((RANDOM%4+1)); for i in $(seq $n); do timeout $((RANDOM%3+1)) sh -c 'while :; do :; done' & done; wait; sleep $((RANDOM%3)); done"],
             stdout=sp.DEVNULL, stderr=sp.DEVNULL)


def scene(fn):
    """Szene: frisch entsperrt starten, am Ende beenden."""
    def run():
        unlock()
        fn()
        tm("kill-session", "-t", "g")
    run.__name__ = fn.__name__
    globals()[fn.__name__] = run
    return run


def entsperren():
    start(); time.sleep(0.5); ty("demo1234", after=0.2)
    snap("01-entsperren", "sshTermy")
    tm("kill-session", "-t", "g")


@scene
def manager():
    pick("Spark"); k("Escape", d=0.3); time.sleep(2)
    snap("02-manager", L("sshTermy · Connections", "sshTermy · Verbindungen"))


def txt(name):
    import re
    return re.sub(r"\x1b\[[0-9;:]*m", "", open(f"/tmp/st/ans/{lang}-{name}.ans").read())


@scene
def frage():
    connect("Spark")
    ty("systemctl status nginx"); k("Enter", d=1.5)
    k("F3", d=0.8); ty(L("Why does nginx not start?", "Warum startet nginx nicht?")); k("Enter")
    until("apache2", 20); time.sleep(1.5)
    snap("05-frage", L("sshTermy · DGX Spark", "sshTermy · DGX Spark"))

TERM_T = "sshTermy · DGX Spark"


@scene
def ghost():
    connect("Spark")
    for c in ["free -h", "docker ps", "systemctl status nginx", "clear", "df -h /", "docker ps"]:
        ty(c); k("Enter", d=1)
    ty("sys", d=0.15, after=2.5)
    snap("07-ghost", TERM_T)


@scene
def gefahr():
    connect("Spark")
    ty("ls /var/www"); k("Enter", d=0.6)
    ty("sudo rm -rf /var/www/*"); k("Enter", d=1.5)
    snap("04-gefahr", TERM_T)


@scene
def ziel():
    connect("Spark")
    k("F2", d=0.8); ty(L("Set up nginx as reverse proxy for my app on :3000", "Nginx als Reverse Proxy für meine App auf :3000 einrichten"))
    k("Enter"); until("docker --version"); time.sleep(1)
    k("Enter"); until("docker run", 20); time.sleep(1.5)
    snap("03-ziel-modus", TERM_T)
    k("Enter"); until("curl -sI", 20); time.sleep(1.5)
    k("Enter"); until(L("forwards port 80", "leitet Port 80"), 20); time.sleep(6)
    snap("11-ziel-fertig", TERM_T)


@scene
def agent():
    connect("Spark")
    k("F2", d=0.8); k("Tab", d=0.5)
    ty(L("Set up nginx as reverse proxy for my app on :3000", "Nginx als Reverse Proxy für meine App auf :3000 einrichten"))
    k("Enter"); until("docker --version"); time.sleep(1); k("Enter", d=1)
    until("docker run", 20); time.sleep(2)
    snap("16-agent", TERM_T)


@scene
def tunnel():
    connect("Spark")
    k("F4", d=1.2)
    snap("06-tunnel", TERM_T)


@scene
def dateien():
    connect("Spark")
    k("F5", d=2.5)
    snap("12-dateien", TERM_T)


@scene
def host():
    connect("Spark")
    ty("uptime"); k("Enter", d=0.5); ty("df -h /srv/data"); k("Enter", d=0.5)
    load()
    k("F6"); time.sleep(150)
    snap("15-host-server", TERM_T)


@scene
def ueber():
    k("F12", d=1.5)
    snap("08-ueber", "sshTermy")


@scene
def palette():
    connect("Spark")
    k("C-Space", d=1.5)
    snap("09-palette", TERM_T)


@scene
def satz():
    connect("Spark")
    ty(L("show the 10 biggest files under /var/log", "zeig die 10 größten Dateien unter /var/log"), d=0.01)
    k("C-g"); until("sort -rh", 20); time.sleep(1)
    k("M-h"); time.sleep(5)
    snap("21-satz-erklaeren", TERM_T)


@scene
def container():
    connect("Docker-01")
    k("F6"); time.sleep(4); k("c"); time.sleep(12)
    snap("22-container", "sshTermy · Docker-01")


@scene
def steckbrief():
    connect("Docker-01")
    k("F6"); time.sleep(4); k("p"); time.sleep(15)
    snap("23-steckbrief", "sshTermy · Docker-01")


def more_tabs(*names):
    for n in names:
        k("M-n", d=1); connect(n)


@scene
def tabs():
    connect("Spark"); ty("top -d 2"); k("Enter", d=0.5)
    more_tabs("Docker-01", "Web-01")
    ty("tail -f logs/access.log"); k("Enter", d=0.5)
    k("M-t", d=1.5)
    snap("18-tabs", TERM_T)


@scene
def geteilt():
    connect("Spark")
    load(40); ty("top -d 2"); k("Enter", d=0.5)
    more_tabs("Docker-01")
    ty(r"docker ps --format 'table {{.Names}}\t{{.Status}}\t{{.Ports}}'"); k("Enter", d=0.5)
    more_tabs("Web-01")
    ty("tail -n 30 -f logs/access.log"); k("Enter", d=0.5)
    k("C-t", d=1.2); k("4", d=6)
    snap("17-geteilt", TERM_T)


@scene
def begleiter():
    connect("Spark")
    k("M-k", d=1)
    ty("systemctl status nginx"); k("Enter", d=1.5)
    ty("sudo ss -tlnp | grep :80"); k("Enter"); time.sleep(8)
    k("M-j", d=1.5)
    snap("20-begleiter", TERM_T)


@scene
def kitest():
    k("s", d=1.5); k("C-t"); time.sleep(4); k("C-l", d=2)
    snap("10-ki-test", L("sshTermy · AI settings", "sshTermy · KI-Einstellungen"))


@scene
def sync():
    k("y", d=1.5)
    snap("13-sync", "sshTermy · Sync")


@scene
def protokolle():
    k("l", d=2)
    snap("19-protokolle", L("sshTermy · Session logs", "sshTermy · Sitzungsprotokolle"))


@scene
def switch():
    connect("core-sw01"); time.sleep(2); k("Space", d=2)
    k("F6", d=1); k("Enter"); time.sleep(12); k("F6", d=1.5); k("b"); time.sleep(10)
    snap("14-host-switch", "sshTermy · core-sw01")


@scene
def hilfe():
    connect("Spark")
    k("F1", d=1.5)
    snap("24-hilfe", TERM_T)


def gui(name, title, steps, secs=120):
    """Eigenes Fenster (-window) unter Xvfb (DISPLAY, z. B. :99 mit 1600x1000),
    gesteuert über SSHTERMY_GUI_SCRIPT, danach wie die anderen Bilder gerahmt."""
    import json
    for f in ("restore-tabs.json", "known_hosts"):
        try: os.remove(os.path.join(HOME, f))
        except OSError: pass
    json.dump({"start": "last", "w": 1400, "h": 860, "font": 16}, open(os.path.join(HOME, "window.json"), "w"))
    raw = f"/tmp/st/ans/{lang}-{name}-raw.png"
    script = ";".join(["wait:120", "text:demo1234", "key:enter", "wait:120"] + steps + ["shot:" + raw, "wait:30", "quit"])
    env = dict(os.environ, HOME="/srv/demo/local", NO_PROXY="localhost,127.0.0.1", HTTPS_PROXY="http://127.0.0.1:9",
               HTTP_PROXY="http://127.0.0.1:9", SSHTERMY_HOME=HOME, LANG=L("en_US.UTF-8", "de_DE.UTF-8"),
               SSHTERMY_GUI_SCRIPT=script, DISPLAY=os.environ.get("DISPLAY", ":99"))
    sp.run([BIN, "-window", "-no-intro"], env=env, timeout=secs, stdout=sp.DEVNULL, stderr=sp.DEVNULL)
    html = f"/tmp/st/ans/{lang}-{name}.html"
    open(html, "w").write(f"""<!doctype html><html><head><meta charset="utf-8"><style>
body{{margin:0;background:#0f1017;padding:28px}}
.win{{display:inline-block;border-radius:12px;overflow:hidden;box-shadow:0 20px 60px rgba(0,0,0,.55);border:1px solid #2a2e45}}
.bar{{background:#24283b;height:34px;display:flex;align-items:center;padding:0 14px;gap:8px;color:#a9b1d6;font:13px system-ui,sans-serif}}
.d{{width:12px;height:12px;border-radius:50%}}.t{{margin-left:14px}} img{{display:block;width:1400px}}
</style></head><body><div class="win"><div class="bar"><span class="d" style="background:#f7768e"></span><span class="d" style="background:#e0af68"></span><span class="d" style="background:#9ece6a"></span><span class="t">{title}</span></div><img src="file://{raw}"></div></body></html>""")
    env = dict(os.environ, NODE_PATH=sp.run(["npm", "root", "-g"], capture_output=True, text=True).stdout.strip())
    sp.run(["node", os.path.join(S, "snap.js"), html, os.path.join(OUT, name + ".png")], check=True, env=env)
    print("✓", name)


GUI_CONNECT = ["text:/", "text:Spark", "key:enter", "key:down", "key:enter", "wait:300", "text:j", "wait:300"]


def fenster():
    load(120)
    gui("25-fenster-host", L("sshTermy · own window", "sshTermy · eigenes Fenster"),
        GUI_CONNECT + ["text:free -h", "key:enter", "wait:60", "key:f6", "wait:3600"], secs=240)
    gui("26-fenster-palette", L("sshTermy · own window", "sshTermy · eigenes Fenster"),
        GUI_CONNECT + ["key:ctrl+space", "wait:200"])


def alle():
    """Alle Bilder einer Sprache in der richtigen Reihenfolge (die Protokolle
    brauchen vorherige Sitzungen, der Manager zeigt am Ende erkannte Systeme)."""
    prepare(); tm("kill-session", "-t", "g")
    entsperren()
    for f in (frage, ghost, gefahr, ziel, agent, tunnel, dateien, host, ueber, palette, kitest, sync,
              satz, container, steckbrief, tabs, geteilt, begleiter, switch, hilfe, protokolle, manager):
        f()
    fenster()


if __name__ == "__main__":
    for w in sys.argv[2:]:
        globals()[w]()
