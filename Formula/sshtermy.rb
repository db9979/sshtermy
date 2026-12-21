# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.549"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.549/sshtermy_darwin_arm64"
      sha256 "c61906e80cf364c54ddb83ab3a3c09e5b7042d10084b281529f6a7bf9572fc78"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.549/sshtermy_darwin_amd64"
      sha256 "8f35365c971063dcacd6c32b0e5f12089fe3ce69bb6341e8815faa48f26d9e89"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.549/sshtermy_linux_arm64"
      sha256 "eec87235d536009842f15b0b7fa868ffcfbfbf15f7a18d0a0cb91e0457769566"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.549/sshtermy_linux_amd64"
      sha256 "3a0467c546f20114fea704a2cdc8998ca5239f48b2ff7ddec398b39f31d6470c"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
