# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.590"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.590/sshtermy_darwin_arm64"
      sha256 "dbd06677b80190080f57bc7b9b53ad2de751922d68eb215e1c426da8342685c2"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.590/sshtermy_darwin_amd64"
      sha256 "6d94e8a46d1e12e2647da0d7925e874dfed1a0851761db1e1c59d5b3eaf9e88e"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.590/sshtermy_linux_arm64"
      sha256 "db7bf0dc265ce462ae95ebc641d56069b29901562c58d41b66bf10ef0713f6f2"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.590/sshtermy_linux_amd64"
      sha256 "8bd1cfe80607fa64a993db476299cf95fbc2fdc7c3723539e377424373203dcb"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
