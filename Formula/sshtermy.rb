# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.611"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.611/sshtermy_darwin_arm64"
      sha256 "15fad03a8338e95755b12bc4bca32466d6789053dbc50ab82b709cd3ff60315f"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.611/sshtermy_darwin_amd64"
      sha256 "efec51a7c8c706911cc4e89ba3af70ef62fe0fc14a9894138ff0dab5e2ebc68a"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.611/sshtermy_linux_arm64"
      sha256 "7184205501b2dfc72148a73b85939f377a32729de072d1a5971706236fdf7fe8"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.611/sshtermy_linux_amd64"
      sha256 "7fe20df4922ab1630a987cb0425ed44ee55e59071d67d0b59d2cd1f74269f442"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
