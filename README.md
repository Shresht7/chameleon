# `chameleon`

Change the terminal color palette on the fly.

Ever wanted to change your terminal's color palette without restarting it? `chameleon` allows you to do just that by sending `OSC 4` escape sequences to your terminal.

---

## 📖 Usage

```sh
chameleon apply <file>                      Apply colors from a palette file to the terminal
chameleon restore <file?>                   Restore colors from a palette file (or default if no file is provided)
chameleon watch <file> -- [cmd args...]     Watch a palette file for change and re-apply colors and preview its effects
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

or revert to the default colors if no file is provided

```sh
chameleon restore
```

### `watch`

Apply a palette file and watch it for changes. Hot-reload colors and preview them in real-time while running a command:

```sh
chameleon watch palette.json -- htop
```

Press <kbd>Ctrl</kbd>+<kbd>C</kbd> to stop watching and exit the command. The terminal palette will be restored to its previous state.

### Palette Files

#### JSON

```json
{
    "red": "#EE2334",
    "6": "#00FFFF",
    "brightGreen": "#00FF00",
    "230": "#FFFFD7"
}
```

Keys are numeric color codes (0-255) or named colors (e.g., `red`, `brightGreen`, etc.). Values are full hex color codes (i.e., `#RRGGBB`).

### Named Colors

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
