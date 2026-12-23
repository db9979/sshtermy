# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.619"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.619/sshtermy_darwin_arm64"
      sha256 "553b0880de3aa49812f309be26c544223ce030aa6547ab02c745c3ae07c4f9b1"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.619/sshtermy_darwin_amd64"
      sha256 "a0ded935aee860415b58ba339035162d292c61bd177a4e179aa8da30ac1c373e"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.619/sshtermy_linux_arm64"
      sha256 "89d41dc7df05351746dc0b5fb7da6d419fcc07ea9a45baf8e6e1f16901b4163a"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.619/sshtermy_linux_amd64"
      sha256 "7296c4571bc8ebf76394932151758b469e6fb6d8f6897d3158ad33c932399ee1"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
