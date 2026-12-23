# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.634"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.634/sshtermy_darwin_arm64"
      sha256 "8b620473aa2d713ca042fc3d6c924d7704317d6a176be6b0f2342ea06f12c749"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.634/sshtermy_darwin_amd64"
      sha256 "7972b0e2957e016a2c881f6082bdbfad83bcdcd544528822b1d024710f1b62f3"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.634/sshtermy_linux_arm64"
      sha256 "e11eebfca5ea927ad06bc4db3b36c141ec5f1ef3ba1611ffaf182ae3378022e3"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.634/sshtermy_linux_amd64"
      sha256 "dd6784aa559e45916650b00640f5aa1713e0cde63ed29dc7604a925be689c171"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
