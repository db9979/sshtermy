# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
cask "sshtermy" do
  version "1.0.589"
  sha256 "e9ff7ac0c6d53ba62c72059ff813204f991e059fa5f5a2329780076960723831"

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
