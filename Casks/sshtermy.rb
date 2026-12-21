# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
cask "sshtermy" do
  version "1.0.555"
  sha256 "f7249749f82e505ed8755b7a9e023db6108109e96c92268e3341c3eacd247741"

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
