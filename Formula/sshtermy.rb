# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.486"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.486/sshtermy_darwin_arm64"
      sha256 "766bd7be3b467a2e1ee6a67fa12b67af71fc10a9eb2b885e28764898c5f3b30e"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.486/sshtermy_darwin_amd64"
      sha256 "f97a2e557afc681e502a8a62d18ec765b498a54ccb803d2b43a2ec0964711011"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.486/sshtermy_linux_arm64"
      sha256 "2f845dafe32f7a2f3b9497d5f74d0201d564f321c4226584251abac474eee56a"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.486/sshtermy_linux_amd64"
      sha256 "924325d5cf60db9a46653945a794585366516b7d1ef8207ff5c4c01cf422f98b"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
