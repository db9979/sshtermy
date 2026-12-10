# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.447"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.447/sshtermy_darwin_arm64"
      sha256 "d0435ab77c16108a05da1483ce0048e62cba3665fedd60057d73e02b9f034e89"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.447/sshtermy_darwin_amd64"
      sha256 "af9c7f18639cc29c1d0c55f5b5849aadb4efa098ceded39085bce3517b709109"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.447/sshtermy_linux_arm64"
      sha256 "f8d821906689f2d047b4553998b6b44d40706de15e30e7c140196bde4837b0b6"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.447/sshtermy_linux_amd64"
      sha256 "97874118906db9059838abd3af703208931fe5573e3723106508bf8b8ffc1298"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
