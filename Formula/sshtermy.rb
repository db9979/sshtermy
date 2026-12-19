# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.462"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.462/sshtermy_darwin_arm64"
      sha256 "23cdc668eb1ba86cd842a58221c90625b6947658cf405ebc13192162fa10c0bb"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.462/sshtermy_darwin_amd64"
      sha256 "34c21df51df534dc57ca734ad834036e7638f0b1f3d51823add44416680f1b14"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.462/sshtermy_linux_arm64"
      sha256 "41812572cc7e9d79570afd2bd6d2cf2930b3b0132ebb76922242a3d4362b5c00"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.462/sshtermy_linux_amd64"
      sha256 "ef4258ed7aad968c2c5bb4ec6eda4d35b48141f830c832aa68ecd0f5ad376bbc"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
