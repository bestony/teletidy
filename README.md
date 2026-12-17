# TeleTidy

> Tidy up Telegram in seconds, not hours.

[Website](https://www.teletidy.com) · [Download Releases](https://github.com/bestony/teletidy/releases) · [Changelog](CHANGELOG.md) · [Developer Guide](development.md)

TeleTidy is a native desktop application for macOS, Windows, and Linux that helps you clean up Telegram bots, channels, groups, restricted chats, and contacts in bulk. It runs directly on your computer using your own Telegram account, with no third-party servers in between.

![TeleTidy Screenshot](docs/public/images/app-preview-en.png)

## Features

- **Organized into Five Tabs**:
  - **Bot (`🤖`)**: Remove old bots and delete chat history on both sides.
  - **Channel (`📢`)**: Leave broadcast channels you no longer follow.
  - **Group (`👥`)**: Leave supergroups and legacy groups in bulk.
  - **Restricted (`🚫`)**: Find restricted or banned channels and groups with quick platform filters (**All**, **All-Platform Ban**, **iOS Restricted**).
  - **Contact (`👤`)**: Remove selected contacts and clear 1-on-1 chat history on both sides.
- **Safe by Default**:
  - Automatically excludes channels and supergroups that you own.
  - Automatically excludes private chats with non-contacts.
  - Always shows a confirmation dialog before running any cleanup action.
- **Fast Selection & Filtering**:
  - Sort by **Default**, **Join Date ↑ (Oldest)**, or **Join Date ↓ (Newest)** without losing your selections.
  - Filter items by name in real time.
  - Use **Shift+Click** to select a range of rows, or use **Select All** / **Unselect All** within the current tab.
- **System Tray & Completion Notifications**:
  - Automatically paces large batches and waits through Telegram rate limits (`FLOOD_WAIT`).
  - Optionally hide TeleTidy to the system tray as soon as a cleanup task starts, and track live progress from the tray menu.
  - Receive a native desktop notification when cleanup completes — click it to jump right back to the summary.
- **Local & Private**:
  - Connects directly to Telegram from your machine.
  - Credentials and session files are stored locally on your device only.
- **Multilingual & Auto-Updates**:
  - Available in 51 languages (follows your system language or switch anytime in **Settings**).
  - Supports signed in-app updates via GitHub Releases.

## Download & Install

Download the latest build for your operating system from [GitHub Releases](https://github.com/bestony/teletidy/releases):

- **macOS**: `.dmg` disk image (Apple Silicon `arm64` and Intel `amd64`)
- **Windows**: `-setup-.exe` installer or portable `.zip` archive (`amd64` and `arm64`)
- **Linux**: `.deb`, `.rpm`, or `.tar.gz` archive (`amd64` and `arm64`)

## Getting Started

1. **Get your Telegram API credentials**
   - Sign in at [my.telegram.org](https://my.telegram.org) and open **API development tools**.
   - Create an application (if you do not have one yet) to get your **API ID** and **API Hash**.
2. **Sign in to TeleTidy**
   - Launch TeleTidy and enter your **API ID**, **API Hash**, and **Phone Number**.
   - Complete the Telegram login code (and 2FA cloud password, if enabled).
   - TeleTidy caches your session locally so you stay signed in across launches.
3. **Select and clean**
   - Choose a tab (**Bot**, **Channel**, **Group**, **Restricted**, or **Contact**).
   - Sort, search, and check the items you want to remove (use **Shift+Click** for range selection).
   - Click **Execute** and confirm. If **Hide to tray after starting** is checked, TeleTidy runs quietly in the background and notifies you when finished.

## Logs & Troubleshooting

Open the built-in log viewer from **Help → View Logs…** (`Cmd+Shift+L` on macOS, `Ctrl+Shift+L` on Windows/Linux) or from the system tray menu. You can filter warnings/errors and copy logs when reporting an issue.

## Development

For build instructions, architecture details, testing, localization, and release signing, see [development.md](development.md).

## Credits

Built with [MyGo](https://mygo.run/), [gotd/td](https://github.com/gotd/td), and [Kubai Icons](https://icons.kubai.design).
