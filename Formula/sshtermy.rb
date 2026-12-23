# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.626"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.626/sshtermy_darwin_arm64"
      sha256 "a24f63cea6f0c451940efa45e659a65bc79c04407c11c137faa9b13219db5dc2"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.626/sshtermy_darwin_amd64"
      sha256 "a294046283277a8da493d711f03a96b413e86b6e7a64eec36b210662cd3c8148"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.626/sshtermy_linux_arm64"
      sha256 "0de45f6a1e2c5d884781338b50a4a54b75e54635cea773aace1fb4ca0ef37e6c"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.626/sshtermy_linux_amd64"
      sha256 "9ef5bfd97eea7a6d8596bc983fb4c10faa5a60e7d5c3ca16feebc465c0b4b798"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
