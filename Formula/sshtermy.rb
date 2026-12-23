# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.631"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.631/sshtermy_darwin_arm64"
      sha256 "8e582efab16c44052b764d976c7eb7bd8fb26f93aa1c9c20755e49054c207019"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.631/sshtermy_darwin_amd64"
      sha256 "ec46bd21a374344abe91d3e1302e65810dc7bd781208420b1147ab1871b074d7"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.631/sshtermy_linux_arm64"
      sha256 "09fafe77a1d6550c9df8cd3e1f48411c783addef299e056411e0eafca6914706"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.631/sshtermy_linux_amd64"
      sha256 "767cc631cb0caf5e38f00ef355636048a3ac79ffecbf46aded7fc91b95922be7"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
