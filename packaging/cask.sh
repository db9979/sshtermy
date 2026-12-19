#!/bin/sh
# Schreibt den Homebrew-Cask der Mac-App für ein Release (Tap = dieses Repo):
#   packaging/cask.sh 1.0.42 dist/checksums.txt > Casks/sshtermy.rb
# Installation: brew tap db9979/sshtermy https://github.com/db9979/sshtermy
#               brew install --cask sshtermy
# Die Formel (Formula/sshtermy.rb) bleibt für alle, die nur den Befehl wollen.
set -eu
ver="$1"; sums="$2"
sha="$(awk '{f=$2; sub(/^\*/, "", f); if (f == "sshtermy_macos_app.zip") print tolower($1)}' "$sums")"
[ -n "$sha" ] || { echo "cask.sh: keine Prüfsumme für sshtermy_macos_app.zip" >&2; exit 1; }
cat <<RB
# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
cask "sshtermy" do
  version "$ver"
  sha256 "$sha"

  url "https://github.com/db9979/sshtermy/releases/download/v#{version}/sshtermy_macos_app.zip"
  name "sshTermy"
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"

  # sshTermy aktualisiert sich selbst (Über & Update, F12)
  auto_updates true
  depends_on macos: ">= :big_sur"
  conflicts_with formula: "sshtermy"

  app "sshTermy.app"
  binary "#{appdir}/sshTermy.app/Contents/MacOS/sshtermy"
end
RB
