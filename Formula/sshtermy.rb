# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.617"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.617/sshtermy_darwin_arm64"
      sha256 "40f6fc3b5aebfcd7e2b9e6efd715f5230cfc9c8513069aa209bd3469e0e9a8d4"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.617/sshtermy_darwin_amd64"
      sha256 "7170fcec71bfb5e5c64f1080be32fa9aa25d858da4e8c6b725360c229b8a12b1"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.617/sshtermy_linux_arm64"
      sha256 "bb8b348554f05c59a0f016b39d6192ed43c21c0533e1727591c9abdf02325d22"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.617/sshtermy_linux_amd64"
      sha256 "605231e8129df8fe4ea8044af6364cc726630c9c44177b93edfe3af1591a1baf"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
