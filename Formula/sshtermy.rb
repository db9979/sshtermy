# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.605"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.605/sshtermy_darwin_arm64"
      sha256 "444026018cc1d3383a4d8672b3dd9b1eea49dcdb779b9d6ca94cd61aae6462c0"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.605/sshtermy_darwin_amd64"
      sha256 "c478aae5ecfd4969100ef87c554a3583f9fd2fb18b2119d690aebd3baf27dbd5"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.605/sshtermy_linux_arm64"
      sha256 "7a3168a4da507cf45db78e5afd8224e99d2c961c7a65bc22bb99285d58006d8b"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.605/sshtermy_linux_amd64"
      sha256 "b610c0577ccde13b0d6d5a0412c13630d92bd5bc73431f843ea40d6d87f82911"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
