# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.472"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.472/sshtermy_darwin_arm64"
      sha256 "99d7a4333f9ef12df069050774c7da65c71f782cb042ae86f3c60ea1a740dd70"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.472/sshtermy_darwin_amd64"
      sha256 "6e252720cac7c6c217e07af15c0f04496c327550839ab2de74ef5449273d1905"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.472/sshtermy_linux_arm64"
      sha256 "de9588ff0997b02c586387a4a373a2b5591c9f53602cbd963caa41ddd6ba767a"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.472/sshtermy_linux_amd64"
      sha256 "4d07cb2637a9ad4d93611fba890be61d34952478f3dfd60e3d15d84047c8db26"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
