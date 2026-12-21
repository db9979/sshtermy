# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.519"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.519/sshtermy_darwin_arm64"
      sha256 "9e8e6f6a4c1cd1bf839a2b997391fa87bd5bccf21c30dcf9b2c5b162c2f6d4fb"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.519/sshtermy_darwin_amd64"
      sha256 "0299d9e5d18d0211e7814c850835b56d147aad8be029ba86059c8c608ba69477"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.519/sshtermy_linux_arm64"
      sha256 "f8a72f19c42dde392aab452f82502d81a7b5337dd68de46e8ff5fc5d85daf144"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.519/sshtermy_linux_amd64"
      sha256 "7821fde49597ec2e28c0dff78f2ac07b7e6442401074fc2674a9a8f4c362cf52"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
