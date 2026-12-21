# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.545"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.545/sshtermy_darwin_arm64"
      sha256 "e08d0806842aa4dfed25530bf8438e92b17297e8f3dbb660cc8375c225cba665"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.545/sshtermy_darwin_amd64"
      sha256 "a4279c7edacbb141e4c4a53b2f4b0809de3e5f67d2f993a54f441c454a8ea85a"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.545/sshtermy_linux_arm64"
      sha256 "aae5f231522a17f1595fa61c65cf8c6da05abaa24d92596a2f385850780eb4de"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.545/sshtermy_linux_amd64"
      sha256 "b002f7c75393934d93bdd7a8e63869bd45d624d26ab9cd72a59c3e0bb5f59cba"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
