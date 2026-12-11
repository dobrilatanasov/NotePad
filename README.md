# NotePad

A tiny plain-text notebook for Windows. Every page is a `.txt` file in
`Documents\NotePad`, named by its date and title. There's no formatting, no
database and no save button. It opens instantly and stays out of your way.

![NotePad in the light theme](docs/light.png)

## Download

Get **NotePad.exe** from the [latest release](../../releases/latest). It's a single
file, about 2.6 MB, with nothing else to install.

Double-click it and NotePad offers to install itself for your Windows user. It
adds itself to the Start menu, the desktop, and the "Open with" list for `.txt`
files. No administrator rights are needed. Choose **No** to run it from where
it is instead.

If Windows Security's **Controlled folder access** (ransomware protection) is
on, it blocks new apps from writing into Documents. NotePad notices and offers
to add itself to the allowed apps. Windows asks for administrator permission
once, and protection stays on for everything else. If you'd rather do it
yourself, NotePad opens Windows Security and shows where to click.

> Windows SmartScreen may warn about an unknown publisher the first time,
> because the app isn't code-signed. Choose **More info → Run anyway**.

Requires Windows 10 or 11 (64-bit).

## How it works

- **One page at a time.** Type a title at the top right and write below it.
  The date of the page sits under the title.
- **Pages save themselves** half a second after you stop typing. The title bar
  shows `NotePad · saved`.
- **Your files stay readable everywhere.** A page called *Meeting notes* made
  on 11 December 2026 is saved as
  `Documents\NotePad\2026-12-11 Meeting notes.txt`. Rename the title and the
  file is renamed with it. Open the folder in Explorer, back it up, sync it
  with OneDrive: they're just text files.
- **The index** lists every page, newest first. Type to filter by title.
  **Pin** the pages you use most and they stay at the top.
- **Copying is effortless.** One click copies the whole page, and anything you
  paste arrives as plain text.
- **Other `.txt` files** open in place: drop them on the window or use "Open
  with". NotePad keeps their encoding (UTF-8, UTF-16, or the older Windows code
  pages such as Cyrillic 1251) and their line endings exactly as they were.
- **Several windows** can be open, one page in each. A page that's already
  open is never opened twice; NotePad brings its window to the front instead.

| Dark | Matrix, with the index open |
|---|---|
| ![Dark theme](docs/dark.png) | ![Matrix theme with the index](docs/matrix-index.png) |

## Keyboard

| Keys | Does |
|---|---|
| `Ctrl+N` | New page |
| `Ctrl+Shift+N` | New window |
| `Ctrl+O` | Open or close the index |
| `Ctrl+T` | Switch theme: light → dark → matrix |
| `Ctrl+Shift+C` | Copy the whole page |
| `Ctrl+S` | Save now (it saves on its own anyway) |
| `Ctrl+W` | Close the window |
| `Ctrl+wheel` / `Ctrl+0` | Zoom the text / reset zoom |
| `Enter` / `Tab` in the title | Jump to the text |
| `↑` `↓` `Enter` in the index | Pick a page and open it (`Shift+Enter`: in a new window) |
| `Esc` | Back from the index to the page |

In the index, hover a page to pin it or move it to the Recycle Bin.
Middle-click a page to open it in a new window.

## What it deliberately doesn't do

No bold or italics, no Markdown, no tabs, no tags, no folders, no sync, no
accounts, no settings screen. The theme and zoom are remembered; that's all
there is to configure. If you want your notes on another PC, put
`Documents\NotePad` in OneDrive (on many PCs Documents already is).

## Where things are kept

| What | Where |
|---|---|
| Your pages | `Documents\NotePad\*.txt` |
| Pins | `Documents\NotePad\.pins` (hidden, travels with the folder) |
| Theme, zoom, window size | `%APPDATA%\NotePad\settings.ini` |
| The program | `%LOCALAPPDATA%\Programs\NotePad\NotePad.exe` |

**Uninstall** from Windows Settings → Apps → Installed apps → NotePad.
Your pages are kept.

## Building from source

You need [Go](https://go.dev/dl/) 1.22 or newer, and nothing else. The app talks
to Windows directly through the standard library, with no third-party
packages.

```powershell
.\build.ps1
```

This draws the icon, embeds it with the manifest, runs the tests, and writes
`build\NotePad.exe`.

To try a build without touching your real notebook, point it at another folder:

```powershell
$env:NOTEPAD_HOME = "$env:TEMP\notepad-test"; .\build\NotePad.exe
```

| File | Contents |
|---|---|
| `main.go` | Start-up, single running copy, windows, keyboard loop |
| `window.go` | The page window: header, title, editor, saving |
| `index.go` | The index: list, filter, pins, Recycle Bin |
| `store.go` | Files, names, encodings, pins, settings |
| `theme.go` | Colours and fonts |
| `rain.go` | The one-second Matrix code rain |
| `install.go` | Self-install and uninstall |
| `win32.go` | Windows API bindings |
| `tools/mkres` | Draws the icon and writes the Windows resources |

## License

NotePad is released under the [MIT License](LICENSE).

It includes the [IBM Plex Mono](https://github.com/IBM/plex) typeface,
© IBM Corp., under the SIL Open Font License 1.1 ([fonts/OFL.txt](fonts/OFL.txt)).
