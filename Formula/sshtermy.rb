# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.615"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.615/sshtermy_darwin_arm64"
      sha256 "eaaa46eda25ab55c8a2bed6a90a671bad5452983beb79c5aee43992a531143d7"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.615/sshtermy_darwin_amd64"
      sha256 "fb9a756a3290bf54e1b2c3759cbc2d3438196a8085fc6787414783ef53afa4d4"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.615/sshtermy_linux_arm64"
      sha256 "d2559c10b6c143abed65605592e8ad3c1006aaaba8119b3bbd7b2f542840c13e"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.615/sshtermy_linux_amd64"
      sha256 "396aebff7513d43082f0d26c19092908c01a3eaac5604800cd0e7f10375b599f"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
