# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.562"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.562/sshtermy_darwin_arm64"
      sha256 "d37eef5d10837f6521a188415be769f5128614818341042c3f901f165beb897a"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.562/sshtermy_darwin_amd64"
      sha256 "0857c276f62c9dad15f1d809d102dbd080fdeff97fc6de7f9d5eb9c665e551b8"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.562/sshtermy_linux_arm64"
      sha256 "eff05f3c31fa6664bdb2919c9aa74d692ab5fa25689733f1f586e9fafa8c5441"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.562/sshtermy_linux_amd64"
      sha256 "78d65f35ebc003804b864c1ec582c19366d0fe3e08cfa2402456975b2fec9995"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
