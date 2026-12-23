# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
cask "sshtermy" do
  version "1.0.639"
  sha256 "a78c084ddbac08e598c7b9bea5c1be9ab938ecb9188f4695764b95d226da554c"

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
