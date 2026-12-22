# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.575"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.575/sshtermy_darwin_arm64"
      sha256 "eb117b9c902cffd3125890b7908669cc57cd68ce89b9abeb953085232f0a814c"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.575/sshtermy_darwin_amd64"
      sha256 "260f0c79b657b872850a5a56451ff00b8fa0224cd8d72410804ef73bfa9afc66"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.575/sshtermy_linux_arm64"
      sha256 "639c7975fe0d5d3e5c5c71aa1842500aa3f3fc9fbdd1e616c8f99e237e5d590e"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.575/sshtermy_linux_amd64"
      sha256 "80c8fc220cd463a39fa7097fc9d7fc8c8f7641b86b5ed221eac55bac81b1fb2d"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
