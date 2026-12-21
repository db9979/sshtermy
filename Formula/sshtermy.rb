# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.539"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.539/sshtermy_darwin_arm64"
      sha256 "8d4c09280202fff2a368fdcfb187af554a12145772a15724d03adc1ed46d34a6"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.539/sshtermy_darwin_amd64"
      sha256 "f04720cb4b151ad97f748911d31949c6d5cd9b44dfe89e936ba7cd9c8857ccee"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.539/sshtermy_linux_arm64"
      sha256 "8e9cd5925447ac2f09695720eec99e2e41468563b658d9db687d5fc8836d0164"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.539/sshtermy_linux_amd64"
      sha256 "26a8d99ce37e9ddb2edc973f0de75c786661ae9dbc243e388666585429ce055d"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
