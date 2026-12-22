# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.613"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.613/sshtermy_darwin_arm64"
      sha256 "ad3791ef28baceaca247d264a37bacfe0cce4cd815fe0a0be1cc5d04322e4762"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.613/sshtermy_darwin_amd64"
      sha256 "dc6c8d53eee7017eaf30720abc02285c06994a1609888cd6ffe8d8e33207736e"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.613/sshtermy_linux_arm64"
      sha256 "16e903bfb1fcc15b0405461d29fe7ca4f98ce29b2d93b893bcf6124112bfa38d"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.613/sshtermy_linux_amd64"
      sha256 "880cd0af8bf9809f9909fb081690b3f1425864e218b4f7c72d4dec526321ced0"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
