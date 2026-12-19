#!/bin/sh
# sshTermy installieren (macOS und Linux):
#
#   curl -fsSL https://raw.githubusercontent.com/db9979/sshtermy/main/install.sh | sh
#
# Lädt die neueste Version aus den GitHub Releases, prüft die SHA-256-Summe und
# legt sie ab:
#   macOS: ~/Applications/sshTermy.app (Mac-App mit Menüleiste, Apple Silicon + Intel)
#   beide: Befehl ~/.local/bin/sshtermy
# Über curl geladene Dateien bekommen keine Quarantäne-Markierung, deshalb
# blockt Gatekeeper die App nicht. Auto-Update funktioniert danach wie gewohnt.
set -eu

REPO="db9979/sshtermy"
BASE="https://github.com/$REPO/releases/latest/download"

say() { printf '%s\n' "$*"; }
die() { printf 'sshTermy: %s\n' "$*" >&2; exit 1; }

case "$(uname -s)" in
Darwin) os=darwin ;;
Linux) os=linux ;;
*) die "nur macOS und Linux; für Windows die .exe aus den Releases nehmen" ;;
esac
case "$(uname -m)" in
arm64 | aarch64) arch=arm64 ;;
x86_64 | amd64) arch=amd64 ;;
armv7* | armv8l | armhf) arch=arm ;; # 32-Bit-System, z. B. Raspberry Pi OS armhf
riscv64) arch=riscv64 ;;
*) die "Prozessor $(uname -m) wird nicht unterstützt" ;;
esac
# Rosetta: ein x86-Terminal auf Apple Silicon meldet x86_64.
if [ "$os" = darwin ] && [ "$arch" = amd64 ] && [ "$(sysctl -n hw.optional.arm64 2>/dev/null || echo 0)" = 1 ]; then
	arch=arm64
fi
asset="sshtermy_${os}_${arch}"
# macOS: die fertige App (Universal, Apple Silicon + Intel)
[ "$os" = darwin ] && asset="sshtermy_macos_app.zip"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT INT TERM

say "Lade $asset …"
curl -fsSL -o "$tmp/$asset" "$BASE/$asset" || die "Download fehlgeschlagen"
curl -fsSL -o "$tmp/checksums.txt" "$BASE/checksums.txt" || die "checksums.txt fehlt"

want="$(awk -v n="$asset" '{f=$2; sub(/^\*/, "", f); if (f == n) print tolower($1)}' "$tmp/checksums.txt")"
[ -n "$want" ] || die "keine Prüfsumme für $asset"
if command -v shasum >/dev/null 2>&1; then
	got="$(shasum -a 256 "$tmp/$asset" | awk '{print $1}')"
else
	got="$(sha256sum "$tmp/$asset" | awk '{print $1}')"
fi
[ "$got" = "$want" ] || die "Prüfsumme stimmt nicht, Download verworfen"

if [ "$os" = darwin ]; then
	# sshTermy.app: Programm unter Contents/MacOS/sshtermy, startet per
	# Doppelklick im eigenen Fenster mit Mac-Menüleiste (internal/gui).
	app="$HOME/Applications/sshTermy.app"
	mkdir -p "$tmp/app" "$HOME/Applications"
	(cd "$tmp/app" && unzip -q "$tmp/$asset") || die "Entpacken fehlgeschlagen"
	[ -x "$tmp/app/sshTermy.app/Contents/MacOS/sshtermy" ] || die "App unvollständig"
	rm -rf "$app"
	mv "$tmp/app/sshTermy.app" "$app"
	bin="$app/Contents/MacOS/sshtermy"
	xattr -dr com.apple.quarantine "$app" 2>/dev/null || true
	# Finder/Launchpad sollen die neue App gleich sehen.
	/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister -f "$app" >/dev/null 2>&1 || true
	say "App: $app (im Finder unter Programme, oder per Spotlight „sshTermy“)"
else
	chmod 755 "$tmp/$asset"
	bin="$HOME/.local/share/sshtermy/sshtermy"
	mkdir -p "$(dirname "$bin")"
	mv -f "$tmp/$asset" "$bin"
fi

mkdir -p "$HOME/.local/bin"
ln -sf "$bin" "$HOME/.local/bin/sshtermy"
say "Befehl: ~/.local/bin/sshtermy ($("$bin" --version 2>/dev/null | head -1 || true))"
case ":$PATH:" in
*":$HOME/.local/bin:"*) ;;
*) say "Hinweis: ~/.local/bin ist nicht im PATH. Für zsh: echo 'export PATH=\"\$HOME/.local/bin:\$PATH\"' >> ~/.zshrc" ;;
esac
say "Fertig."
