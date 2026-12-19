# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.460"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.460/sshtermy_darwin_arm64"
      sha256 "363ed5c158d88dbef4087dcbee86a4388bfce464717c76b818df18503818d48b"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.460/sshtermy_darwin_amd64"
      sha256 "aae89497492c3589e731e42b977c69476355d976519e5f167ab11ca08679a067"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.460/sshtermy_linux_arm64"
      sha256 "c33e04b9f0a3085a83c72c210efddd4821814aa938a149d61a071383e9cfee63"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.460/sshtermy_linux_amd64"
      sha256 "52a42d9ec2cf5c711011578cf8abfad2263dd5789935e4feccb693a85c3574ac"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
