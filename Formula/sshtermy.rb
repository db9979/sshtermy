# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.578"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.578/sshtermy_darwin_arm64"
      sha256 "def13a4fe6baebfd5220f144f9d5ac2c7823a6c5e40edd65bb449869fb751f8f"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.578/sshtermy_darwin_amd64"
      sha256 "5f278e3a58f2869788f9edb7957281da3e2bac9ebf61f7a952821b803361bf99"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.578/sshtermy_linux_arm64"
      sha256 "2092c4dbd470743f9cfda2bae433ea3f89a307dffe05c6bb8e4132d50b78524b"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.578/sshtermy_linux_amd64"
      sha256 "20873733a49dcbbfe7d901ac9c23166703330251579d94c5db911e29c3ba143e"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
