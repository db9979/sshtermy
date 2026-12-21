# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.487"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.487/sshtermy_darwin_arm64"
      sha256 "2d611e5712feac852e0fc76e0eff26a5e70d7b8a82a9709edb9c4ebb6cb15900"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.487/sshtermy_darwin_amd64"
      sha256 "d36ad677f8984b2b6173820e01079e697f29d677b2eeda8cd403f233beba2bd8"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.487/sshtermy_linux_arm64"
      sha256 "6e550bad638e838c23f9a60e8d24225b8c1c607a18298cfa8708b18adedab749"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.487/sshtermy_linux_amd64"
      sha256 "b5bc25108cd15209d37954978fd0aebaeaf16c362abf2fe5b3cd5b49e2b169b5"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
