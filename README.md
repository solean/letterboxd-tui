# Letterboxd TUI

Letterboxd in your terminal. Browse profiles, diary entries, watchlists, activity, and film pages with fast keyboard navigation and optional write access via your Letterboxd cookie.

## Screenshots

Profile overview

![Profile](docs/screenshots/profile.png)

Diary list with ratings and flags

![Diary](docs/screenshots/diary.png)

Film detail view with cast, synopsis, and reviews

![Film detail](docs/screenshots/film.png)

## Features

- Profile view with stats, top 4 films, and recently watched items.
- Diary browsing with ratings, rewatch/review flags, infinite scrolling, and sorting.
- Watchlist browsing with sorting and quick navigation to film details.
- Film detail view with director, runtime, average rating, cast, synopsis, URL, and your status.
- Friends and activity feeds (friends feed requires a cookie).
- Search with an inline query editor and selectable results.
- Friends' reviews and popular reviews inside film detail pages.
- Add or remove films from your watchlist (requires a cookie).
- Log diary entries with rating, date, rewatch, review text, spoilers, liked, tags, privacy, and draft (requires a cookie).
- Open the selected film or profile in your browser.
- Full keyboard control with built-in help and Vim-style navigation.

## Requirements

- Go 1.24 or newer.
- A real TTY terminal (the app will refuse to run in non-interactive shells).
- This app is only tested on macOS so far. It may work on Linux/Windows, but those platforms have not been validated yet.

## Download

You have a few options depending on how you want to run the app:

1. Download and install with Go (installs a binary into your Go bin directory).

```bash
go install github.com/solean/letterboxd-tui/cmd/letterboxd@latest
```

2. Download the source and build it yourself.

```bash
git clone https://github.com/solean/letterboxd-tui.git
cd letterboxd-tui
```

3. If there are prebuilt binaries available, grab them from the repository releases page.

## Build

```bash
go build -o letterboxd ./cmd/letterboxd
```

## Run

Run the installed binary:

```bash
letterboxd
```

Or run from source without building:

```bash
go run ./cmd/letterboxd
```

## Install (local dev)

```bash
go install ./cmd/letterboxd
```

If `letterboxd` is not on your PATH, add your Go bin directory (for example, `$(go env GOPATH)/bin`).

## Configuration and authentication

On first launch, enter your username or paste your Letterboxd profile URL and press Enter. The TUI remembers the profile for future launches. Use `-user <name>` to browse a different profile for one session.

On a film page, press `l` to log a film or `w` / `u` to manage your watchlist. With browser access, the shortcut opens the film on Letterboxd, where you finish the action using your browser’s usual sign-in. The browser account performing the action can differ from the profile you are browsing.

For the friends feed and direct writes inside the terminal, you can optionally supply a session from the Profile tab.

To re-run onboarding (updates the config file):

```bash
letterboxd -setup
```

To ignore a stored cookie for a session:

```bash
letterboxd -no-cookie
```

Config is saved at:

```
<user config dir>/letterboxd-tui/config.json
```

Examples:

- macOS: `~/Library/Application Support/letterboxd-tui/config.json`
- Linux: `~/.config/letterboxd-tui/config.json`

## Blocked requests and optional account access

If Letterboxd blocks a request from the TUI, press `Ctrl+O` to continue on the website. The page may open normally because the browser and the TUI make separate requests and use separate sessions. Press `Ctrl+R` to retry a read in the TUI or `Ctrl+X` to dismiss the notice. If a diary or watchlist change was interrupted, check its status on Letterboxd before submitting it again.

To enable account actions with an existing session cookie, press `C` on the Profile tab. Enter a replacement and press Enter to check it, or Esc to cancel before submitting. The TUI checks the account before saving the session. If the check fails, your previously saved session stays available. Keep the cookie private because it grants access to your account.

## Usage and key bindings

- `tab` / `shift+tab`: switch tabs
- `j` / `k` or arrow keys: move/scroll
- `ctrl+f` / `ctrl+b`: page down/up
- `gg` / `G`: jump to top/bottom
- `enter`: view selected item
- `o`: open in browser
- `/`: focus search input (Search tab)
- `s`: sort (Diary/Watchlist)
- `l`: log a film (on the website with browser access, or in the TUI with a saved session)
- `w` / `u`: manage watchlist membership (on the website with browser access, or in the TUI with a saved session)
- `?`: toggle help
- `q` or `ctrl+c`: quit

## Flags and environment variables

Flags:

- `-user <name>`: override the configured Letterboxd username for this run
- `-setup`: run first-time setup
- `-no-cookie`: run without a stored cookie
- `-logout`: forget the saved TUI session and keep the configured profile
- `-version`: print version and exit
- `-debug`: include debug errors (stack traces, HTTP details)

Environment variables:

- `LETTERBOXD_DEBUG`: set to `1`, `true`, or `yes` to enable debug output
- `LETTERBOXD_USER_AGENT`: override the HTTP user agent

## Troubleshooting

- The app requires a TTY. If you see "This app requires a TTY; run in a terminal.", open a real terminal and try again.
