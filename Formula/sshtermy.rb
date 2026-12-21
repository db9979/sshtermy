# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.553"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.553/sshtermy_darwin_arm64"
      sha256 "71e6dd711b4839965cb79ed27fbff6bac337045e065d033e230b9a2bea3d81a8"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.553/sshtermy_darwin_amd64"
      sha256 "0ba486fc8ca7cb1c78c1c56470dc69d3ede12c9b6003bc412569f23d83b6df54"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.553/sshtermy_linux_arm64"
      sha256 "260b427b645a47d4ae32689df208ce67ca02c9fe4154cd78e1b17a6d28b6208f"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.553/sshtermy_linux_amd64"
      sha256 "c41f357aee517000afc6909d2c8c318df181ae4dae9660e446cf87ca0a35a4d1"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
