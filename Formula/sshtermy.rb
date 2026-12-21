# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.503"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.503/sshtermy_darwin_arm64"
      sha256 "5c5e9f9a5ef7e784193f4b995ae8cc3cce8bf4bb44ac080d314321f175372df8"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.503/sshtermy_darwin_amd64"
      sha256 "90d383607a848f9fea215d098e7fde11265b6e1e451eea3497e355e876ef6e38"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.503/sshtermy_linux_arm64"
      sha256 "0cf4506b63827e63ee89dd87772b64ccfd1b56e312e909cc9a12f5fcb2150ea7"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.503/sshtermy_linux_amd64"
      sha256 "91b219973f8254f3ad00d2c22aa66f9ee88d64f04989c3357c6b3f3e1ce70f26"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
