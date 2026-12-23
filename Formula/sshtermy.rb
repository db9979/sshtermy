# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.639"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.639/sshtermy_darwin_arm64"
      sha256 "4d5daf3565efaf88d2a4c6c93d64d569ed0df1c2a2ea7d4b8cfdf720c75b0aa7"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.639/sshtermy_darwin_amd64"
      sha256 "81f307bf62a7249fc7dfb7428730fd420d4a10be14baf1843c69cdf6ccf7c470"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.639/sshtermy_linux_arm64"
      sha256 "506aa7519fe6e82a3fb93aad17f174df83489c0209fc488ff9d91547ab61473b"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.639/sshtermy_linux_amd64"
      sha256 "0ada954d862936e66ff7ab9bb01921a8060ba2bc46c08723d009c147368a37ef"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
