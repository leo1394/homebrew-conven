class Conven < Formula
  desc "Run a focused set of local microservices with remote dependencies"
  homepage "https://github.com/leo1394/homebrew-conven"
  url "https://github.com/leo1394/homebrew-conven/archive/refs/tags/v1.1.7.tar.gz"
  sha256 "157894e824fef9dda3dd09eced09c22bb44ad972fd99d611bbdf692567f1afb9"
  license "MIT"
  head "https://github.com/leo1394/homebrew-conven.git", branch: "master"

  bottle do
    root_url "https://github.com/leo1394/homebrew-conven/releases/download/conven-1.1.7"
    sha256 cellar: :any_skip_relocation, arm64_tahoe:   "06933bf4d85468294c69c15c57d151cf4ef12266e147847b982970844e4da6a7"
    sha256 cellar: :any_skip_relocation, arm64_sequoia: "ce0b25c2f2f4657828de022b311f154a81d0ed8e32ac6c3e7f7bedefc1a73620"
    sha256 cellar: :any,                 x86_64_linux:  "8eb1dcfd504bc01d7e30460534f6a9ed5347fbca033099d578a5098af1bd14d7"
  end

  depends_on "go" => :build

  def install
    system "go", "build", *std_go_args(ldflags: "-s -w"), "./cmd/conven"
    generate_completions_from_executable(bin/"conven", "__completion")
    man1.install "docs/conven.1" if build.head? || version >= "0.2.4"
  end

  test do
    ENV["HOME"] = testpath.to_s
    ENV["LC_ALL"] = "en_US.UTF-8"
    expected_version = build.head? ? "conven version 1.1.7 (2026-12-18)" : "conven version #{version} ("
    assert_match expected_version, shell_output("#{bin}/conven --version")
    assert_predicate bin/"conven", :executable?
    assert_path_exists man1/"conven.1"
    assert_path_exists bash_completion/"conven"
    assert_path_exists zsh_completion/"_conven"
    assert_path_exists fish_completion/"conven.fish"

    workspace = testpath/"workspace"
    workspace.mkpath
    system bin/"conven", "-C", workspace, "init"
    assert_path_exists workspace/".conven/conven.yaml"
    system bin/"conven", "-C", workspace, "workspace", "--validate"
  end
end
