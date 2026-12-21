# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.520"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.520/sshtermy_darwin_arm64"
      sha256 "c04d7c5eeff972b2ad98f895483ff1e07415140b15fb9858ce748b484a2a3703"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.520/sshtermy_darwin_amd64"
      sha256 "f7cfb790a9ddc529967ba9ecf78784ebed332c9a06026ea4577b3099f995b318"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.520/sshtermy_linux_arm64"
      sha256 "0be91b57be4264d1b3d4dca59eddb685cc9c6d0c1e87e91d30d58dbb65fae690"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.520/sshtermy_linux_amd64"
      sha256 "a54161bb933fc44ce403f4bb0dcd3d1453a3f3f9671d05c0b397fafd70354bf6"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
