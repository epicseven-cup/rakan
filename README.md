# rakan

A terminal HTTP client. Runs standalone in any terminal. Integrates with Neovim as a first-class plugin.

Built with Go + Bubble Tea + Lip Gloss.

![rakan screenshot](screenshot.png)

---

## Install

```bash
go build -o rakan .
# Move to PATH
mv rakan /usr/local/bin/rakan
```

---

## Usage

```bash
rakan                         # Open with empty state
rakan --url https://api.example.com/users
rakan --body '{"name":"test"}'
rakan --method POST --url https://api.example.com/users
rakan --env dev               # Activate a saved environment on open
rakan --version               # Print version and exit
```

---

## Keybindings

### Pane navigation (works from any pane, any mode)

| Key | Action |
|---|---|
| `Ctrl+H` | Focus History pane |
| `Ctrl+J` | Focus Response pane |
| `Ctrl+K` | Focus Request pane |
| `Ctrl+O` | Toggle collections overlay |
| `Ctrl+E` | Toggle environment overlay |
| `Ctrl+N` | New blank request |
| `Ctrl+Q` | Quit |

### Request pane — Normal mode

| Key | Action |
|---|---|
| `i` | Enter Insert mode on current field |
| `1` | Jump to Method field |
| `2` | Jump to URL field |
| `3` | Jump to Headers field |
| `4` | Jump to Body field |
| `Tab` / `Shift+Tab` | Cycle fields forward / backward |
| `←` / `→` or `[` / `]` | Cycle HTTP method (when Method focused) |
| `Enter` | Send request |
| `p` / `Ctrl+V` | Paste from clipboard (auto-enters Insert mode) |
| `Cmd+V` | Paste from clipboard (works in any mode) |
| `Y` | Copy current field to clipboard |
| `y y` | Copy current field to clipboard |

### Request pane — Insert mode

| Key | Action |
|---|---|
| `Esc` | Return to Normal mode |
| `Cmd+V` / `Ctrl+V` | Paste from clipboard (auto-formats JSON in Body) |

### Response pane

| Key | Action |
|---|---|
| `1` / `2` / `3` | Switch Body / Headers / Info tab |
| `↑` / `↓` | Scroll |
| `Ctrl+C` | Copy full body to clipboard |
| `Ctrl+Y` | Open copy menu (body, pretty body, headers, URL, curl) |

### History pane

| Key | Action |
|---|---|
| `↑` / `↓` or `j` / `k` | Navigate |
| `Enter` | Re-send request |
| `/` | Filter |
| `d` | Delete entry |
| `l` | Focus Request pane |

### Collections overlay (`Ctrl+O`)

| Key | Action |
|---|---|
| `↑` / `↓` | Navigate |
| `Enter` | Drill into collection / load request |
| `n` | New collection |
| `d` | Delete |
| `Esc` | Back / Close |

### Environment overlay (`Ctrl+E`)

| Key | Action |
|---|---|
| `↑` / `↓` | Navigate |
| `Enter` | Activate selected environment |
| `e` | Edit variables |
| `Ctrl+S` (while editing) | Save edits |
| `n` | New environment |
| `d` | Delete |
| `Esc` | Close or exit edit mode |

---

## Variables

Environments and per-request variables use `{{VAR}}` token syntax in URL, header values, and body.

**Create an environment** (`Ctrl+E` → `n` → type name → `Enter` → `e` to edit):
```
BASE_URL=https://api.example.com
TOKEN=your-token-here
```

**Use in request:**
```
URL:     {{BASE_URL}}/users
Headers: Authorization: Bearer {{TOKEN}}
Body:    {"key": "{{VALUE}}"}
```

Merge order: environment variables first, then per-request variables override.

---

## Data storage

All state persists to `~/.local/share/rakan/`:

- `history.json` — last 500 requests + responses
- `collections.json` — saved request collections
- `environments.json` — named variable sets
- `config.json` — active environment, version

---

## Layout

```
╭─ rakan ─────────────────────────────────────────────────────────────╮
│ History         │ ╭─ Method ─────────────────────────────────────╮  │
│ ─────────────── │ │  GET  POST  PUT  PATCH  DELETE  HEAD  ...   │  │
│ ▶ GET /users/42 │ ╰──────────────────────────────────────────────╯  │
│   200  34ms     │ ╭─ URL ──────────────────────────────────────────╮ │
│                 │ │  https://{{BASE_URL}}/users/42                 │ │
│ POST /users     │ ╰────────────────────────────────────────────────╯ │
│   201  58ms     │ ╭─ Headers ──────────────────────────────────────╮ │
│                 │ │  Authorization: Bearer {{TOKEN}}               │ │
│                 │ ╰────────────────────────────────────────────────╯ │
│                 │ ╭─ Body ─────────────────────────────────────────╮ │
│                 │ │  (empty)                                       │ │
│                 │ ╰────────────────────────────────────────────────╯ │
│                 ├─────────────────────────────────────────────────── │
│                 │ [1 Body] [2 Headers] [3 Info]                      │
│                 │ 200 OK  •  34ms  •  1.2 KB  •  HTTP/2             │
│                 │ { "id": 42, "name": "Jacky", ... }                │
├─────────────────┴───────────────────────────────────────────────────┤
│ NORMAL  env: dev  pane: request  ^H hist  ^J resp  ^K req  Enter send │
╰─────────────────────────────────────────────────────────────────────╯
```

History: 25% width. Request + Response share 75%, split 50/50 vertically.
