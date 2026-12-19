# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.456"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.456/sshtermy_darwin_arm64"
      sha256 "cf9761666752a137534317aab10fd239ebd2719c0d212110e66cb24375c61bd1"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.456/sshtermy_darwin_amd64"
      sha256 "1b9d7982e32131f76dc305986c2d4a0874fb897932fd195bf9705b27a2fa2fb9"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.456/sshtermy_linux_arm64"
      sha256 "1556c05b81f47b85f423f29889a242af2b602fd8241732002852a20f5503c733"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.456/sshtermy_linux_amd64"
      sha256 "47bf5705487451074015d9ebcf053b30f200ec5eb67424f337d0c5bc27f96bb5"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
