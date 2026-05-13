# Terminal Verslun 🇮🇸

An Icelandic SSH shop built as a clone/tribute to [terminal.shop](https://terminal.shop).

Browse and "buy" Icelandic goods entirely from your terminal.

```
ssh localhost -p 2222
```

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/license-MIT-green)

## Demo

```
┌──────────────────────┬─────────────────┬─────────────────┬──────────────────────────┐
│   terminal verslun   │   s  shop       │   a  about      │   c  karfan  kr 0  [0]   │
└──────────────────────┴─────────────────┴─────────────────┴──────────────────────────┘

  ~ vörur ~        Skyr Deluxe
  🥛  Skyr Deluxe
  🌭  Pylsur 6-pack   kr 890
  🦈  Hákarl Tin
  🍶  Brennivín      Íslenskt skyr, þykkt og kremkennt. 500g dós.
  🍩  Kleinur         Fullkomið með bláberjum eða beint úr dósinni
  🌋  Eldfjallasalt   klukkan 2 að nóttu.
  🧶  Lopapeysa
```

## Products

| Vara | Verð |
|------|------|
| 🥛 Skyr Deluxe | 890 kr |
| 🌭 Pylsur 6-pack | 1.490 kr |
| 🦈 Hákarl Tin | 2.200 kr |
| 🍶 Brennivín | 3.490 kr |
| 🍩 Kleinur | 750 kr |
| 🌋 Eldfjallasalt | 1.990 kr |
| 🧶 Lopapeysa | 18.900 kr |

## Running

**Prerequisites:** Go 1.21+

```bash
git clone https://github.com/AriBjornOlafsson/terminal-verslun
cd terminal-verslun
go run .
```

Then connect from any terminal:

```bash
ssh localhost -p 2222
```

Default port is `2222`. Change it in `main.go`.

## Controls

| Key | Action |
|-----|--------|
| `↑` / `↓` | Browse products |
| `enter` / `+` | Add to cart |
| `-` | Remove from cart |
| `c` | View cart |
| `a` | About |
| `q` | Quit |

## Built with

- [Go](https://go.dev)
- [Wish](https://github.com/charmbracelet/wish) — SSH server middleware
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) — TUI styling
- [Bubbles](https://github.com/charmbracelet/bubbles) — TUI components

## Attribution

Inspired by and built as a tribute to **[terminal.shop](https://terminal.shop)** — the original SSH coffee shop by the [SST](https://sst.dev) team. Go buy their coffee.

```bash
ssh terminal.shop
```

## License

MIT
