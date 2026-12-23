# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.633"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.633/sshtermy_darwin_arm64"
      sha256 "4d99a40bac858909e8a3b8da17c6b3e5c049340dddae6b843786d32acb0332c2"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.633/sshtermy_darwin_amd64"
      sha256 "ab1f2ab7034219d547afbc55d3568e14f64d7eaf71c18db15026a6d6c242f007"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.633/sshtermy_linux_arm64"
      sha256 "88c9b0f82ab4b83ae1172a170bb39227d751ea95fd3199b2d2cb6bd128447129"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.633/sshtermy_linux_amd64"
      sha256 "b67c521bf9d5782d396d20ce836aeb04f7e6435c764d88c699e5f69839d6a0fe"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
