# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.541"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.541/sshtermy_darwin_arm64"
      sha256 "d1b24d3efe1cd4a56f034b80d408b1e8c04474e1a09075f9e373b039b142a1e5"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.541/sshtermy_darwin_amd64"
      sha256 "644d21898f2fe1dc2f1109649a5855a271f3131963760c39927e8e88761cd3b0"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.541/sshtermy_linux_arm64"
      sha256 "49f2a906f20fcff7c8f2f5f8cb23160df36002537fb29f1c87304ca62eec265b"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.541/sshtermy_linux_amd64"
      sha256 "4b34e1e0bbb118d3bd42f23cdee3ccc9335e9f51408a90e9d7ef12f22c4c6cbd"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
