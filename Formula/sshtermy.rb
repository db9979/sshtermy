# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.573"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.573/sshtermy_darwin_arm64"
      sha256 "56a9d64942fa75e7f8abc144d0a0ccfad31e9a1e307cc8569d38f0413342c115"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.573/sshtermy_darwin_amd64"
      sha256 "96debd5b32c1da750d035e24d945ce5cf42c721a1e79e8f39ce6953ba96cd53e"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.573/sshtermy_linux_arm64"
      sha256 "791dd9f61f443e70b0cb7ed80a0998e4c2750ff965d135781db673fa605d40fd"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.573/sshtermy_linux_amd64"
      sha256 "c3ceff6257946046035ba2eaeae37c7b64dff33345d72184bf1c288748ffc5c9"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
