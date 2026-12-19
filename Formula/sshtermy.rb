# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.466"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.466/sshtermy_darwin_arm64"
      sha256 "aca2c45cba6171eace600c2b40ef1ac7033d70875e16bb816de8cef7a1e668ba"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.466/sshtermy_darwin_amd64"
      sha256 "2fa731f9bdbeac089c1fdf934ed324647fd5fecd4328f8b8125e11bd8c12061c"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.466/sshtermy_linux_arm64"
      sha256 "92d40048dc830f46b9c90e823d522401547817b8bc583073dec695e5c2ee6e0c"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.466/sshtermy_linux_amd64"
      sha256 "0987ce8e08ca037689a938f882a28e9a0dc6705d512a1313bb8054e4d14fd5a6"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
