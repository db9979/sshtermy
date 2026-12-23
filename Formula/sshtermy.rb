# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.629"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.629/sshtermy_darwin_arm64"
      sha256 "91ba6d95788b7eb160a87219b0c8ba196a8baa30dabbaf2cb012adc05c643d6f"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.629/sshtermy_darwin_amd64"
      sha256 "b7b1d7d0a18b6617334ed58bcfac79a26f6ea9519c697f03c48f01aad3bb483f"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.629/sshtermy_linux_arm64"
      sha256 "3856cf8519c95d1d70ff2841f86ec62d777ad35ec028a93cc4f68f61bae43c57"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.629/sshtermy_linux_amd64"
      sha256 "4e9500351f0ac675bfea0ed72efb251d4b2ad1353ce30dd3af3392d8cdcaaa59"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
