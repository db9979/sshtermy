# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.641"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.641/sshtermy_darwin_arm64"
      sha256 "1a6ec00942d7a096eb97f2c8a5e75f3a672aa8e76473171ace9d7b78ac3ec54b"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.641/sshtermy_darwin_amd64"
      sha256 "a9bc0d9f3a6d044eb867dcd436f3bfb292d1e79b4dc550d96616d74048a0fd13"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.641/sshtermy_linux_arm64"
      sha256 "249e0231c09b7bd28bf8abdcceadc7576da0644aadf5e9ab784ad697996f39e4"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.641/sshtermy_linux_amd64"
      sha256 "4e18203db1f73fa0813f17557367f0e5e629fba5eb4127bf3e2b4ae86b72a712"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
