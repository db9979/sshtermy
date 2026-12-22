# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.597"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.597/sshtermy_darwin_arm64"
      sha256 "73c1ff14b800ef8069521613ddb910f84c9c253a895a6eaae5fc7126a697b367"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.597/sshtermy_darwin_amd64"
      sha256 "ae222e87b445e3f748ee48142bdeb8b1b162ea8780509f3ce4911967e5751aed"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.597/sshtermy_linux_arm64"
      sha256 "7d76995d3a5f5af475994cd3130f7e4d3d4ca3283089eec5f5e405e952b476c8"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.597/sshtermy_linux_amd64"
      sha256 "e9157a990846cabcbfaa14c8ea84a3e6f709cd1ef34836c29ab94e9c9011cf12"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
