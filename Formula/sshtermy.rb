# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.565"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.565/sshtermy_darwin_arm64"
      sha256 "3bd93217fec547b28853f6bb1d8adca7aabbcff861f1c3055ecdf2309adb4def"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.565/sshtermy_darwin_amd64"
      sha256 "dfb17a0463e6ba4c68de13c850d8df6b48d3e78908ea2a3316ffe003e7680c67"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.565/sshtermy_linux_arm64"
      sha256 "b899e48bf2ca3c32d44797b2b35cbba7b8bc2e22ddd25477ab79de4b3ef243e1"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.565/sshtermy_linux_amd64"
      sha256 "f1252054bd05b55aa52d0b3506e4d9030b69dd51c8337d5f66808dd09e1f4199"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
