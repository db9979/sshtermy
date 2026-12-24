# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.646"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.646/sshtermy_darwin_arm64"
      sha256 "174e0999fe221c6638f2237bf723feb11cf58e985026e6044d5bea813c91aea9"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.646/sshtermy_darwin_amd64"
      sha256 "6986603eee74aa45c07bc5474143a04382b2a5cceefcce6d45deb7abae5bc41c"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.646/sshtermy_linux_arm64"
      sha256 "a631f691bd7420df418117a38ec1a8811053a7d7d1f445247b07e5e9e191b79d"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.646/sshtermy_linux_amd64"
      sha256 "18087bcaca9626e4cb5ba72551eca5946d68f0ca52b632b51ae4e1f6f024dda1"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
