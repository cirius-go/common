{
  pkgs,
  lib,
  ...
}: let
  util = import ./nix/util.nix {inherit pkgs lib;};
  inherit (util) enableAll;
in {
  packages = with pkgs; [dotenv-cli];
  languages.go = {
    enable = true;
    version = "1.25.5";
  };

  scripts.startup.exec = ''
    echo  "Golang Development Environment"
    git   --version
    go    version.

    go mod tidy
  '';

  # https://devenv.sh/basics/
  enterShell = ''
    startup
  '';

  # https://devenv.sh/tasks/
  # tasks = {
  #   "devenv:enterShell".after = [""];
  # };

  # https://devenv.sh/tests/
  enterTest = ''
    echo "Running tests"
    git --version | grep --color=auto "${pkgs.git.version}"
  '';

  # https://devenv.sh/git-hooks/
  git-hooks = {
    hooks = enableAll ["shellcheck" "action-validator" "actionlint" "commitizen"] {
      shellcheck.excludes = ["^\\.specify/"];
    };
  };
}
