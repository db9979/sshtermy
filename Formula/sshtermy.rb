# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.497"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.497/sshtermy_darwin_arm64"
      sha256 "d097101734357c7b22041b6312867b995d9e235ead6406738e2ac4da7ccdbd91"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.497/sshtermy_darwin_amd64"
      sha256 "ce4edfa49b75758146e07350acef0c18af952a45916948ff347b3e947d0dfb0c"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.497/sshtermy_linux_arm64"
      sha256 "07c1b0086bbeffc404cbb9393043c063d3a48c67536f52a5fbcd0a31937aac66"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.497/sshtermy_linux_amd64"
      sha256 "feaef4017b7c192e4e34e4b14f1a2dee85a305de200b4dd9c6a1d9d5921f9d39"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
