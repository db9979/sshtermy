# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.569"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.569/sshtermy_darwin_arm64"
      sha256 "a26321ec9e91afc8e130a68412a1b90815fcadeb4c9e1a71b5ab5920ae867749"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.569/sshtermy_darwin_amd64"
      sha256 "feffc4ecba5a4857443261ade39ec27b023682dba8141bba3fdc320579f81ec5"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.569/sshtermy_linux_arm64"
      sha256 "f0d39ee8ed2922c2326f8340985669714a4365ca640b293e5291510a964e8480"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.569/sshtermy_linux_amd64"
      sha256 "caead2f84f7b528b11a6162eeb6d90fbed4bcf3bf92b6ecd38e0a742ad21936b"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
