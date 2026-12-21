# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.533"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.533/sshtermy_darwin_arm64"
      sha256 "e387c5d2cc211d87bd347f836db4ab6263e7d0465c7019e396e62d8f18e56def"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.533/sshtermy_darwin_amd64"
      sha256 "47e6a9ef0ebcf388065c2766ae001f0314792c60ff2006aafa6ee5cd1b35fa9b"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.533/sshtermy_linux_arm64"
      sha256 "c7e35a70a8d437d48be5aca4aef3b029c297b233e9afcf23d5093083c723d965"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.533/sshtermy_linux_amd64"
      sha256 "0ccaaa9465dcb9d892a4e2117c5d5f1cb34b6d2a491fe4724fbc42fd11f0ed24"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
