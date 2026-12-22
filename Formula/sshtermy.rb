# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.601"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.601/sshtermy_darwin_arm64"
      sha256 "73b8166d7a4bdb29c2a18a34d24346edd30ee7db90685d8df79a01153befdc16"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.601/sshtermy_darwin_amd64"
      sha256 "a73ed7d74595d3a1c26d730f17a434465577de3a301f76241ea61cdee258b900"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.601/sshtermy_linux_arm64"
      sha256 "850c00b2d1ab13cd29bf54d4a7c2770c6006bbf3a59fabc3cd93440f261a7637"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.601/sshtermy_linux_amd64"
      sha256 "ad90b9ee391d585adf5a92842bfa818a364c6b3e986ab443abcb98a0f88a2204"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
