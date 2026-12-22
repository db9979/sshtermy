# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
cask "sshtermy" do
  version "1.0.595"
  sha256 "f0c0274b4a97bf7edfa5afbf672e756b5c0441ee23f541765db0e678d1be1e72"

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
