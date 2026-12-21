# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.522"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.522/sshtermy_darwin_arm64"
      sha256 "2052d477144752bb9c27c9454313f1a6123cdb9fcdfe2810098a45c3d1bb130e"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.522/sshtermy_darwin_amd64"
      sha256 "d420ca9fe625a204f8aaa07bb20288b51a2b36b7bbe12a2e46a861f166a6ca6d"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.522/sshtermy_linux_arm64"
      sha256 "bf79ed1cff28d17978e093ba1e5f14ee34604cce059cf8b2c8359fb826cc4a98"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.522/sshtermy_linux_amd64"
      sha256 "f9a8c058e5f0207309af1dacbe71ea41fad7e0052ae235e7a0acb10788a44f97"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
