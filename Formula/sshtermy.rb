# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.645"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.645/sshtermy_darwin_arm64"
      sha256 "44fa78dfca0911f2f071ce3a54375fc63e8d67abe2087d91f875bdb72d23a3fe"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.645/sshtermy_darwin_amd64"
      sha256 "8e457ca2d5a94ed6cead528fbe532fee80178898c822a58031fd4ae589a2b6e0"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.645/sshtermy_linux_arm64"
      sha256 "8cf770853ed12517c0529d0a24c65d36e0d16ed2f78bbfe1953c95f772e08009"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.645/sshtermy_linux_amd64"
      sha256 "839a30426c21239a051208d68783c3e45821caaeee274f4f4071b600d7699f8d"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
