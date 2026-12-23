# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.636"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.636/sshtermy_darwin_arm64"
      sha256 "6f2dcad54012179f13cb8618ea2e052852ca490e8256ef2e477d711b49ad1416"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.636/sshtermy_darwin_amd64"
      sha256 "6657117d6d4ed8cf6a38c54b471ccd08e80f5955e8b1482da392554d74981411"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.636/sshtermy_linux_arm64"
      sha256 "13f5f0ef595556dab77ef77d973de07f83155177c786a47fc48534f1ffb3f9a0"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.636/sshtermy_linux_amd64"
      sha256 "8923255ca6d66357ff8e3541ed30daf83db56bd014c68cfdb99a18099bc94bd6"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
