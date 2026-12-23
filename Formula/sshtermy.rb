# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.621"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.621/sshtermy_darwin_arm64"
      sha256 "3b0a8de1a2dfe2621adc77be667b2fe44145fc93a41d605ff1dbffd80acc9e57"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.621/sshtermy_darwin_amd64"
      sha256 "9a231a347580dedd0150e4f1725764d4b02730f22f3b0c5dc03b75ce9afea4a7"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.621/sshtermy_linux_arm64"
      sha256 "9402ee0c7f4b763efbd3b815933e957ffde764f40c97af8e6510ade81fc6ba4c"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.621/sshtermy_linux_amd64"
      sha256 "c2381d713ce3025e5154831fd7f5c2e9bf240bcda5d6116df260a9c5e9553c4d"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
