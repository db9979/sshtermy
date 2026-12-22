# Wird von .github/workflows/release.yml bei jedem Release neu geschrieben.
class Sshtermy < Formula
  desc "SSH terminal with an AI copilot"
  homepage "https://db9979.github.io/sshtermy/"
  license "MIT"
  version "1.0.609"

  on_macos do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.609/sshtermy_darwin_arm64"
      sha256 "f328dba63241b7801e471a47400543e0786bdda709f35e770141271ede751135"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.609/sshtermy_darwin_amd64"
      sha256 "e9939e4822e5a29c4b15544ccaba3288bc71e9549de4d6205a448d234a8bf224"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.609/sshtermy_linux_arm64"
      sha256 "001cbc86f35b04b19ba3f99fa3bc78a8289d31cac20732ae9c15a57dac5b06a8"
    end
    on_intel do
      url "https://github.com/db9979/sshtermy/releases/download/v1.0.609/sshtermy_linux_amd64"
      sha256 "d9b086b2d8bb55eb739a247c07a77479d462f2ab77e41c79ee128910b833e7aa"
    end
  end

  def install
    bin.install Dir["sshtermy_*"].first => "sshtermy"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sshtermy --version")
  end
end
