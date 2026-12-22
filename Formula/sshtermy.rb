# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.561"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.561/sshtermy_darwin_arm64"
      sha256 "631417ec2c530bb871c441028469b01e57ace950083d07a69a3438880d588ebc"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.561/sshtermy_darwin_amd64"
      sha256 "547d807ecc0d81c55573ca83a4e08334e68711efef3b39fa2a4479687ef2140f"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.561/sshtermy_linux_arm64"
      sha256 "9e0be9e504840ad0eaf0375f92d6dfe04d2e9ca04976da4cb413b02731332614"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.561/sshtermy_linux_amd64"
      sha256 "53a84cd8adc4306443276924696a38d1c4d9dc378532235c47edb527e4a7aaaa"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
