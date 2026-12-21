# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.543"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.543/sshtermy_darwin_arm64"
      sha256 "7bfb72d94fe05834b31921a4b11b895198eabf2b55bfcc5256c288c5aeb8b9dc"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.543/sshtermy_darwin_amd64"
      sha256 "f6d5e2fd308437b4182be606dfcac72cab2bdb8555c8ef9e25ba91e6e6efed9f"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.543/sshtermy_linux_arm64"
      sha256 "f8fc9b8904743d7f8cf85bea783224f8e3c59014e0541f6268d9ee6e7cee6c0c"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.543/sshtermy_linux_amd64"
      sha256 "9f224d97a31198be33f4b27cba5c9058c92d60678f7d208f74e419cc33bb53f8"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
