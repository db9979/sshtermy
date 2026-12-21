# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.484"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.484/sshtermy_darwin_arm64"
      sha256 "4c5eb007e68374a7c1db37a5ddaa1f84debad5442fe61106bddc64eebf09db60"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.484/sshtermy_darwin_amd64"
      sha256 "8fdb0c66f7abd265ccad2f0bfb4c98ace0371340be1b59545056b4d497bc8155"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.484/sshtermy_linux_arm64"
      sha256 "1ed490c5c3b20d8e31e0cf3f7cf75327019e524032184d9c14301c395e2a516e"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.484/sshtermy_linux_amd64"
      sha256 "4561a843a1d62b24bdba9cbd55b25e0dacda1575f929a9ac0119455735b86d50"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
