# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.512"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.512/sshtermy_darwin_arm64"
      sha256 "0f55cb8b014e86944b24f56fa9c338aa1bcab8cf7f04a1b737af9ddbf3c806df"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.512/sshtermy_darwin_amd64"
      sha256 "20acc3795a7a152f2e845285b2364c8565fc5c8abd59d314d9721dec143bf3fa"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.512/sshtermy_linux_arm64"
      sha256 "3653a3b45929ef7e0277564c54ea4c096e16fd7d12e14b83652db0da6ab4fc4b"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.512/sshtermy_linux_amd64"
      sha256 "d87fa4232f12be12697e9a854bf2eaf0ba72fe6db4c55daeee4e6c3cc1c2c7bf"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
