# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.449"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.449/sshtermy_darwin_arm64"
      sha256 "dfd8e20c234962315f987e857974c41fa4b778f2cd252dd985132e4b080c8b93"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.449/sshtermy_darwin_amd64"
      sha256 "ab10d5030377c9742612588a6ec7c765b1121d1ecc586ddc65d1befb2b8e33c4"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.449/sshtermy_linux_arm64"
      sha256 "4cff1cdebeca95be92831733476bf9ca62f91df7aa9a69f8980e508bcc1a64dc"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.449/sshtermy_linux_amd64"
      sha256 "545dc186baf7c1094f5d67f0f29dcab5acb172e9d065a8c0ea36507330239fbf"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
