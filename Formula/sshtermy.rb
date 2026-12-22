# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.557"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.557/sshtermy_darwin_arm64"
      sha256 "2566bd407832242f958ff7b37b531b778499ebd3fe78ced08f20e7b284958901"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.557/sshtermy_darwin_amd64"
      sha256 "3149132cb1667b727dc0e77fe0ccd6ca82af382d1de566359e15c9950dd05c29"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.557/sshtermy_linux_arm64"
      sha256 "77786426550908b79b633d4dfa9b9ffb9e536b82d7c4b9edd92a3b917aeec65a"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.557/sshtermy_linux_amd64"
      sha256 "c751d2b93dcf79326cf2ec2f06acec39832c74eea9d854916fc560ae369812ae"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
