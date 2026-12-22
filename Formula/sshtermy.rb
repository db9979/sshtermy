# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.584"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.584/sshtermy_darwin_arm64"
      sha256 "0d2c85710ad86bc8811f1f49856a1ddc64362e9d607c60564f3268859b80495f"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.584/sshtermy_darwin_amd64"
      sha256 "2dc6d57635310b1cae71fa2035a427394af2923e2d6542660f815f7ff3f73f0e"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.584/sshtermy_linux_arm64"
      sha256 "8f633add17fda5762a6b5ff94d1e0017c60a9fd8c7bb4b28c9b8bfee3cef1d54"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.584/sshtermy_linux_amd64"
      sha256 "ac26c603f1896b8a8bc2030212d778b43b6842c3b0c46a4a7fcbe03d0d644be5"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
