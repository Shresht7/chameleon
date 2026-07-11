# `chameleon`

Change the terminal color palette on the fly.

[![Go Version](https://img.shields.io/github/go-mod/go-version/Shresht7/chameleon)](https://go.dev)
[![Go Report Card](https://goreportcard.com/badge/github.com/Shresht7/chameleon)](https://goreportcard.com/report/github.com/Shresht7/chameleon)

---

`chameleon` uses **OSC 4** (Operating System Command 4) escape sequences, a standard VT terminal protocol for dynamically modifying the terminal's color palette. When you run `chameleon apply`, it sends a single combined sequence: `ESC ] 4 ; <index1> ; <color1> ; <index2> ; <color2> ... ESC \`, telling the terminal to remap those color slots. The **OSC 104** sequence resets colors to their defaults. These sequences are widely supported and require no terminal restart; the changes take effect immediately.

`OSC 4` / `OSC 104` are standard VT sequences supported by most modern terminals, including:

- [Ghostty](https://ghostty.org)
- [Kitty](https://sw.kovidgoyal.net/kitty/)
- [iTerm2](https://iterm2.com)
- [WezTerm](https://wezterm.org/)
- [Windows Terminal](https://github.com/microsoft/terminal)
- [Alacritty](https://alacritty.org)
- [tmux](https://github.com/tmux/tmux) (with appropriate `allow-passthrough` settings)

On terminals that don't support these sequences, they are silently ignored; no errors, no visible effect.

---

## 💽 Installation

```sh
go install github.com/Shresht7/chameleon@latest
```

Or download a pre-built binary from the [releases page](https://github.com/Shresht7/chameleon/releases).

---

## 📖 Usage

```sh
chameleon apply <file>                      Apply colors from a palette file to the terminal
chameleon restore <file?>                   Restore colors from a palette file (or default if no file is provided)
chameleon watch <file> -- [cmd args...]     Watch a palette file for changes and re-apply colors, previewing its effects
```

Where `cmd` is the command you want to run with the new palette, and `args...` are any arguments for that command.

### `apply`

Read a palette file and apply the colors to the current terminal session:

```sh
chameleon apply palette.json
```

### `restore`

Restore the terminal colors from a palette file:

```sh
chameleon restore palette.json
```

or revert to the default colors if no file is provided:

```sh
chameleon restore
```

### `watch`

Apply a palette file and watch it for changes. Colors are hot-reloaded whenever the file is modified, allowing you to preview changes in real-time while running a command:

```sh
chameleon watch palette.json -- htop
```

> [!NOTE]
> When you exit (via <kbd>Ctrl</kbd>+<kbd>C</kbd> or the child process terminating), `chameleon` automatically restores the terminal palette to its previous state.

### 🎨 Palette Files

#### JSON

```json
{
    "red": "#EE2334",
    "6": "#00FFFF",
    "brightGreen": "#00FF00",
    "230": "#FFFFD7"
}
```

Keys are numeric color codes (0-255) or named colors (e.g., `red`, `brightGreen`, etc.). Keys are **case-insensitive** (`Red`, `RED`, `brightGreen`, `BRIGHTGREEN` all work). Values are full hex color codes (i.e., `#RRGGBB`).

#### Named Colors

| Name            | Color Code |
| --------------- | ---------- |
| `black`         | 0          |
| `red`           | 1          |
| `green`         | 2          |
| `yellow`        | 3          |
| `blue`          | 4          |
| `magenta`       | 5          |
| `cyan`          | 6          |
| `white`         | 7          |
| `brightBlack`   | 8          |
| `brightRed`     | 9          |
| `brightGreen`   | 10         |
| `brightYellow`  | 11         |
| `brightBlue`    | 12         |
| `brightMagenta` | 13         |
| `brightCyan`    | 14         |
| `brightWhite`   | 15         |

---

## 📕 Reference

- [Ghostty Docs: OSC 4](https://ghostty.org/docs/vt/osc/4)
- [Ghostty Docs: Sequences](https://ghostty.org/docs/vt/concepts/sequences)
- [Ghostty Docs: Colors](https://ghostty.org/docs/vt/concepts/colors)

---

## 📑 License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
