# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.555"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.555/sshtermy_darwin_arm64"
      sha256 "a3f637a274a6dddfce470e54eec816c3b651b682c1d39516d1e5f39924d2bd82"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.555/sshtermy_darwin_amd64"
      sha256 "50bb6e68ebfdc0efa9ebd9570b4c3d9e2bd507d18e871a3ecf3c13b04fd4a505"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.555/sshtermy_linux_arm64"
      sha256 "c48169d4b37237edd0d49d97107ca21a4f129b26c7ef9ab2ba34325a618e9449"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.555/sshtermy_linux_amd64"
      sha256 "a4879e115aa538efe632823579766c01c9560929f70ca2fbc3dfca45df27a451"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
