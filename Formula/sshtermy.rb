# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.528"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.528/sshtermy_darwin_arm64"
      sha256 "b132ef4ed494f837b961a7261a0526f18b293a1039d56be0db85db09df22d2fc"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.528/sshtermy_darwin_amd64"
      sha256 "6158090c9fedfe8353c1c488b3fce4ef0ccb0bf41a5e610edaeae88d98df891b"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.528/sshtermy_linux_arm64"
      sha256 "ea0c877c3c1de62c46a2a24cbcd1602c9334003125b32b1c3aea4eef1fb6a326"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.528/sshtermy_linux_amd64"
      sha256 "be45b5bed098a77ceb76dde91b684b593feba230876b35b9a4aa77e7b0a89153"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
