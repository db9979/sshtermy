# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.527"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.527/sshtermy_darwin_arm64"
      sha256 "fe021885ae54ab6435019d2e217e9bdceac889cfb9fc96780c99e092043f9fe6"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.527/sshtermy_darwin_amd64"
      sha256 "ff27b295226597c2add5cbefc18b02f1105c3e36b496f6cbf38d9d35f7b00a2b"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.527/sshtermy_linux_arm64"
      sha256 "a98c962af8003049b71d7f63ff44001e098333fb783b1e397afcfeff94eab5bc"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.527/sshtermy_linux_amd64"
      sha256 "bcce2e3fbc783f9cfe17e51ba54d030c90df37508c9dc7b4bdfc73a44e474588"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
