# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.480"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.480/sshtermy_darwin_arm64"
      sha256 "b4387190239fe2bfaf3e313e183327e3d5ec597c7d559484efe2512a6a99b70a"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.480/sshtermy_darwin_amd64"
      sha256 "6159443622f576b44c15568d66a57e555bc7a83fe571bbe4e346dde92c0d1d30"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.480/sshtermy_linux_arm64"
      sha256 "59b9a6d1382d2430808c7513a0d00b9368b8c6a027b7424ca339157b9b190328"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.480/sshtermy_linux_amd64"
      sha256 "70045656e5c4e697ae79832fba9a73c82ecf00cdbaa14143922ed0b1798b5a91"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
