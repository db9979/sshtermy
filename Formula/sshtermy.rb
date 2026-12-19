# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.452"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.452/sshtermy_darwin_arm64"
      sha256 "c155018d47d86407a3e329639492713637eb7ce1938670201264a3f0a256ce3b"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.452/sshtermy_darwin_amd64"
      sha256 "1bb8b5fc351bb2ad5af18d44272608b411d423c28d7b97eeeec27e9eba043684"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.452/sshtermy_linux_arm64"
      sha256 "13ef5e7f6d503321251d1d33030ec4067acbd12b9a91eb07e401bafb2a120a04"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.452/sshtermy_linux_amd64"
      sha256 "24f6b414e2fe6e6d67782809bcf806e84f1262a8b80d9256baeac94836f0f44f"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
