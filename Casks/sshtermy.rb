# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
cask "sshtermy" do
  version "1.0.519"
  sha256 "e3cf3c9a3fcb37d1cf602a8449f46c7e372ea3b2d9a5d1337c78db215bf29ad8"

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
