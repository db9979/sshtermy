# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.599"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.599/sshtermy_darwin_arm64"
      sha256 "f2e7d04b27e73076ece289aeedd27b41f34e65921953125628d918e5d1d97d5e"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.599/sshtermy_darwin_amd64"
      sha256 "171c8c98a4e8158f427cb8def18d04261b15c6222e0a7644016b70245b84fe69"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.599/sshtermy_linux_arm64"
      sha256 "25d246b275ebdcba3cd72016b3d853e318fc1c06ee6c1023a23db9ef9a83ae5a"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.599/sshtermy_linux_amd64"
      sha256 "cd9adddfba7ab4da9ea940ea620e714d1ada0fb8d51d7cdf0d93e29635ce29e8"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
