# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.470"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.470/sshtermy_darwin_arm64"
      sha256 "e83270a9cd4cc76503d1c762536693c6b8d9b7d99d75b1289d9fbc93b0b63332"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.470/sshtermy_darwin_amd64"
      sha256 "246b785be43f0acb4753537e4f035620692fbe7eaae5ef8c3a4e62b71ba38907"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.470/sshtermy_linux_arm64"
      sha256 "898cde2311a4cc028d7c9a9bad5565e801d84ec31d4ba711b8e3677a84ec77b5"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.470/sshtermy_linux_amd64"
      sha256 "99b840b58499d02b03e67fd608a477e3b3f8f575d602456727f4707d59e3ec33"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
