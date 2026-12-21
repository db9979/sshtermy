# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.547"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.547/sshtermy_darwin_arm64"
      sha256 "736dd3d27aaf5d315911c2d8003f9a327ff0f54a348172bdbae5e8e1663dfa52"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.547/sshtermy_darwin_amd64"
      sha256 "ef41e42376c89333f41eaf1706757129a854c3ed6015fb74af5e3cc8e14df83f"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.547/sshtermy_linux_arm64"
      sha256 "fbb5f013ee0de72f038023e482cc7df9837942a61973ca909a2ca63c62f09f69"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.547/sshtermy_linux_amd64"
      sha256 "bba7fd9697f1763380efd9a33be138f4a77f3f40246157bcc2e956df9fcc36eb"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
