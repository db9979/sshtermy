# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.454"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.454/sshtermy_darwin_arm64"
      sha256 "4bd1d922d9f50379ca4a42bcc62fd6c96205da778a5444d1c3c227b6d68d93a7"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.454/sshtermy_darwin_amd64"
      sha256 "456cd8b92a2a5ed9f258dbe2550c4ffeaaa2f06b613cda7e7d131c2fd2a918ba"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.454/sshtermy_linux_arm64"
      sha256 "1909950b1d843c71ae08ad93fa89e872ac71271341e5eef887fe480514805539"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.454/sshtermy_linux_amd64"
      sha256 "f613522424d1127dcbaee667b5e7a536875e62a334bf1b74a65a544f54886de9"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
