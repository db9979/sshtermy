# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.648"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.648/sshtermy_darwin_arm64"
      sha256 "5808357a70293b809e82f68c8c3eb2095576e293c8a479179afcdbc7d47ea1ea"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.648/sshtermy_darwin_amd64"
      sha256 "453f72ab5e91157fba9ce34eedd85b2859b1a45674889c15c3abd2c10539d620"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.648/sshtermy_linux_arm64"
      sha256 "b054354ba555c5310a3543f270b92682073da7c7cab69db81b9a332ff262036e"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.648/sshtermy_linux_amd64"
      sha256 "3d935dbc5c139f8d213b653642a7f4e39e234a1064427be8b1626b540b2d1486"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
