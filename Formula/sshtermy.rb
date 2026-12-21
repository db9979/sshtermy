# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.491"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.491/sshtermy_darwin_arm64"
      sha256 "6fc333028162cad67380882eb81970c7bc10e4b790441dede4f3ceeccd345fa2"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.491/sshtermy_darwin_amd64"
      sha256 "47217eb459ca8418f77d04d6039dd7efdfa9b0e0f668b52eaf152d747c07b2fd"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.491/sshtermy_linux_arm64"
      sha256 "8be596a83ebbec29899f0b0159e9360b5964af97d13c0b7f46fec664d6c29050"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.491/sshtermy_linux_amd64"
      sha256 "afe9e060b6150d1239825c14ff4dc7b1c70572dc2c5a8be0f6d517041c822879"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
