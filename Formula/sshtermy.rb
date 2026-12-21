# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.474"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.474/sshtermy_darwin_arm64"
      sha256 "f57b3dc21e144c877b5338648645bb1b91df7fefdfd4bdcccb03dd686750fd4c"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.474/sshtermy_darwin_amd64"
      sha256 "790581f7bf9b084c3bf7b7aae947ba740b3b6b7c2ed60377eed2890e9b03cf4a"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.474/sshtermy_linux_arm64"
      sha256 "0f6a702ee1cf9357d0c09c3b97050512aed6d6a192025cf36a3dd99036672bcf"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.474/sshtermy_linux_amd64"
      sha256 "142f57662c6b3fa2f113ed359dce2ea159644e7c4cb321df051667b5356b003f"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
