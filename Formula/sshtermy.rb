# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.492"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.492/sshtermy_darwin_arm64"
      sha256 "1c7f56f2ff38be79d3c94e8aa0b6933bcd2c4400985f40a033690865035eeb07"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.492/sshtermy_darwin_amd64"
      sha256 "025c71e9e3b3a2fa0550e02237cc0b81fc6a78158f110ce133d42bf91b656291"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.492/sshtermy_linux_arm64"
      sha256 "3268ae0b7bfc569271d10a85dcd8b0e392d94bed4abd6309e9e121bafd892ec7"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.492/sshtermy_linux_amd64"
      sha256 "fec24569e82d594358a6385be84f39c107864e22638c8618860d89cc522357c3"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
