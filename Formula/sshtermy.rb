# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.593"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.593/sshtermy_darwin_arm64"
      sha256 "ef671ffce40899263c19e2752dad48915df594bc14d38b6e1bf506a6507f8486"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.593/sshtermy_darwin_amd64"
      sha256 "6366dc693fe4cf234b90b1b866093568bcf5118eed82011faae0e87084e685bd"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.593/sshtermy_linux_arm64"
      sha256 "c5f1bc3a9737f318ff4acfbbca745ab9fe74a5a2a88f586a2632a48f5ce84654"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.593/sshtermy_linux_amd64"
      sha256 "e90aaf6aa1e1f594a6b6cab102ac885e6511411af2287b043e515c2de87db723"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
