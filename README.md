# CloudWatch Log TUI 🪵👀

A Command Line Interface (CLI) tool for viewing AWS CloudWatch Logs with a text-based user interface (TUI).

<img width="1910" height="989" alt="cloudwatch-log-tui" src="docs/screenshot.png" />

### 🚀 Features

- Browse and search Log Groups
- Browse Log Streams within a selected Log Group
- View log events interactively
- Vim-like keybindings (`j` / `k`) for intuitive navigation


### 🛠️ Installation


```bash
brew tap ryutaro-asada/cloudwatch-log-tui
brew trust ryutaro-asada/cloudwatch-log-tui
brew install cloudwatch-log-tui
```

Recent Homebrew versions refuse to load formulae from non-official taps until they are trusted.
`brew trust` records this once in `~/.homebrew/trust.json` (or `$XDG_CONFIG_HOME/homebrew/trust.json` if `XDG_CONFIG_HOME` is set).
To trust only this formula instead of the whole tap, run `brew trust --formula ryutaro-asada/cloudwatch-log-tui/cloudwatch-log-tui`.

To upgrade:

```bash
brew update && brew upgrade cloudwatch-log-tui
```

binary is available at [here](https://github.com/ryutaro-asada/cloudwatch-log-tui/releases)

### ▶️ Usage
To run the application:

```bash
cloudwatch-log-tui
cloudwatch-log-tui --profile my-profile --region ap-northeast-1
```

| Flag        | Description |
|-------------|-------------|
| `--profile` | AWS shared config profile. Default: `AWS_PROFILE`, or the `default` profile |
| `--region`  | AWS region. Default: `AWS_REGION`, or the region of the profile |
| `--version` | Print the version and exit without loading AWS settings or starting the TUI |

Without the flags, AWS credentials and region are read from the usual environment variables and AWS config files.
The application exits with an error if no region is configured.

The header line shows the profile (`env` when the credentials come from environment variables), the region,
and the account ID from `sts:GetCallerIdentity`. If the account ID cannot be fetched, the error is shown in its place.

### ⌨️ Keybindings

Press `?` for the current page's shortcuts. Scroll with `j` / `k` and press `?` or `Esc` to return to the same control.
Press `q` to quit. In a text field or an open dropdown, `?` and `q` go to that control instead.
`Ctrl-C` still quits from anywhere.

#### Log Group Panel
| Action                      | Key       |
|-----------------------------|-----------|
| Move Up/Down                | j / k     |
| Select Log Group            | Enter     |
| Search Log Groups           | /         |
| Leave the search field      | Enter / Esc |
| Move to Log Stream Panel    | Tab       |

The search runs as you type. It accepts the characters allowed in log group names (`A-Z a-z 0-9 . - _ / #`).
Moving onto `NextPage ...` / `... PrevPage` loads the next / previous page.

#### Log Stream Panel
| Action                      | Key       |
|-----------------------------|-----------|
| Move Up/Down                | j / k     |
| Add Log Stream and show its events | Enter |
| Move to Log Group Panel     | Tab       |

Each selected stream is marked with `x`; selecting more streams adds them (up to 100).
Selecting `All Log Streams` clears the selection, so events of every stream are shown.
Selecting another log group clears the selection.

#### Log Event Panel
| Action                      | Key    |
|-----------------------------|--------|
| Move to Next Widget         | Tab    |
| Change Option in Dropdown   | j / k  |
| Open Dropdown / Select Option | Enter |
| Close Dropdown              | Esc    |
| Back to Log Group Panel (from a closed dropdown) | Esc |
| Apply Filter Pattern        | Enter  |
| Press Button                | Enter  |
| Toggle newest first / oldest first | o |
| Toggle indented JSON / original messages | p |
| Show the last 5m / 15m / 1h / 3h / 12h / 1d / 7d | 1 / 2 / 3 / 4 / 5 / 6 / 7 |

Changing a date or time dropdown reloads the events. The filter pattern is applied when you press Enter in the filter field.
The view shows at most 1000 events: the newest ones, newest at the top, by default, or the oldest ones after pressing `o`.
The line above the events shows the current order. Press `p` to indent JSON without fetching the events again.
Other messages and saved files stay unchanged. The viewer colors ERROR, WARN, INFO and DEBUG messages
using the JSON `level` or `severity` field, or a level word in plain text.
The number keys set the start to that long before now and the end to the current minute,
update the dropdowns and reload the events. Use the dropdowns for any other range.
`o`, `p` and the number keys do nothing while you type in a text field or while a dropdown is open,
so you can still type a number into an open dropdown to jump to that option.

CloudWatch Logs can return the newest events first only when the start time is on or after 2024-01-01 00:00 UTC.
For an earlier start time the events are shown oldest first, and the order line says so.

`Save Button` writes all events of the current query to the path in `File`
(default: `output.txt` in the current directory), oldest first regardless of the view order.
Tab from the filter to `Format` and use `j` or `k` to choose how events are saved.

- `Message` (default) writes only the message text.
- `Details` prefixes each line with the UTC timestamp and log stream name, for example
  `2026-03-01T10:05:00.123Z api/server-1 request complete`. Missing metadata is shown as `-`.
- `JSONL` writes one JSON object per event with `timestamp` (Unix milliseconds), `logStreamName`
  and `message`. Line breaks in the original message are preserved as JSON escapes.

Changing the format leaves the viewer and the current query alone.
The status line at the bottom shows the absolute path and the number of events when the save is done.

### 📝 Log file

Errors are shown in the status line at the bottom and written to a log file:

- macOS: `~/Library/Caches/cloudwatch-log-tui/cloudwatch-log-tui.log`
- Linux: `$XDG_CACHE_HOME/cloudwatch-log-tui/cloudwatch-log-tui.log` (default `~/.cache/...`)

### 📄 License

MIT License

### 🤝 Contributing

Contributions are welcome! Feel free to open issues or submit pull requests.
