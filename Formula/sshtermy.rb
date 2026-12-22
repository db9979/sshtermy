# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.595"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.595/sshtermy_darwin_arm64"
      sha256 "f6a0536e6b6298cd48222f5dba0366aeefa1ae658cdbc24c57f477f2dfd2c10c"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.595/sshtermy_darwin_amd64"
      sha256 "1f14749fdc03432dd75cd9a8036cc01bcc5ade3b6b942756c49e92dbf4ef7a81"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.595/sshtermy_linux_arm64"
      sha256 "d7013e420be313df789ca54abff35487187d27b6b9593764977a08b213bf2aad"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.595/sshtermy_linux_amd64"
      sha256 "9bffe38c537d0b34e098b637ac06bb3dae61c9e2f0f01c7d8714fb139c624b8e"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
