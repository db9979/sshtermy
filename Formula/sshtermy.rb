# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.651"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.651/sshtermy_darwin_arm64"
      sha256 "9384ff4f875c5e90dcfd749bbe8bd17d456d7d136955e58033b78e537e285ed1"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.651/sshtermy_darwin_amd64"
      sha256 "f1926b068489e484e65198f1234a904cb2a075ab4fa80f69875f49d2cf9b2185"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.651/sshtermy_linux_arm64"
      sha256 "ea7a60e8f4baed0d9a970ec9039edfc8fa5f0428d365b9ac4f90c382207daa1c"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.651/sshtermy_linux_amd64"
      sha256 "e469cef360363174aba64f5a2101d3c9649a65b2c27a9e6441d947985a014d23"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
