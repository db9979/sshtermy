# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.577"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.577/sshtermy_darwin_arm64"
      sha256 "7b08018cb3540e927fd7e8f50f6b827dc16f35664a10839d613e1f9200bf0d3e"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.577/sshtermy_darwin_amd64"
      sha256 "8e841613972976f7a2acdf6dfc583b318e34cf0889d2397749252abda610f191"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.577/sshtermy_linux_arm64"
      sha256 "eb3bab6ad4b71987d7b0e5091f3178928f39e64f0e1adb034949ac016a5e6eea"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.577/sshtermy_linux_amd64"
      sha256 "762a92ebb6eaf598ad4341bdfaa25b0b6f6aef89bd2799dea460bb16f96799a1"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
