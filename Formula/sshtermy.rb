# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.643"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.643/sshtermy_darwin_arm64"
      sha256 "228fa1393f343e166577fecb14f8ef58f7b2d9172468a68fab31371f0da17efe"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.643/sshtermy_darwin_amd64"
      sha256 "2dfdf937383dd0ce98a7d1dedc0baeb0d58677a166412d6206ea651fa650b768"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.643/sshtermy_linux_arm64"
      sha256 "eb936d59ca22afd040c99bb70bb9b3107c5a97043dc314bc6045eeffc004cc95"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.643/sshtermy_linux_amd64"
      sha256 "ca8ebd1d0d953bb2def463691fbe07754969318dd9ceb042955464149cac6540"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
