# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.524"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.524/sshtermy_darwin_arm64"
      sha256 "a1eef38d010056496a02a0584665cf91c943a8aac1a96a346072a9c2a6c09b8d"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.524/sshtermy_darwin_amd64"
      sha256 "39829c303e5e0128a5194cc09c59a5ecc1fd40bd011920da18fd54b9a8aef55f"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.524/sshtermy_linux_arm64"
      sha256 "03fa82e888c0f396dd59a6c4bdc8068c7aa32b7bea0cc6d6c50185133095c4f1"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.524/sshtermy_linux_amd64"
      sha256 "f11f7f8cb12ece2e2b7e6aee144d60b49731f59227ed073724985a9d767bcde4"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
