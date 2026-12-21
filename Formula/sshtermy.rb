# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.535"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.535/sshtermy_darwin_arm64"
      sha256 "02bb8924374ced135377902f4025661c257e78b6db5fe07dd9e5ed3a2d2c6558"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.535/sshtermy_darwin_amd64"
      sha256 "ebc722688da080171a498e5865c107bc192d731b95e2857216b0c8bce23ae049"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.535/sshtermy_linux_arm64"
      sha256 "1597885f4cbed09d522faab28a059e849ad9f149caa162f84f09974b0190a126"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.535/sshtermy_linux_amd64"
      sha256 "fbb43c0c0e05d8217f0917b39eb55f5f5423a6b8dde5e1282fc25b73c3d94e0c"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
