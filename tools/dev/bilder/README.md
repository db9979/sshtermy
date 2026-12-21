# Bildschirmfotos für README und Webseite (docs/bilder)

Echte Aufnahmen der App: sshTermy läuft in tmux (140×40, Echtfarben) gegen den Test-SSH-Server,
den Attrappen-Switch und ein Demo-LLM. `shots.py` drückt die Tasten, holt das Bild mit
`tmux capture-pane -e` und rendert es über `../ansi2html.py` + Playwright (`snap.js`, 2× Pixeldichte).
Die zwei Fenster-Bilder (25, 26) kommen aus dem eigenen Fenster (`-window`) unter Xvfb.

```sh
# App mit echter Versionsnummer
go build -ldflags "-X github.com/db9979/sshtermy/internal/version.Version=1.0.480 \
  -X github.com/db9979/sshtermy/internal/version.Commit=$(git rev-parse --short HEAD)" -o /tmp/st/sshtermy ./cmd/sshtermy
(cd tools/dev/devsshd && go build -o /tmp/st/devsshd .)
go build -o /tmp/st/fakeswitch ./tools/dev/fakeswitch

# Demo-Rechner: entfernte Home mit app/, logs/access.log …, lokale Home mit Downloads/, Projekte/
mkdir -p /srv/demo/home/.ssh /srv/demo/local/.ssh
# Schlüssel ~/.ssh/id_ed25519 (in /srv/demo/local und $HOME) und seinen .pub in /srv/demo/home/.ssh/authorized_keys
echo "127.0.0.1 web-01.lan db-01.lan docker01.lan backup.lan dgx-spark.lan nas.lan pi.lan core-sw01.lan" >> /etc/hosts

PATH=$PWD/tools/dev/bilder/fakebin:$PATH DEVSSHD_PS1_HOST=1 DEVSSHD_HOME=/srv/demo/home HOME=/srv/demo/home /tmp/st/devsshd &
/tmp/st/fakeswitch 127.0.0.1:2323 &
Xvfb :99 -screen 0 1600x1000x24 &

cd tools/dev/bilder
DEMO_LANG=de python3 demollm.py &      # Port 11434
DISPLAY=:99 python3 shots.py de alle   # → docs/bilder/*.png
# Englisch: demollm.py mit DEMO_LANG=en neu starten, dann
DISPLAY=:99 python3 shots.py en alle   # → docs/bilder/en/*.png
```

Einzelne Szenen: `python3 shots.py de prepare container` (Namen siehe `alle()` in `shots.py`).
Die Attrappen in `fakebin/` (docker, df, hostname, systemctl …) antworten je nach Benutzer
(`DEVSSHD_USER`) wie web-01, docker01, db-01 usw. Braucht tmux, Xvfb, Node mit Playwright und Python 3.
