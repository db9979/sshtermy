# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.495"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.495/sshtermy_darwin_arm64"
      sha256 "bbbdc7140e3e9014c0031458b5f47e4b5658b48768b37884a5d0a0bf3bbacf51"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.495/sshtermy_darwin_amd64"
      sha256 "0ce02739829a6b81d7d074b9a3bd859bee65bcbd388700889dfdcf80d0ab9719"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.495/sshtermy_linux_arm64"
      sha256 "bdcc3e4386e102ae0e308821769c179200e2359f02a6039e8565524d44c1a43d"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.495/sshtermy_linux_amd64"
      sha256 "bf47465d9ab796750a3246279c866a3fa1ae350ef0690ed0d56c2be6037b1fa2"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
