# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.551"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.551/sshtermy_darwin_arm64"
      sha256 "c7a15e1b123adec1a38697610fcc54a160d250cba794837f30a00949d9357fea"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.551/sshtermy_darwin_amd64"
      sha256 "f96305f849d9827108d20cdb780e766fd94044d43eb360349b49eae758c6f986"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.551/sshtermy_linux_arm64"
      sha256 "b8d63dac10532d2d8e0cdc26975e73daf147600e1e597e63e1f0e577fd0f0b25"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.551/sshtermy_linux_amd64"
      sha256 "bfacfb3bda31e570f6a426d5d087cd5d68f8e4fee4e90bf29ccecfab5a106c7e"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
