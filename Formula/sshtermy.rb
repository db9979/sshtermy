# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.581"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.581/sshtermy_darwin_arm64"
      sha256 "67de06e66935ef722e448bf92e34614921b9ab6ea9c9ed311b0bed83a9f5cc60"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.581/sshtermy_darwin_amd64"
      sha256 "a41932f52200f5545d9c2fb90bd9505e68702b74cfe1c59965c901415ebeb28c"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.581/sshtermy_linux_arm64"
      sha256 "01c56a754e8cdd2468d0ae2ae900a8bf9a1cea7928cfcab40fff872b69de3c4e"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.581/sshtermy_linux_amd64"
      sha256 "2e9fe9fb9456bcf35b84af841ce1d714d1a38102facfff2a02cd1211a428e98f"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
