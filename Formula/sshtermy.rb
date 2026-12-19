# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.458"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.458/sshtermy_darwin_arm64"
      sha256 "660a3962bacfd302a4c09e5fb92c6ce4f3a7513da326756d610024c96f0ca7c5"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.458/sshtermy_darwin_amd64"
      sha256 "4afc6d45865e287ab7955bc430ef27acbbbe5e8d1fa0d7b6679c8bf701f3f322"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.458/sshtermy_linux_arm64"
      sha256 "92da556ed301d4c854386ca452c801fad4a7a0a40293c7781ff20c0a5f41b966"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.458/sshtermy_linux_amd64"
      sha256 "d59dcfdc16bcea54d6962079c0ce7e4fef3d5c088034fc8c3a009a18cb7a38c4"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
