# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.623"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.623/sshtermy_darwin_arm64"
      sha256 "c1a8b694d59f8c121c97b14e89d8040f6d00d3a9dbe92ff99df9d12953aec7d5"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.623/sshtermy_darwin_amd64"
      sha256 "3701ca92128cce9188fdfcb0651ac02cc3a9fc09c0d99c8442b87ed076bdbc7f"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.623/sshtermy_linux_arm64"
      sha256 "cefeee7f8a5935ee9fc1397e0d8f4301d0de0a359b9be3d5186e75ea5c35c3c9"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.623/sshtermy_linux_amd64"
      sha256 "b5f0dedda4f29cd394e1afebf341d705a386b1c5f5833f6d1308a831321e22b7"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
