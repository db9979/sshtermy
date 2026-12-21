# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.507"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.507/sshtermy_darwin_arm64"
      sha256 "900cb60d884d84a359085cf7cc8a64dbc7bfc156e72b4f93f182096cdec18ed5"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.507/sshtermy_darwin_amd64"
      sha256 "c5e84bd878ec1e7c0085ed75f0aa0823ab053ffecf390031f1a10fbbf3106eae"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.507/sshtermy_linux_arm64"
      sha256 "9c85b589ecf9964593955fa7174f03408fc55a0b7b0864b6627c208647c2148b"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.507/sshtermy_linux_amd64"
      sha256 "67cbe3e2896c97ed2cdf20396b7e083f621f011c197baf7b7de8d696541d5a94"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
