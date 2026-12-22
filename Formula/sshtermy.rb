# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.559"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.559/sshtermy_darwin_arm64"
      sha256 "b01fc3dcf5fff506df8bb5e7af601617092dc06eb9e89266b90414fe76da9690"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.559/sshtermy_darwin_amd64"
      sha256 "ce82598bf09ba288b5cc598bf8e2beb27a5bb1c96a990815b9d6a2013e88e175"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.559/sshtermy_linux_arm64"
      sha256 "c87162bede10146e5ad262e20ba6b817247ade2f772c3a80dc729c43367c7362"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.559/sshtermy_linux_amd64"
      sha256 "ce21d3b8f4a6f74584aa41d94971ad7315cf711c91ba15832633046a2603aa78"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
