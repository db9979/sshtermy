# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.625"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.625/sshtermy_darwin_arm64"
      sha256 "06074cee8cc072e45d3322dd76e171e0e88fb1f5bc2d51d39e5febc8758a6c99"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.625/sshtermy_darwin_amd64"
      sha256 "42207fd795cdda36e7b4143f7388c0032212daef8f808e5e99ec6e8b115f4cd2"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.625/sshtermy_linux_arm64"
      sha256 "2bf094c8ad07b2fde0fbbbf4bb9c0a714c5a43236a409a42525ab2e902349152"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.625/sshtermy_linux_amd64"
      sha256 "3aaac8ec3fd7ae380d98c95d3dc79cad3d2a9cd498b43846d06f3da687854945"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
