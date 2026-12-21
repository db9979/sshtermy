# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.500"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.500/sshtermy_darwin_arm64"
      sha256 "6ce36659be0b54a8a5afdd535d9a6805b0e0e855f0e8ed99cf30c1854d471525"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.500/sshtermy_darwin_amd64"
      sha256 "021fbc0a444958e55ab2392a9300a0c86df0ff5c82db2e8ce0b5728bfa05db2e"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.500/sshtermy_linux_arm64"
      sha256 "ca65bbc2f448eb356ed7ba1072afe7b7f965e830d61e78428c3e7d99df04efc6"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.500/sshtermy_linux_amd64"
      sha256 "b92d7310b8af0515df5ffcff6de8483db8fc029a65241e12d938fabe2694f19f"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
