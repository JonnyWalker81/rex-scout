# Used by flake.nix, or with callPackage.
{ lib, buildGoModule }:

buildGoModule {
  pname = "rex-scout";
  version = "0.1.0";
  src = lib.fileset.toSource {
    root = ./.;
    fileset = lib.fileset.unions [
      ./go.mod
      ./go.sum
      (lib.fileset.fileFilter (f: f.hasExt "go" || f.hasExt "lua") ./.)
    ];
  };
  vendorHash = "sha256-MG3MMHs6t8pa4L67+IBX8zi8isjjvAcSvvoOmWMai18=";
  env.CGO_ENABLED = 0;
  # The Lua module that goes next to Rex's init.lua.
  postInstall = ''
    install -Dm644 rexscout.lua $out/share/rex-scout/rexscout.lua
  '';
  meta = {
    description = "Find any Rex pane, on any machine, by number, title or the text in it";
    homepage = "https://github.com/JonnyWalker81/rex-scout";
    license = lib.licenses.mit;
    mainProgram = "rex-scout";
  };
}
