# rex-scout

[![CI](https://github.com/JonnyWalker81/rex-scout/actions/workflows/ci.yml/badge.svg)](https://github.com/JonnyWalker81/rex-scout/actions/workflows/ci.yml)

Find any [Rex](https://www.superlogical.com/rex) pane, on any of your machines, by
its number, its title or the text in it. One key opens the list. Type to narrow it,
then press Return to go there.

![Searching for a pane by its text, by a loose title and by its number](docs/demo.gif)

| Type | Finds |
| --- | --- |
| `12` | Pane number 12 |
| `prod migr` | Panes with those words in the title, session, tab, machine, program or folder |
| `connection refused` | Panes with those words in their text, with the matching line shown |
| `nvnix` | Panes whose title fits loosely |

Results come in that order. With nothing typed, the panes you visit most are on top,
so the key and then Return goes to the one you most likely want. A pane keeps its
number until it closes, so you can learn the numbers of the panes you use most.

**Status:** early software, tested with Rex 1.1.0-preview.2 on macOS. It builds on
Linux, but nobody has run it there yet.

## Install

You need Rex, with **Remote Control** turned on in the app's settings. rex-scout uses
it to bring the pane you chose to the front.

### With Go 1.26 or later

```sh
git clone https://github.com/JonnyWalker81/rex-scout
cd rex-scout
make install
```

This puts `rex-scout` in `~/.local/bin` and `rexscout.lua` next to Rex's `init.lua`,
in `~/.config/rex`. Add this to `init.lua`, with a key of your choice:

```lua
require("rexscout").setup{
  bin = os.getenv("HOME") .. "/.local/bin/rex-scout",
  key = "alt+g",
}
```

Then run `rex config reload`. The command palette also has it, as **Find Session, Tab
or Pane…**.

### With Nix

For Apple silicon Macs and Linux. The flake's package has the program and `share/rex-scout/rexscout.lua`. With Home
Manager:

```nix
# flake.nix: inputs.rex-scout.url = "github:JonnyWalker81/rex-scout";
{ inputs, pkgs, ... }:
let
  rex-scout = inputs.rex-scout.packages.${pkgs.stdenv.hostPlatform.system}.default;
in
{
  home.file.".local/bin/rex-scout".source = "${rex-scout}/bin/rex-scout";
  xdg.configFile."rex/rexscout.lua".source = "${rex-scout}/share/rex-scout/rexscout.lua";
}
```

Then add the same lines to `init.lua`.

### Other machines

rex-scout lists the panes of every machine in `rex hosts`. Those machines need
nothing installed.

## Keys

| Key | Does |
| --- | --- |
| Up, Down, Ctrl-P, Ctrl-N, Ctrl-K, Ctrl-J | Move by one row |
| Page Up, Page Down | Move by ten rows |
| Shift-Up, Shift-Down | Scroll the preview |
| Return | Go to the pane |
| Ctrl-W, Ctrl-U | Delete a word, or everything typed |
| Escape | Go back to the pane you came from |

## How it works

- The picker opens in a floating layer. If the focused session is on another machine,
  the layer opens over a session on this one.
- The list opens from a cache and updates while you use it. A machine that does not
  answer is left out, and the line under the prompt names it.
- Going to a pane with Return counts as a visit to it, and to the pane you came from. A
  visit counts for half after three days, so panes you stop using sink. Moves you make
  without the picker are not counted. The pane you are in is last in the list.
- While you type, visits only decide the order of equal matches.
- It searches the newest 512 KiB of each terminal's text.
- `rex-scout list QUERY` prints the matches in a terminal. It also says why a machine
  is missing.

## Your terminal text on disk

To open quickly, rex-scout keeps the text it read in `$TMPDIR/rex-scout-UID`. Only
your account can read that directory. The text stays there after the picker closes, so
it can hold secrets that were on a screen, from any of your machines. Delete the
directory whenever you like. rex-scout sends nothing anywhere, apart from asking your
own Rex servers.

The visits are in `~/.local/state/rex-scout`, or under `$XDG_STATE_HOME` if you set it.
That file has the IDs of panes and machines, a score and a time for each pane, and no
terminal text. Delete it to start again.

## Work on it

`nix develop` has everything except Rex, or use Go and `jq` of your own.

- `make check` builds, and runs the linters and unit tests.
- `make test` also presses keys in a real picker on isolated Rex servers. It never
  touches the Rex you are using.

After a change to `go.mod`, set `vendorHash` in `default.nix` to the hash that the
failed build prints.

## License

[MIT](LICENSE). The loose title matching is
[fzf](https://github.com/junegunn/fzf)'s own algorithm, used as a library, and the
screen is drawn with [Bubble Tea](https://github.com/charmbracelet/bubbletea). Not
affiliated with Superlogical.
