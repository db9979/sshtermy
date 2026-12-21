# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.514"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.514/sshtermy_darwin_arm64"
      sha256 "6531981daea5c38c17df00364b4b6b45ecad1ef84d1be76bbee1de4a8b8b0adb"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.514/sshtermy_darwin_amd64"
      sha256 "e9a7beb1e18a27c78ba639b4e7eb75d05efff15e06dcc0fa1ec3775cdf413192"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.514/sshtermy_linux_arm64"
      sha256 "dd1cfb8c0a85b4d2156d9416140893ef6116f23c036b36c274158c40ef3d9bec"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.514/sshtermy_linux_amd64"
      sha256 "51057b8c90568464ffff056e628fdbafd46d8226fc0f565a4ab0c299b1e4cc31"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
