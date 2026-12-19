# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.464"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.464/sshtermy_darwin_arm64"
      sha256 "d6e29af33331591257acf5c77649f234ac97d6f8e6039937b0fc2fb5c9914f0a"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.464/sshtermy_darwin_amd64"
      sha256 "ad6c4950685bc08f01fe0afe5c51c33cde15d991c7087b7344881f438caa3a83"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.464/sshtermy_linux_arm64"
      sha256 "6a8913c09294e5cf47d0c1abcdcc075d9d880bbe5fef3ff53683cacdb6889871"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.464/sshtermy_linux_amd64"
      sha256 "69d4d1a9b641014f62b3a79acec59c903171dcb4dc360dc1b0d068a5d572e4fd"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
