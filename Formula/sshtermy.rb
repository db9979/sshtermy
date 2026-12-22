# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.589"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.589/sshtermy_darwin_arm64"
      sha256 "d12732257d3be77dc37d0967e3767e7ab7a36833025d398866372c21ba039e72"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.589/sshtermy_darwin_amd64"
      sha256 "9949d9925ebd2e1ee258762a7e30448a7e73c945230f3022774b6bccdf74dc93"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.589/sshtermy_linux_arm64"
      sha256 "e84a83d0aaf7c209408bfac9e841f78df24f6190d47203a04b0ae2aa3ebf3e7b"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.589/sshtermy_linux_amd64"
      sha256 "5f8169f4490300fc2cf114fa5f290bcff933e11a724dc78f4b01eb474681f124"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
