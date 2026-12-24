# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.653"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.653/sshtermy_darwin_arm64"
      sha256 "1b7ae364e46d472ab5a0790cff7564ff4177521d27299e4680a17c78dac4b608"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.653/sshtermy_darwin_amd64"
      sha256 "52307dc0c8e2ab4dbcf3c9b24237064c48c93529b409ff4decba55805411357e"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.653/sshtermy_linux_arm64"
      sha256 "821574f44a1496e1d7e358f6cda1ccae41b2906519e00e4aa86811ef600f627f"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.653/sshtermy_linux_amd64"
      sha256 "02c53270b25ee47b1e786b42c35698d9ee01be98733b21e2d0bcfd2ee06bf332"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
