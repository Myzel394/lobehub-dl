{ pkgs ? import <nixpkgs> {} }:

pkgs.buildGoModule {
  pname = "lobehub-dl";
  version = "0.1.0";

  src = ./.;

  # We don't have any external dependencies in go.mod
  vendorHash = null;

  meta = with pkgs.lib; {
    description = "A tiny, zero-dependency CLI tool built in Go to securely download and extract skill files directly from the LobeHub market.";
    homepage = "https://github.com/user/lobehub-dl";
    license = licenses.mit;
    mainProgram = "lobehub-dl";
  };
}
