# <img src="assets/icon/sshtermy-128.png" alt="sshTermy icon" width="48" height="48" align="top"> sshTermy

🇬🇧 English · 🇩🇪 [Deutsche Version](README.de.md)

**SSH terminal with an AI copilot** for Windows 11 ARM64, Windows x86 (32/64 bit), macOS and Linux.
*Idea: Dominik Bornhäußer*

[![Buy Me a Coffee](https://img.shields.io/badge/Buy%20Me%20a%20Coffee-support-FFDD00?logo=buymeacoffee&logoColor=black)](https://buymeacoffee.com/zquu1xu570)

Like sshTermy? You can buy me a coffee with the button above, in the About dialog (F12 → `b`) or after every update (the page then opens once in your browser by itself).

![Goal mode](docs/bilder/en/03-ziel-modus.png)

sshTermy is a lean terminal application (TUI, a single file, ~9 MB, no installer, no cgo) with:

- **Connection manager** with an encrypted store (AES-256-GCM, Argon2id, plus DPAPI on Windows)
- **a real SSH terminal** (xterm-256color, truecolor, vim/htop/tmux, scrollback, tabs, jump hosts)
- **Auto-reconnect**: if the line drops (Wi-Fi, VPN, standby), sshTermy reconnects the session by itself, restarts running tunnels and reattaches tmux/screen (can be turned off in the palette). After **sleep or a network change** (other Wi-Fi, VPN on/off) every line is checked within seconds instead of waiting for the keepalive timeout; while there is no network at all, sshTermy waits without using up its attempts. A clean `exit` or `logout` instead closes the tab right away (the last one leads back to the manager)
- **Persistent session** (idea: Dominik Bornhäußer): per connection, always land in the same tmux/screen session on connect, even from another computer. Other sessions already running? sshTermy asks which one. Same session name in two tabs or on two computers = mirrored screen; "view only" attaches tmux read-only. The palette opens a second watching tab or copies an `ssh … tmux attach -r` command for colleagues. Not on switches, Telnet or console.
- **Mac app**: `sshTermy.app` is a real Mac app (Universal: Apple Silicon and Intel) with its own **menu bar** (sshTermy, File, Edit, View, AI, Window, Help), Dock icon and the usual shortcuts: ⌘N new tab, ⌘W close tab, ⌘, settings, ⌘Q quit (asks while connections are open; ⌘Q again quits), ⌘H hide, ⌘M minimize, ⌘V paste, ⌘+ / ⌘− / ⌘0 font size, ⌃⌘F full screen. The menus show sshTermy's own keys (⌘ = Alt, F1 … F12) and follow your key bindings and language; pressing a key does exactly what the menu entry does. Install with `brew install --cask sshtermy`, the one-line installer or `sshtermy_macos_app.zip` from the releases; an app from an older installer moves itself to the new layout on its next start
- **Own window** (no terminal needed): double-click `sshtermy.exe` in Explorer, open `sshTermy.app` on the Mac or run `sshtermy -window`, and sshTermy opens its own window with Cascadia Mono, Nerd Font symbols and emoji built in. Images from the server show pixel-perfect, files dragged onto the window are offered for upload, ⇧F10 moves a tab into a second window of its own (it takes the scrollback along; mouse wheel, ⇧PgUp/⇧PgDn, ⇧Home/⇧End scroll there too). All keys arrive (Alt+⏎, ⇧F1 … ⇧F12, Ctrl+Space), Ctrl+⇧V or ⇧Insert paste (Windows also Ctrl+V, Mac ⌘V), Ctrl + / Ctrl − / Ctrl 0 or Ctrl + mouse wheel change the font size (remembered), F11 toggles full screen. The window draws frames, bars and curves as **real graphics**: round frames with soft shadows, usage bars as rounded pills, keys, buttons, badges and selection bars as rounded chips, the live curves of the host overview (F6) and of containers as smooth areas with a color gradient. Output from the server (htop, mc …) stays character for character as it is; turn it off in palette › Settings › “Window: real graphics” or with `SSHTERMY_NO_GFX=1`. Everything uses **one font** (Cascadia Mono) and one style: menu icons are real pictograms from the built-in Nerd Font, drawn a bit larger, keys in the bottom bar all look alike (“F1 Help”) and the bars are calm single-color surfaces. The proportional **Inter** font for menus and panels is still there as an option (palette › Settings › “Window: menu font Inter”; `SSHTERMY_NO_PROSE=1` forces it off). With palette “Motion” on, popups glide in and fade out smoothly, the mouse wheel moves the scrollback pixel by pixel instead of in jumps, and switching color schemes cross-fades (`SSHTERMY_NO_MOTION=1` turns only the window motion off). The window starts in **full screen** by default; palette › Settings › “Window at startup” switches to maximized or “as last time” (size and position are remembered). The system title bar of the window takes the background color of the current theme (exactly on Windows 11 and the Mac, dark or light on Windows 10 and Linux) and follows a theme change. Started from a terminal, sshTermy runs in that terminal as before; `-tui` forces it
- **Local shell** (Alt+L): your own PowerShell (Windows, via ConPTY), zsh or bash (macOS/Linux) as a tab, with AI help, goal/agent/plan mode, split view, tabs and session log. Danger rules and agent levels apply on your own computer too; the agent drops its scripts in `~/.sshtermy-agent`. Or save it as a connection (“Connect via: Local”) with its own shell (`pwsh`, `cmd`, `wsl`, `bash -l` …) and start folder
- **Remote PowerShell (WinRM)**: log into Windows servers like `Enter-PSSession`, without SSH on the server (“Connection type: PowerShell”, ports 5985/5986). NTLM also for domain accounts, Kerberos for servers without NTLM, messages encrypted over HTTP, or HTTPS; own input line with history, Tab completion via the server and multi-line input. The AI suggests PowerShell commands, danger rules for Windows apply. Palette: `Enter-PSSession srv01` or `winrm admin@srv01`
- **Desktop (RDP/VNC)** (Alt+D, manager right-click, palette “desktop”): opens the computer's own Remote Desktop or VNC program for the connection: Windows `mstsc`, on the Mac the *Windows App* (RDP) or Screen Sharing (VNC), on Linux Remmina, FreeRDP or TigerVNC. For SSH connections the desktop runs **encrypted through that SSH connection** (to `localhost:3389` or `:5900` on the server, like `ssh -L`), for PowerShell connections with a jump host through the jump host, otherwise directly. An open tab of the connection is reused (no second login, the tunnel shows in F4), and the tunnel closes on its own once the desktop window is closed. Windows (PowerShell connection, tag `windows` or detected system) gets RDP, everything else VNC; the connection field *Desktop* under Advanced changes that (`rdp`, `vnc:5901`, `rdp:3390 direct`, `off`)
- **Open in VS Code** (Alt+P, manager right-click, F5 right-click on a folder): opens the server in Visual Studio Code with the *Remote - SSH* extension, in the folder the terminal is in. VS Code connects by itself; sshTermy writes the connection and its jump host chain (as `ProxyJump`) to `~/.ssh/sshtermy_config` and, after asking once, adds `Include sshtermy_config` at the top of `~/.ssh/config` (your other entries stay). Key files are referenced, passwords and embedded keys stay in sshTermy (VS Code then asks itself or uses the SSH agent). Also works for the local shell (opens its folder)
- **Forgiving everyday use**: Ctrl+Q and closing the window ask first when connections are still open; deleting a connection, folder or runbook happens right away and a toast offers **undo** for 10 s (Ctrl+Z in the manager or click); **Ctrl+T in the connection form tests** reachability, host key and login before you save; Esc in a form asks before discarding changes; failed connections say in **plain language** what's wrong and what helps (“Login rejected”, “No answer from sw1:22 … VPN or jump host?”, `e` edits the connection), the original error stays below in gray. If a server shows a **new host key** (reinstall, factory reset), `k` compares old and new fingerprint and accepts the new one after a second confirmation. If client and server share no **SSH algorithm**, the card names the stage (key exchange, host key, encryption, MAC) and what the server offers; `c` copies the details for the device's admin
- **Simple mode** (palette › Settings › General): hides pro features (broadcast, network, team, agent, recording, MCP, audit …) from the palette overview, settings and key bar; searching in the palette still finds everything
- **Quick connect**: type `user@host:port` or `ssh -p 2222 user@host` into the palette without saving the connection (agent/default keys, otherwise password)
- **Change several connections at once**: in the manager Space marks a connection, `*` all visible ones (with a search or `#tag`, all hits). After that `e` (bulk change: add or remove tags, user, protection, color), `v` (move) and `d` (delete, with undo) apply to all marked ones; Esc clears the selection.
- **Tasks per connection or folder** (`u` in the manager, Alt+A in the terminal): open work with a due date (“renew certificate by 12/12”). ⏎ starts a task as a goal in the connection's open tab (goal or agent mode, as last chosen); afterwards it waits “to review” with the AI's message and the cross-check's finding, `a` checks it off. Folder tasks apply to every connection in it (⇧N adds one). The manager's detail column shows open and due tasks, and a notice at start reminds you of due ones. They travel with the sync, never into a team package.
- **Note per connection**: a free field just for you (contact person, maintenance window, location). It shows in the manager on the right, the search finds it, and it is never sent to the AI. “AI notes” remain the field for hints to the AI.
- **Start command per connection** (form › Advanced): typed visibly once after login, e.g. `cd /srv/app` or `sudo -i`. The form rejects dangerous commands; a start command is never taken over from a team package.
- **Wake-on-LAN**: a powered-off machine in your own network can be woken from the manager (click “Send Wake-on-LAN”, palette “wake”, or `w` in a disconnected tab). sshTermy remembers the MAC address on the first connect, or you enter it under Advanced.
- **Placeholders in quick commands**: `systemctl restart {{service}}` asks for the value when run, `{{service:nginx}}` suggests one; the last value is prefilled next time. If only the inserted value makes the command dangerous, sshTermy asks first.
- **Scroll back**: mouse wheel or ⇧PgUp / ⇧PgDn scroll through the scrollback, ⇧Home jumps to its start, ⇧End or Esc back to the bottom. New output does not push the view away while you read. While you are scrolled back, a **bar on the right edge** shows where you are and where commands are (• ok, × failed); a click jumps there, and the header counts the **new lines** that arrived meanwhile
- **Who is waiting for you**: a tab that waits for a password, a `[y/N]` question, a key or a pager (`--More--`) gets a `?` in the tab bar; Alt+G jumps to the next tab that waits or has a notice. **AI coding agents** in a tab (Claude Code, Codex, Gemini CLI, OpenCode, Copilot CLI, Cursor Agent, Qwen Code) are recognized: the tab shows whether the agent is working, waiting for your approval (`◆`, plus a desktop notification) or done. The tab list (Alt+T) shows the state as text.
- **Overview: waiting, running, recent** (Alt+B, also in the manager): one window across all tabs. *Waiting for you*: agent or goal waiting for approval or an answer, a program waiting for input, an AI coding agent waiting for approval. *Running*: agents, goals, long commands, AI coding agents and schedules. *Recent (24 h)*: long commands, goals and schedule runs that finished, with ✓/×. ⏎ jumps to the tab or shows the run.
- **Click on a desktop notification** (Linux; on Windows and macOS by bringing sshTermy to the front) jumps straight into the tab it was about.
- **Tabs from last time**: when you start sshTermy, it offers to reopen the tabs (with split view) of the last session; palette › “Tabs from last time” sets it to always or never.
- **Output from last time and “Recently closed”**: when sshTermy reopens a tab (after a restart or from the list of recently closed tabs: right-click a tab or palette *Recently closed tabs*), what last ran in it appears dimmed above the new session, up to 200 lines with a separator. The lines come from the encrypted session log; with the log off the tab stays empty.
- **Background service** (palette › “Background service”, when sshTermy runs in a terminal): sessions keep running when you close the terminal window; start `sshtermy` again to attach. Ctrl+Q then offers `a` = detach (window closes, sessions keep running) next to quitting.
- **Clipboard history** (Alt+Y): the last nine things you copied in sshTermy (selection, panel text, commands, paths, OSC 52 from the server) as a list; ⏎ or the digit pastes at the prompt (with paste protection). Kept in memory only until sshTermy quits; lines that look like a password, token or key never go in.
- **Search the web**: right-click a selection for a small menu: *Copy* (as before, ⏎), *Search the web* (e.g. an error message), *Paste*. Only the selected text is sent, without passwords, at most 300 characters; pick the search engine (DuckDuckGo, Google, Bing, Startpage, Ecosia) in the palette (“search engine”).
- **Select by keys** (Alt+C): move with arrows or hjkl, `w`/`b`/`e` by word, `v` starts the selection, `V` whole lines, `y` copies, Esc ends.
- **Clear screen** (Alt+X): clears screen and scrollback, the input line stays (also in the palette).
- **Own header fields**: the header can show the time and the first line of a command of your choice, e.g. `git -C ~/repo branch --show-current` or `cat /sys/class/power_supply/BAT0/capacity` (palette › “Header”; runs every 30 s, `@60` at the end changes it).
- **Select across pages**: drag past the top or bottom edge of the terminal and it keeps scrolling while the mouse stays there (faster the further away), the selection grows along; ⇧+click extends an existing selection to the click, also after scrolling with the wheel. Works in tmux too: sshTermy scrolls tmux's copy mode and fetches the text from the server when it reaches beyond the screen.
- **Search across all tabs** (Alt+S): one search term, the hits from the scrollback of all open tabs in one list; ⏎ jumps to the tab at exactly that line.
- **Commands as blocks**: Alt+PgUp / Alt+PgDn jumps from command to command in the scrollback, Alt+O lists the commands of the tab (with time, duration, ✓/×): ⏎ jumps there, Ctrl+C copies just that output, Ctrl+K hands command and output to “Ask AI”, Ctrl+L shows it in full.
- **New tab via the manager**: `+` in the tab bar, Alt+N or a click on the `>_ sshTermy` logo opens the connection manager with folders, search and tags; the connection you pick (⏎ or double-click) opens in an additional tab, the current tabs stay open. Esc goes back without a new tab.
- **Drag tabs with the mouse**: a tab can be dragged to another position in the tab bar.
- **Everything with the mouse**: every menu and window can be opened and left again by clicking. Keys mentioned in hints, messages and dialogs (“p, then o”, “Esc cancels”, “Ctrl+C”) are shown as small key buttons, just like in the footer. “Esc back” stays clickable in the footer even in a narrow window, the mouse wheel scrolls in all lists and result windows (config diff, security check, session logs, log view …), the mouse back button works like Esc everywhere, a right-click on empty space goes up one level in the command menu, a click outside closes result windows. In the help (F1) a click switches the tab, a click selects a row, a double-click runs it. In the manager a right-click on empty space shows new connection, new folder, import, scan network, tag filter and fold/unfold all folders; folders and connections also have “Tasks …” and “New folder here …” in their right-click menu
- **Finished in the background**: a command that ran 10 s or longer in a hidden tab marks the tab (✓ / ×) and shows a toast; if the sshTermy window is in the background you also get a desktop notification (Windows, macOS, Linux). The terminal bell marks the tab too. Both can be switched off in the palette
- **Phone notifications** (palette *Phone notifications*: ntfy, Gotify or webhook): whatever comes as a desktop notification (long command done, schedule ran, log watch, color rule with `!`, a program or AI agent waiting for you, cross-check with doubt) also goes to your phone when you are away: window in the background, locked or no key for 5 minutes. The text passes the secret filter, when locked no command is in it; failures and waiting come with high priority. A test notification follows the setup. Synced; only the computer where you set it up sends (switchable to “all computers” in the menu), so nothing arrives twice.
  **Approve from the phone** (ntfy only, switch *Approve from the phone* in the same menu): when the agent or the goal mode waits for your approval while you are away, the notification shows the command and two buttons, *Allow once* and *Deny*. The answer goes to the reply topic (`…/topic-antwort`), sshTermy picks it up within seconds and carries on (a denial asks the AI for something else). Each button only fits that one step: if you decided at the computer in the meantime, the answer does nothing. Never from the phone: dangerous commands (also a line in a script), commands that read secrets, questions from the AI, starting a plan, and nothing when sshTermy is locked. The session log notes “approved from the phone”.
- **Agent forwarding** per connection (like `ssh -A`): `git pull`, `ssh` and `scp` on the server use your local keys from ssh-agent, Pageant or the Windows OpenSSH agent, the keys never leave your computer
- **X11 forwarding** per connection (like `ssh -X`): graphical programs from the server open here; needs a local X server (XQuartz, VcXsrv, WSLg), the X cookie never leaves your computer
- **FIDO2 security keys** (`id_ed25519_sk`, `id_ecdsa_sk`, e.g. YubiKey) are used directly; sshTermy asks you to touch the key (needs OpenSSH ssh-agent/ssh-add)
- **Up-to-date encryption:** key exchange with ML-KEM (`mlkem768x25519`, quantum-safe) whenever the server supports it. Old devices that only speak SHA-1/CBC still connect, but sshTermy shows a yellow notice and the host overview (F6) lists the old algorithms under “SSH” (otherwise e.g. “… · quantum-safe”)
- **Password manager instead of stored passwords**: in the connection form “Password from” and (under Advanced)
  “2FA code from”: `op://Vault/Item/password` (1Password CLI), `bw:Item` (Bitwarden CLI), `keepassxc:file.kdbx:Item`
  (KeePassXC, asks for the database password), `pass:name` or `cmd:command`. When a server asks for a one-time code
  (“Verification code”), sshTermy takes the TOTP code from the same source, also after a key login.
  Only the reference is stored, never the password
- **Kerberos/GSSAPI login** (login `kerberos`): uses the company domain ticket from the Windows sign-in or `kinit`, no password needed; without a ticket it falls back to the password
- **Images in the terminal**: Sixel (`img2sixel`, `chafa -f sixel`, gnuplot), the kitty graphics protocol (`kitty +kitten icat`, `viu`, `timg`) and iTerm2 inline images (`imgcat`) show up as colored half blocks right in the text, in every terminal with 24-bit color, in the scrollback and in split view. Two pixels per cell, so plots and photos are recognizable, not pixel-perfect. In kitty, Ghostty and sshTermy's own window the images show pixel-perfect instead (kitty graphics with Unicode placeholders, so they still scroll with the text; off with `SSHTERMY_NO_PIXELS=1`)
- **Clipboard from the server (OSC 52)**: what you copy in tmux or vim on the server lands in your local clipboard. The server can never read it
- **Split view** (Ctrl+T): up to six sessions at once in seven layouts, resize with the mouse or Alt+⇧+arrow, zoom one pane (Alt+Z), swap panes by dragging their title, optionally dim the other panes. The layout survives updates; **workspaces** (w in the manager) save layout and connections to reopen in one go, “Last used” is remembered on quit, `g` on a folder opens all its connections as a grid
- **Panel left, right or bottom**: the side panel (goal, ask AI, companion, tunnels, F6) sits on the right, left or bottom (palette *Dock the side panel*); drag its edge with the mouse to make it wider or taller, sshTermy remembers the size. In wide windows **F5 and the log view sit beside the terminal** instead of over it (palette *F5 and log view beside the terminal*): click into the terminal to keep typing there, F5 brings the files back to the front. In split view the **title line of every pane** shows the folder, the last command with result and duration (✓ 2 s, × 1) and the load if F6 knows it.
- **Type into all split panes** (Alt+I in split view): what you type goes live to every visible host, e.g. the same change on four switches. Enter only goes through if the line is harmless on every host
- **SSH certificates**: keys signed by a company CA (`id_ed25519-cert.pub` next to the key, or any path in the connection) are used automatically; an expired certificate is reported with its date
- **Files right in the terminal (trzsz)**: run `tsz file` on the server to download into your Downloads folder (sshTermy asks first and never overwrites an existing file), or `trz` to upload; works through `sudo su`, several hops and devices without SFTP. ZMODEM (`sz`/`rz`) is detected and cancelled with a hint instead of hanging
- **Screen lock**: palette “Lock now” or automatically when idle (5/15/30/60 min). Open sessions keep running behind the lock, only the master password unlocks the screen. **Change master password** (palette → Settings › Security) also switches the Windows sign-in (DPAPI) on or off later
- **One header line**: logo and tabs on the left, the state of the active session on the right (who@where, connection time, latency, character set, goal, tunnels, AI) plus warnings such as root; production hosts (group/tag “Produktion”, “prod”, “live”) carry a red **▲ PRODUCTION** badge (also above each pane of the split view). All badges share two forms: grey with colored text for state, a tinted badge for warnings (production, LAB/TEST, root, recording, guard off, agent waiting). The monitoring badge only spells out a value when a limit is crossed (“▲ /srv/data 92 %”), otherwise it is a small ▤ that opens F6. When space runs short, details on the right go first, then tab names get shorter. The version and “Idea: Dominik Bornhäußer” live in the About window (F12) and the start screen
- **Function key bar** at the bottom like in classic tools: `1Help 2Goal 3AI 4Tunnel 5Files 6Host …`, click the digit or press the key
- **Files (F5)**: SFTP over the same connection, local on the left, server on the right (opens in the folder you are in on the terminal: via the shell's OSC 7 or from a `user@host:/path$` prompt, otherwise in the home folder), upload and download files and folders, drag with the mouse to the other side, mark several with Space. Dragging files from Explorer/Finder into the window uploads them, even straight from the terminal. While copying, a bar shows percent, MB/s, time left and “file 2 of 5”, with a small speed curve. **No permission** (e.g. upload to `/opt/…`): sshTermy asks whether to repeat it with sudo (press j twice, every connection counts as production) and then copies via a private temp folder and `sudo cp`; the same works for download, delete, rename, permissions, new folder and saving from your own editor. sudo password: login password, OS keychain or prompt; it never appears on the command line
- **Files with the mouse**: double-click a file to view it right in sshTermy (line numbers, colors, wheel scrolls, drag selects and copies, `/` searches, `f` follows like `tail -f`, `w` wraps; big files load beginning and end). Images, PDFs and Office files open with the default app of your computer (server files are downloaded first). Programs and scripts (`.exe`, `.bat`, `.ps1`, `.lnk`, `.sh` …) ask first, and a server file name containing path parts (`..\`) is never downloaded. A single click shows the start of a text file below the list (`v` turns that off). Right-click opens a menu: view, edit, open with default app, copy, download/upload to …, rename (`F2`), change permissions, copy path (`y`), `cd` here in the terminal, delete. Click a part of the path (/ › etc › nginx) to jump there, buttons for ↑ ~ reload, new folder and hidden files, click a column header to sort (`s`), Ctrl+click marks one by one, Shift+click a range, the mouse back button goes up a level
- **Files like a file manager (F5)**: `d`/Del moves to the **trash** (server and Linux: `~/.local/share/Trash` like file managers and trash-cli, Mac: `~/.Trash`), `Ctrl+Z` restores, `⇧D` deletes permanently. **Pack and extract** right on the server without downloading: `z` packs as `.tar.gz`/`.zip`/`.tar`, `u` extracts into a new folder next to it (locally sshTermy does it itself, archives with `../` are refused). **Find file** `/`: fuzzy across the whole folder tree from here (“ngcf” finds `nginx.conf`), ⏎ jumps there. **Space hogs**: `i` computes folder sizes and sorts the largest to the top, `⇧I` finds duplicate files (same checksum) and shows how much space would be freed. **Places** `g` (or ♦ in the path bar): bookmarked folders (`m`), home, `/`, `/var/log`, `/etc` …, mounted drives, trash and recently visited folders; as a sidebar on the left in a wide window; `Alt+←/→` goes to the previous/next folder. **Rename many** with `⇧F2`: the names come as a list in your own editor, after saving sshTermy shows the changes or, per line, what doesn't work; swapping works, on errors everything is rolled back. **Cut/paste** `x`/`p`: moves on the same side, copies to the other side and then deletes the original. **Preview** now also shows folder contents, archive contents, image size, colored Markdown, CSV as a table (`t` in the viewer toggles) and keywords per programming language
- **Server file in your own editor**: `e` in F5 (server side) or the palette entry “Open server file in your own editor” with a path opens the file in VS Code, Notepad++, TextEdit … on your computer; every save uploads it back over the same connection (owner and permissions stay). Choose the editor: palette → Settings › “Editor for server files” (e.g. `code --new-window`)
- **Color rules for output**: text without its own color gets colored, errors red, warnings yellow, ok/up green, IP addresses blue, MAC addresses purple, switch syslog (`%LINK-3-UPDOWN`) by severity; never in vim/htop. Own rules “color pattern” (colors in English or German; palette → “Color rules for output”); with `!` in front sshTermy notifies you when the pattern shows up in a hidden tab (the tab gets a `!`, a toast, a desktop notification if you like)
- **Host overview (F6)**: servers show CPU, load, RAM, every disk (all real file systems; tmpfs, overlay, snap and the like are left out), uptime and pending updates when you connect, as cards: the machine (system, CPU, RAM, uptime), four live tiles (CPU, RAM, network, disk, with the time axis inside; small values zoom, e.g. RAM “up to 10 %”), disks and state (updates, security, hardening, tunnels, inventory, warnings). A card over a limit turns yellow. The disk warning limit (`g`) applies to each disk separately.
  On Linux servers, while F6 is open, live Braille graphs show CPU, RAM, network and disk (every 2 s, `t` switches
  5 min / 1 h, `z` shows them large over the terminal with the top processes; a small read-only script in its own
  exec session, closing the panel ends it). Switches, routers and firewalls (ArubaOS-Switch/ProCurve, ArubaOS-CX, Cisco IOS/NX-OS/ASA/Small Business, Arista, Juniper, HPE Comware, Huawei, Dell, Extreme, Ruckus, Allied Telesis, Netgear, Zyxel, TP-Link, Lancom, MikroTik, FortiGate, Palo Alto, Sophos, Check Point, SonicWall, WatchGuard, pfSense/OPNsense, VyOS/EdgeOS, UniFi and more; see *Command sets*) show firmware, ports and VLANs on request; the show commands run visibly at the prompt, never as a hidden exec session
- **Container center** (`c` in F6 or palette “docker”): Docker and Podman containers and Kubernetes pods of the server in one screen, read over a separate exec session. Running containers get **live values**: CPU and RAM bars that turn yellow and red, network and disk per second (`t` totals), PIDs, and two-minute CPU/RAM curves with average and peak for the selected one; `s` sorts by CPU, RAM, network, disk, PIDs or name, `r` reverses. **Compose projects** form one row (“3/4 running · 1 unhealthy”, summed CPU/RAM) with their services below; the dot shows the health check (green, yellow starting, red unhealthy), ←/→ fold, `v` flat list. **Logs in one stream**: `l` (or ⏎ on a project) follows the container, all marked ones (Space) or the whole project, each container in its own color, stderr marked with ┃, errors and warnings highlighted (plain text, JSON, logfmt, nginx), `/` filters by regular expression with highlighted matches, `w` wrap, `t` timestamps; project logs pick up recreated containers and resume at the last timestamp. `d` **details**: docker inspect in sections (state, health, Compose, networks with IP and DNS names, ports, mounts, environment, labels), values whose name sounds like a password, token or key are hidden until `s`. `X` **clean up with preview**: lists exactly which stopped containers, untagged or unused images, volumes (named ones marked), networks and how much build cache would go, then inserts a command that removes only those. `e` **edits the Compose file** in your own editor; on save sshTermy checks it with `docker compose config` on the server, shows the image changes and the diff, and only `j` writes it (`u` writes and inserts pull + up -d). `E` **events** of the last 24 hours and live, `f` problems only. `M` **proxy map**: which domain reaches which container through Traefik, Caddy, caddy-docker-proxy, nginx-proxy, Nginx Proxy Manager, SWAG or plain nginx (from labels and the proxy's own config), warns when a routed container is also published on a host port; `t` traces a container, Tab shows networks. ⏎ opens a shell, `L` follows logs in the terminal, `k` lets the AI analyze the last log lines. Restart (`R`), start/stop (`o`), update (`u`) and clean-up are only inserted at the prompt, ⏎ runs them. Uses `sudo -n` when docker needs root and sudo works without a password
- **Kubernetes view** (`K` in F6 or in the container center, palette “kubernetes”): what kubectl sees on the server, read-only over a separate exec session (kubectl, k3s, microk8s or oc; `sudo -n` when the k3s kubeconfig belongs to root; only the context's namespace when the user may not list namespaces). Five tabs (Tab or 1–5): **workloads** (Deployments, StatefulSets, DaemonSets with ready/desired, … while a rollout runs, broken ones on top), **pods** (state such as CrashLoopBackOff, OOMKilled or Pending, restarts, node, CPU/RAM from `kubectl top` when metrics-server runs), **services** (type, cluster IP, ports, external address), **nodes** (ready, cordoned, roles, version, load, capacity) and the cluster's **warnings**; each tab shows how many have a problem. `n` picks the namespace, `c` the context (only for sshTermy, the kubeconfig stays as it is), `f` problems only, `/` search. ⏎ on a workload or node shows its pods, ⏎ on a pod opens a shell (asks for the container if there are several), `l` follows logs in the terminal (a workload: all its pods), `d` shows `kubectl describe`, `k` lets the AI explain why a pod does not run (describe plus the last log lines, also of the previous container). Scale (`s`), rollout restart (`R`), roll back (`U`), delete pod, edit, port-forward (`p`, then F4 brings the port to your computer), cordon/uncordon (`o`) and drain (`D`) are only inserted at the prompt; ⏎ runs them. Secrets are never shown
- **Container alerts**: on every connected Linux server with Docker or Podman sshTermy follows `docker events` in the background (read-only) and reports a container that keeps crashing (3× in 10 min, deliberate stops don't count), turns unhealthy or is killed for lack of memory (OOM), as a toast and, when you are away, on the desktop and phone. Settings › Logs › *Container alerts* turns it off
- **Log view (Alt+E, or `l` in F6)**: reads the logs of the system you are on, read-only, and shows anomalies instead of lines. Linux/BSD: journalctl (or syslog files), failed units and package updates; Windows (PowerShell/WinRM): event logs System/Application, failed sign-ins 4625/4740 and stopped automatic services; switches and firewalls: the log commands typed visibly at the prompt (ProCurve/CX, Cisco, Junos, RouterOS, FortiOS, UniFi) plus a port bar. Same lines are grouped into patterns locally, without AI (numbers, IPs, MACs replaced), known patterns get a plain title, hint and read-only check commands (`1`…`4` insert them). `n` *What's new?* compares with your last look (new, much more frequent, gone; the baseline stays encrypted on this computer), `x`/`X` hides noise for the host or the whole folder (synced). `t` timeline: errors and warnings per time slot with marks for reboots, package updates, config changes and your own commands; ←→ picks a slot, `k` asks the AI what happened there. `k` lets the AI explain a pattern, `b` writes an AI status report from the condensed patterns only (cause, connections, what to check). `z` period 1 h … 7 days, `w` log watch alerts, `c` copies as Markdown. On switches and firewalls `s` sets up syslog to sshTermy: it shows the vendor's commands with your own IP and types them visibly after you confirm (nothing is saved on the device; `write memory` stays with you). Syslog received by sshTermy is merged into the switch's log view, so it reaches further back than the device's own buffer.
- **Log watch** (Settings › Logs & audit › *Log watch*: errors or errors + warnings): while a tab is open, sshTermy follows its logs in the background (Linux `journalctl -f`, Windows over WinRM every minute) and reports only what is new compared with the last log view or critical, each pattern at most once an hour: toast, ▲ on the tab, desktop notification when sshTermy is in the background. Hidden noise stays quiet. *Syslog receiver* (UDP 5514, 1514 or 514) takes syslog from switches and firewalls and assigns it to the matching connection by IP or host name. Senders that match no saved connection are dropped
(a toast names the IP once), because UDP senders can be spoofed; Settings › Logs & audit › *Accept syslog from unknown senders too*
lets them in. The AI status report treats syslog lines as hints, not as proof. The list: palette *Log watch: alerts* or `w` in the log view; ⏎ jumps to the pattern in the host's log view, `x` hides it as noise. Failed sign-ins (SSH, Windows 4625) count as an error from 20 in 10 minutes; link-down messages keep the device's severity (Cisco `LINK-3` = error).
- **Folder scan** (palette *Folder scan*): the log view for every host in a folder at once, read-only and without prompts (6 at a time; servers over SSH, Windows over WinRM, switches via their shell). One line per host with critical/errors/warnings, new patterns and the top pattern, plus *Shared*: patterns that show up on several hosts. `c` copies the result as Markdown; the baseline for *What's new?* is saved per host. As a schedule (kind *Folder scan (logs)*) it runs e.g. every night; the result is in the schedule and under *Folder scan: last result*.
- **Security check (OSV)** (`s` in F6, palette *Security check*): reads the installed packages of a Linux server over the open session, read-only (Debian/Ubuntu, RHEL/Rocky/Alma, SUSE, Alpine; with `sudo -n` also running Docker/Podman containers), and compares them with the public [OSV](https://osv.dev) database. Only package names and versions leave your computer, never host names or terminal content. The result lists only what matters: per package the highest score, whether a fixed version exists, whether the CVE is on the CISA list of actively exploited vulnerabilities (KEV) and whether a running service with an open port uses it (`sshd :22`). Findings the distribution rates as minor are counted but not shown. ⏎ details, `u` inserts the update command for that package at the prompt (not run), `k` lets the AI explain the risk in plain words, `f` only fixable, `x`/`X` accept a finding for the host or the whole folder (comes back when a new CVE appears), `n` shows accepted ones, `c` copies as Markdown. No need to wait: press `Esc` while it runs and the check carries on in the background (including the first download of the offline database); a badge at the top shows the progress, and a message appears when it is done, a click on it shows the result. F6 shows a *Security* line with the last result. First use asks *online* (asks the OSV API, small) or *offline* (downloads the database per distribution once a day, e.g. 80 MB for Debian; nothing about your packages leaves the computer); Settings › *Security check (OSV)* changes it and sets a company mirror. Palette *Security check: all servers in folder* checks a whole folder (4 at a time, one line per host); as a schedule (kind *Security check (OSV)*) it runs e.g. weekly and only notifies when something new is high, critical or KEV.
- **Firmware advisories for switches and firewalls** (`s` in F6 on a network device, palette *Firmware advisories*): OSV does not know vendor firmware, so sshTermy asks the NVD (NIST) for all CVEs of the product (FortiOS, Cisco IOS/IOS XE/NX-OS/ASA, Junos, RouterOS, ArubaOS-Switch/CX, PAN-OS, Arista EOS, SonicOS, OPNsense, pfSense, Sophos, WatchGuard, EXOS, EdgeOS) and checks the version itself. Only the product name is sent, never the firmware version or the device. Shows score, actively exploited (CISA KEV), *fixed in* version and whether a CVE only affects certain models, plus the vendor's advisory page. The folder variant does not connect: it uses vendor and firmware as last read by F6. Which NVD product belongs to a command set is in its YAML (`advisory.cpe`), so you can fix or add it. Optional free NVD API key (Settings › *Security check*) makes it about ten times faster; results are cached for 24 h.
- **Patch round** (palette *Patch round*): installs updates across a folder in stages. You choose the folder, all updates or only the packages with vulnerabilities from the security check, reboot if needed or not, and the first host (test hosts are suggested first). After pressing `j` twice, the first host gets the updates alone; then the round pauses and `w` continues with the rest, one after the other. Before and after each host sshTermy compares running services, listening ports, failed units and new errors in the log; reboots happen one at a time and wait for the host to come back (new boot ID). Any finding pauses the round. `x` stops after the current host (never in the middle of an update), `c` copies the report. Needs root or sudo (without password, stored password, or asked once).
- **Hardening check** (`h` in F6, palette *Hardening check*): short read-only check of a Linux server: SSH (root login, password login, empty passwords, MaxAuthTries, X11), sudo NOPASSWD for everything, firewall on or off, ports open to all addresses that usually should not be (Redis, MongoDB, Docker API, Elasticsearch, databases, Telnet …), automatic security updates, other accounts with UID 0, accounts without password, TLS certificates on the host (Let's Encrypt, nginx, Apache) expired or expiring within 30 days, time sync. Traffic light red/yellow/notes with a suggestion for each point; sshTermy changes nothing. With `sudo -n` it sees more (sshd -T, sudoers, firewall rules). F6 shows a *Hardening* line; the palette checks a whole folder (4 at a time, one line per host, `c` copies as Markdown).
- **Find tunnels** (`u` in F6, palette *Find tunnels*): read-only search for tunnels a server keeps open: ssh -L/-R/-D/-w, autossh, sshuttle, cloudflared, ngrok, bore, frp, chisel, rathole, socat/ncat, Tailscale, ZeroTier, WireGuard, OpenVPN, the sshTermy anchor, `ssh -R` ports someone opened on this machine, and shells whose input and output hang on a network socket (reverse shell, `/dev/tcp`, `nc -e`). For each find: where it goes, who started it, since when, how it starts (systemd, cron, container, Windows service or task, by hand) and whether it comes back after a reboot. Traffic light: green = your own relay (fingerprint matches) or a tunnel from sshTermy (F4), yellow = confirmed, red = unknown or suspicious. `o` confirms with a reason (synced; a new target reports again), `x` switches off in three levels (stop, disable, quarantine: mask the service / rename the config) after showing the exact commands, `y` twice; `u` undoes it. A tunnel sshTermy is connected through right now cannot be switched off. `z` asks the AI for an assessment (redacted). Over a folder the palette shows a list and a map of who tunnels where. The tunnel watch (settings › logs, every 15 minutes, open tabs or all servers) reports new unknown tunnels as a toast and on the phone. Linux with sudo sees all processes; Windows over SSH or WinRM. The hardening check also reports SSH forwarding (AllowTcpForwarding, GatewayPorts, PermitTunnel).
- **Alerts from monitoring** (`m` in F6, palette *Alerts from monitoring*, sources under settings › logs): sshTermy reads open alerts from Alertmanager, Prometheus or Zabbix (6.4 and newer, API token) every 2 minutes and puts them on the matching connection: an *Alerts* line in F6 (servers and switches), ▲/◇ with the count next to the host in the manager, a section in the manager's detail column. A connection matches by alias, host name or resolved address against `instance`/`host`/`node` labels or the Zabbix host, its visible name and interface addresses; a short name (web1 ↔ web1.example.org) only counts when it is unique. New alerts from warning up show as a toast (click opens them) and, when you are away, on the desktop and phone. The list shows all alerts, the unmatched ones too; ⏎ details with labels, `v` connects (or switches to the open tab), `o` opens the alert in the web UI. Read-only: nothing is acknowledged or silenced. Tokens travel encrypted with the sync.
- **Connections view** (`o` in F6, palette *Connections*; idea from [rustnet](https://github.com/domcyrus/rustnet)): live, which program on the server talks to whom. All TCP and UDP connections every 2 seconds with process and PID, local address, remote, service, direction (← incoming, → outgoing), rates ↓/↑ per second and RTT per connection, and the container the process runs in (Docker, Podman, Kubernetes, LXC). Remotes that are a connection in the manager show its name in the accent color (`o` connects to them), the others the reverse-DNS name (`d` turns names off). `/` filters like rustnet: text or `process:` `port:` `dst:` `src:` `state:` `container:` `service:` `dir:` and `/regex/`, a leading `-` negates. `a` groups by program (←/→ fold), `s` sorts by rate, program, remote, state, port or age. Closed connections stay grey for 30 seconds with a countdown, `t` shows all from the last 5 minutes. Unencrypted protocols (Telnet, FTP, HTTP, POP3/IMAP without TLS, LDAP, Redis, MQTT, VNC, Docker API …) are marked ▲. `g` **health**, only from what the system counts anyway: hanging connection attempts (SYN-SENT), full LISTEN queues, programs that don't close connections (CLOSE-WAIT), TIME-WAIT pile-ups, retransmissions per connection and overall, resets, failed attempts, dropped connections and UDP packets, errors and drops per network card over the last minute; ⏎ inserts a read-only check command. `m` **capture for Wireshark**: tcpdump on the server for 10, 30 or 60 seconds, filtered to the selected connection (your own SSH connection stays out); the pcap file comes back over the session into Downloads, nothing is left on the server, a click on the toast opens it. `p` pauses, `c` copies the list and findings as Markdown. Linux via `ss` and `/proc` (all processes with passwordless sudo), BSD/macOS via `lsof`, Windows servers via PowerShell (WinRM or SSH), your own machine in a local shell tab (palette; the capture is only inserted there because it needs root). Nothing is installed on the server. If rustnet is installed there, `R` starts it in the terminal.
- **TLS certificate check** (palette *Check TLS certificate*, or `n` in F6): looks at the certificate of a web interface from the outside (switch GUI, iLO/iDRAC, Proxmox, your own web server): issuer, names, validity, days left and whether the chain is trusted. Self-signed devices still show their expiry date. If the port is not reachable from here but a tab to the host is open, the check goes through that SSH connection. *TLS certificates: all hosts in folder* checks ports 443, 8443, 8006 and 9443 of every host, sorts expired and soon-to-expire (under 30 days) to the top and warns with a toast
- **Trusted host keys** (palette *Trusted host keys*): every saved server key (known_hosts) with the connection's name, type and fingerprint; type to filter, ⏎ shows details, Del removes one entry after a confirmation, e.g. after a server was reinstalled
- **Network helpers** (`n` in F6 or the palette): *Port check* (which TCP ports of a host answer: open, closed, no answer; without ports the usual SSH, Telnet, HTTP(S), RDP, WinRM, Proxmox), *Subnet calculator* (`10.0.20.17/23` or `… 255.255.254.0`: network, mask, wildcard, broadcast, first/last address, count; IPv6 too) and *Cron preview* (paste a crontab line, see the next ten runs)
- **Color scheme per connection or folder** (palette *Color scheme for this connection/folder*, or the tab's right-click menu): while such a tab is in front, the whole window uses that scheme, e.g. production always in red; the manager and other tabs keep the normal one. A connection's own scheme beats its folder's, subfolders inherit
- **Login per folder** (`e` on a folder in the manager → *Login for everything inside*): set user and password, key file or agent once on a folder; every connection inside it and in subfolders uses it unless it defines its own. An empty user takes the folder's; the login applies with method *folder* (new connections in such a folder start with it) and to connections without their own password, key file, keychain entry or password manager. Agent and Kerberos on the connection stay. The nearest folder upwards wins, user and login separately. It is stored only on the folder (encrypted, goes with sync, never into a team package); a change there applies to all at once. Telnet, console and WinRM take user and password. The manager's right column shows *from folder …*
- **Key inventory** (`a` in F6, palette *Key inventory*): which public SSH keys are in which `authorized_keys`, on one host or a whole folder (all users with `sudo -n`, otherwise your own). One entry per key with name/comment, type and the hosts and users it is on; outdated keys (DSA, RSA under 2048 bits) come first, keys of this computer are marked. Type a name or host to search. ⏎ shows where a key is, `d` removes it from all those hosts: confirm with `j` twice, then each host separately (`n` skips it); each file is copied to `<file>.sshtermy-<time>` first and keeps its owner and permissions. The key sshTermy itself uses to sign in to a host is never removed there.
- **Inventory & changes** (`i` in F6, palette *Inventory & changes*): packages, users, sudo/wheel admins, cron jobs, listening ports, enabled services and kernel of a Linux server, read-only, for one host or a whole folder. Every run is compared with the previous one: new admin, new port, new cron job, new kernel show up at the top, package version bumps only as a count. History of the last 30 changes per host, `c` copies as Markdown, `e` saves CSV (for audits). Stored encrypted on this machine only.
- **Machine profile ("what does this machine do?")** (`p` in F6, `p` in the manager, palette *Machine profile*): read-only inventory that writes a profile like an admin would: purpose in one sentence (rules, optionally the own AI from redacted excerpts, always marked "unconfirmed"), IP/platform/OS with support end, uptime, management (NinjaOne, AD, SSH), services and ports grouped by product, cron/scheduled tasks, dependencies (DNS, NTP, AD, mail relay, mounts, connections), risks (support ended, RAM, disk, restart loops, old containers, plaintext credentials: only file and kind, never the value) and open points. `o` confirms open points (stored at the connection and synced), `z` asks the AI again, `e` saves Markdown, HTML and printer-friendly PDF. Each run shows the changes since the last profile. On a folder: overview of all machines and "who depends on whom". Linux via SSH, Windows via WinRM or SSH, switches from the saved config. Deeper: with root rights via sudo when that works without a password or one is stored (`s` asks once, kept in memory only); dependencies from config files (nginx/Apache proxies, database hosts from .env/Compose/appsettings, fstab, /etc/hosts, cron targets; host and port only); "who uses the machine" from incoming connections, collected over 30 days; names instead of IPs and a dependency map on folders (Mermaid in the Markdown export); software versions with support end; largest folders, databases, Docker volumes and detected backups with their last run; containers with networks, volumes, health check, restart policy and image age; GPU, RAID/SMART, network cards, BIOS and serial number; on Windows IIS sites with app pools, SQL Server databases, service accounts and task targets. `t` starts the AI deep analysis: the AI suggests read-only commands (checked like in plan mode, nothing that changes anything, no sudo, nothing secret) and then explains the data flow. The manager's right column shows the purpose right under the name and is grouped into connection, load, system, services, dependencies and risks.
- **History curves and "disk full in ~N days"** (F6): every quiet query (also background monitoring) keeps a data point (at most one per 10 minutes, 8 days). F6 shows small curves for CPU, RAM and every disk over 24 hours, `w` switches to 7 days. If a disk grows steadily, a linear estimate says "full in ~N days"; under 14 days you get one warning.
- **Config backup for switches**: `b` saves the running configuration (`show running-config`; Junos `show configuration | display set`, RouterOS `/export`, FortiOS `show full-configuration`, UniFi `cat /tmp/system.cfg`) encrypted on your computer, `d` shows the diff to the previous state, unchanged states are not stored twice.
  Nightly runs go through a schedule (`z`, type “Config backup”) for a whole folder. **Switch config rules**
  (palette → Settings): `+^ntp server` must appear, `-telnet-server` must not; every backup is checked,
  violations show in the F6 panel, as a toast and in the schedule result
- **Find device**: type a MAC (any notation) or IP into the palette, sshTermy asks all switches for their MAC,
  ARP and LLDP tables and shows the switch, port and VLAN the device is plugged into. Uplinks are recognized
  by their LLDP neighbors and listed last
- **Several networks**: if your switches sit in different folders (one per customer or site), find device and
  topology first ask which folder to query, or all of them; the last choice is preselected
- **Network topology** (palette “topo”): the LLDP/CDP neighbors of all switches become a picture with boxes and lines (who is connected to
  which port of whom, APs and phones listed dimmed inside the switch box, ring links below; a plain tree if it does not fit), plus a Mermaid diagram in Downloads for docs, wiki or GitHub. **Click a switch** in the picture for a menu (connect, edit), double-click connects; every box shows the online dot
- **Broadcast** (m in the manager): one command or runbook runs in parallel on a group (e.g. all Aruba switches),
  every host gets its own tile (framed green when done, red on failure, pulsing while running; `z` enlarges one). The danger rules apply here too: red needs ⏎ twice.
  Steps that change something first run on one host as a trial run, then on the rest; after 3 failed hosts no further host starts (`p` turns the trial run off).
  Servers get every step via exec (with exit code), network devices get the commands typed into their shell (“-- MORE --” is paged automatically).
- **Schedules** (z in the manager): a broadcast or runbook runs at a set time on a folder or single connections,
  daily, Mon–Fri, on weekends or on one weekday, e.g. “3:00 Mon–Fri `show running-config` on all switches”.
  Runs while sshTermy is open (also when locked), missed read-only runs are caught up within 12 hours; steps that change something only within 10 minutes (a 3:00 maintenance never runs at noon).
  New hosts that appear in the target folder later (e.g. from a team folder) only join after `Ctrl+A` in the list, and a runbook that came changed from a team folder waits until you have started it once in the broadcast.
  Unattended there are no questions: unknown host keys and missing passwords make that host fail,
  dangerous steps and runbooks with variables cannot be scheduled at all. The result per host is in the list
  (⏎), plus a toast or desktop notification. Schedules travel with the sync but run only on one computer
  (“Runs on” in the form, default: the computer that created it), so two computers never start the same run
- **Run history for schedules**: every run of a schedule is kept with start, duration, result (ok/failed per host) and output, for the AI check with the AI's verdict (the last 30 runs per schedule, on this computer only). `Ctrl+L` in the schedule list shows the runs of a schedule, palette *What happened last night?* lists all runs of the last 24 hours, the overview (Alt+B) shows them under *Recent*.
- **AI check as a schedule** (kind *AI check (read-only)*): a check task in your own words, e.g. “is nginx running, is a disk above 90 %, are there new errors in the journal?”, for all Linux/Unix servers of a folder. When you save, the AI suggests up to five commands once that only read (anything not surely read-only or that prints secrets like `/etc/shadow` is dropped); only after you confirm them do exactly these run on every server on each run, then the AI judges per host: fine or finding. The result with the commands is in the schedule, findings come as a notification (and to the phone, if set up).
- **Runbooks with variables:** `{{vlan}}` or `{{vlan=20}}` in a step is asked before the run, `{{host}}`, `{{alias}}`,
  `{{user}}`, `{{port}}` are filled in per host. In the broadcast `e` loads a runbook for editing, `Ctrl+R` saves,
  `Ctrl+D` deletes. Before the run `k` lets the AI check the steps against each host's system profile and suggest
  equivalents (`a` applies them). Whether something is dangerous is still decided by the fixed rules.
- **Danger check:** every connection counts as a production system, so sshTermy asks before risky
  commands run (`rm -rf`, `reboot`, on switches `reload`, `erase`, `write erase`, `delete`, `no vlan` …). Only `y` or holding ⏎
  runs them (a bar fills up, a short ⏎ is not enough), Esc leaves the line in place. The agent asks before every change
  there too. Only the switch “Protection” in the connection form turns this off, one connection at a time (for test and
  lab systems; the header then shows “Protection off”). “prod”/“live” in folder, tag or alias still shows the red ▲ PRODUCTION badge.
- **Export recordings:** palette “Start recording” records the tab as an asciinema recording (with colors and
  vim/htop). It is stored **encrypted** in the data folder (screen contents can include secrets) and plays right
  inside sshTermy; `x` in the player exports it as a `.cast` file for `asciinema play`. Session logs (`l`, then `x`) export as Markdown, text or a rebuilt
  recording; “Export terminal history as text” saves the scrollback. Exports go to your Downloads folder.
- **Recording player** (palette *Play recording*, or “Play it here” in the log export): plays `.cast` files (asciicast v2 and v3) in sshTermy itself: Space pause, ←/→ 5 s (⇧ 30 s), ↑/↓ speed 0.25× to 16×, `1`…`9` jump to 10…90 %, `/` searches text that was on screen at some point and stops there (`n` next match), `m` next marker, `.` single step, `i` shortens long pauses to 2 s, `x` exports as `.cast` (unencrypted, Downloads folder). Nothing is sent to a server.
- **Network scan** (f in the manager): search a subnet for SSH devices (only port and SSH banner, no login),
  recognize switches and routers by their banner and create the hits as connections with one key press. Connections you already saved (same IP, same host name, or a name that points to that IP) are skipped, so nothing shows up twice.
  With *Windows* on (default) it also finds Windows servers without SSH: WinRM (5985/5986) and Remote Desktop (3389) are checked without a login. Machines with WinRM are created as PowerShell connections (own *Windows user*, e.g. `CORP\admin`; the password is asked when connecting); machines with only Remote Desktop are listed but not created.
- **Tunnel manager**: `-L`, `-R`, `-D` (SOCKS5) and one-click web services with a local URL; saved per connection, one click turns them on/off, optionally start with the connection; works through jump hosts
- **localhost link → tunnel**: a program on the server prints `http://localhost:3000` (dev server, Jupyter, Grafana): Ctrl+click opens the page here through a quick tunnel (same port locally if free, otherwise a free one; right-click offers “open through a tunnel” or without). Quick tunnels show in the tunnel panel (F4) and end with the connection. `l` in F4 lists the services listening on the server (`ss -ltn`, read-only, with the program where visible); ⏎ opens one the same way.
- **Relay for servers behind NAT/firewall**: the server itself connects out to a relay (`sshtermy anker`), sshTermy reaches its sshd through it without an open port. SSH runs end to end, files and tunnels work as usual. sshTermy brings its own relay (`sshtermy relay`, also `sshtermy vermittler`); Speech on DGX Spark can serve as a relay too ([guide, German](docs/vermittler.md))
- **Share a session live** (palette “share”): a short dialog, no setup. In the same network sshTermy shares directly without a relay; otherwise through your own relay or a public one (`sshtermy relay start --offen`). The viewer gets a short code like `7-taube-kompass-ofen` (or a link/QR code; `m` in the invitation opens a ready-made email in your mail app) and types it into their palette. **No sshTermy needed in a browser** (phones too): the browser link `https://…/zusehen/#7-taube-kompass-ofen` or the QR code opens a page served by the host itself in the LAN (otherwise by the relay); sign-in and decryption run in the browser with the same code, knocking and check words (in the LAN the browser warns once about the self-signed certificate; can be turned off in the dialog with *Also watch in a browser*). The code is spent after one guess (PAKE plus ML-KEM-768, quantum-safe: the relay never learns the key; every screen frame is numbered and signed, both sides need sshTermy from December 2026), the viewer knocks and you let them in after comparing three check words. While sharing, the tab shows a red dot and “● LIVE · 1 viewer · 28 min”; sharing ends by itself (15 min … 4 h), viewers only see from now on, password prompts pause the stream, and the session log records who watched; a click on the LIVE chip manages viewers. Viewers only watch; typing only on request (“raise hand”), Enter on production connections needs your OK. No relay yet? The relay assistant installs one on a server of yours over SSH (and removes it again); pairing codes come straight from sshTermy
- **AI copilot** for any OpenAI-compatible endpoint (`/v1/chat/completions`: OpenAI, vLLM, SGLang, Ollama, LiteLLM, LocalAI)
  - **Command palette** (Ctrl+Space): one input field for everything; text becomes a goal or a question; without text only frequent actions, connections and one folder per area (AI, session, search & logs, tabs & view, network, team …), typing finds everything directly; right-click in the manager opens a menu for the connection or folder
  - **Finding things in the menus**: the palette search forgives typos (`farbshema`), ä/ae and word order, knows every entry in English and German plus everyday words (`dark mode`, `font`, `upload`, `port forwarding`) and the help sentence, and sorts matches by quality. Each match shows where it lives (*Settings › Look*), → jumps there. **Frequent** learns from what you start through the palette (counted on this computer only), `*` or right-click pins an entry to the top. **Here** shows the actions of the current screen first (file view, selected connection or folder in the manager). Typing a key (`alt+e`, `f6`, `ctrl t`) shows what it does and which Alt keys are still free. Nothing found? *Did you mean …* offers the closest entries, and Tab asks the AI “where do I find …?” (it only gets the list of menu entries, no session data). The third time you start something through the menu that has a key, a tip shows the key once (at most one tip a day; search “tips” to turn them off). Entries that came with an update carry a green **NEW** for 14 days (also in F1); Help › *New since the last update* lists them. Settings that differ from the default get a yellow dot, `!` lists only those, Del resets one. In F1, ↑↓ chooses a line, ⏎ runs it, Ctrl+Space shows it in the palette, and pressing a key combination (e.g. Alt+E) shows what it does
  - **Ghost text** while typing (Tab accepts): first from your history (this tab, then the commands that already ran on this connection), instantly and without AI; the AI is asked only when the history has nothing (palette “Ghost text from history first”)
  - **Follow-up commands** after every Enter (Alt+1…4 inserts)
  - **Goal mode / agent** (F2): set a goal, the AI suggests exactly one command at a time with a reason, you confirm. Text in the panel (goal, steps, output, error messages) can be selected with the mouse and is copied right away.
    Multi-line content (config sections, scripts) comes as a file that sshTermy creates via SFTP in `~/.sshtermy-agent/<run>/`
    after ⏎, never as a heredoc in the command; config files are backed up and extended, not replaced
    (`docker cp` into a container counts as dangerous). If the model's answer is unusable, sshTermy asks once more and names the problem (broken JSON, a cut-off answer gets more room and a request for a shorter version); backslashes from sed/grep patterns in scripts are read as intended.
    Commands that would leave the shell at the continuation prompt `>` (unclosed quote, heredoc, `|` at the end, `if` without `fi`)
    are sent back to the model instead of being run. If a command sent by sshTermy (goal, agent, plan, ask AI, companion,
    favorites, multi-window task) still gets stuck at `>`, sshTermy cancels it with Ctrl+C, reports it as a failed step, and only
    then sends the next command.
    In daily use: `?` gives the AI an instruction in the middle of a goal (“use docker compose, not docker-compose”), ⇧S skips a
    step with a reason. If a command waits for input (`[Y/n]`, `less`/`(END)`, `--More--` on a switch, “Press any key”), the panel
    shows buttons for it (j / n / q / Space / Ctrl+C); the agent pauses there. Before a step changes files (`sed -i`, `tee`, `>`,
    `cp`/`mv` onto a file, `rm`), sshTermy backs them up via SFTP; at the end `u` restores everything in one command (new files are
    removed). `f` starts a follow-up goal that knows the steps before. Commands you type yourself during a goal reach the AI as
    steps with their output. If the connection drops, the goal pauses; after reconnecting ⏎ continues and the AI checks the state
    first. Every goal lands in the **goal history** of the connection (only on this computer): ↑↓ in the goal field, ⏎ runs it
    again, Ctrl+D removes it. The tab shows the goal's state (◎ running, yellow = waiting for you, green = reached) and the
    number of steps; if a goal is waiting for you in a hidden tab, a notification pops up, with sshTermy in the background a
    desktop notification.
  - **See the changes** (`d` after a goal or agent run): every file a step changed as a diff (before → now) with +/− per file, new and deleted files marked; files readable only with sudo are read with `sudo -n cat`. `u` then restores everything.
  - **Cross-check** (on by default): when the AI reports “goal reached”, a second, independent AI request checks (a fallback provider if set up, otherwise the same model with a fresh look). It may suggest up to three read-only check commands that sshTermy runs invisibly in a separate SSH channel (anything not surely read-only is dropped), then judges: *confirmed* or *doubts* with a finding, below “Goal reached”; doubts also come as a notice. `g` checks by hand (again); turn it off in the palette (“cross-check”).
  - **Agent mode** (F2, Tab picks the mode): the agent works on its own until the goal is reached. It runs commands,
    sees their output and exit code, writes scripts via SFTP to `~/.sshtermy-agent/<run>/` and runs them (dry run first).
    Levels: *Careful* (default; only read-only commands run on their own), *Normal* (everything except danger, sudo and inline code such as `python -c`, `bash -c`, `eval`; signed in as root or on Windows every change asks, because there is no sudo to stop at),
    *Full* (sudo too). Dangerous commands, including every line of a script, always wait for you; on production hosts
    and network devices every change asks. Limits: 50 steps (⏎ allows 50 more, at most 500), 15 minutes, 3 failures in a row. Esc or typing in the
    terminal pauses it, `?` gives it an instruction. At the end: the full summary (scroll with PgUp/PgDn or the mouse wheel,
    `c` copies it, `l` opens it in full), changed files, `s` saves the run as a runbook
    including its scripts, `r` deletes the scripts on the host. Every step is marked "Agent" in the session log.
    **Always allow**: when the agent stops at a command, `a` remembers a pattern for this connection, e.g. `systemctl status *` (`*` = any text); matching commands then run without asking, at every level. Chains, redirections and inline code (`;` `&&` `|` `>` `$(`, `python -c`) never match a pattern; dangerous commands, commands that read secrets, network devices and an approved plan still take precedence. Palette *Always allowed commands (agent)* lists the patterns, ⏎ deletes one. Synced with the connection, never taken from a team folder.
  - **Plan mode** (F2, Tab until "Plan first"): the AI first looks around with read-only commands only, then writes a
    complete plan (steps, scripts, risks, checks). Remove steps (Space), change them (`e`), have it re-planned (`?`),
    pick how it runs (Tab: step by step or agent level) and approve with ⏎. The agent then sticks to the approved plan:
    a changing command or file that is not in the plan pauses it. Ctrl+S saves the plan as a runbook.
  - **AI companion** (Alt+K picks the level, Alt+J opens its sidebar): the AI reads along and speaks up on its own.
    Fixed rules decide *when*, the AI only decides *what* to say (and may stay quiet). It speaks in the suggestion line above the keys (its remark first, then as many “Next” suggestions as fit whole;
    a long remark ends in “… Alt+J”), otherwise that line only shows its level on the right. *Quiet*: a remark
    only when a command fails, a typed line is risky before you press ⏎ (`chmod 777`, `rm -rf`, `ufw disable` …; Alt+1
    replaces the line with the safer variant) or the same command repeats. *Chatty*: a comment on every command
    (bundled, at most every 20 s, replaces the follow-up commands). *Coach*: also spots what you are working towards
    (“set up HTTPS for shop.example.de”) and offers to hand the rest to plan mode (`p`) or the agent “Careful” (`g`); when
    you close the tab it shows a recap, saves facts to the system profile and the session as a runbook.
    Limits: requests per hour and an estimated daily token budget. Nothing is sent during password prompts, in full-screen
    programs (vim, less, top), for private commands (leading space) or while goal/agent/plan runs; tag `begleiter-aus`
    (`companion-off`) turns it off per connection. *Companion only with your own AI* restricts it to your own endpoints,
    *Filters off with your own AI* skips secret removal, but only while every request goes to your own AI.
  - **Task across several windows** (Alt+V): link the open tabs and panes that belong to one job (web server, database,
    switch …) into a *task*. Windows get fixed numbers (tab bar, pane title, colored badge). The AI then sees all of them
    at once; per window you choose what it sees (profile only, + commands, + output; tag `ki-aus` hides a window).
    Ask a question and the answer names the window for every step (1…9 types a step into its window); `z` turns it into
    a *route* that guides you window by window and carries values over (`{{web02-ip}}` read in window 2, used in
    window 3); `p` shows the *plan in lanes*, one column per window, with undo steps; Tab lets the agent run read-only
    commands on its own, every change is only typed ahead. Before anything is typed sshTermy checks the target window:
    same host key, prompt shows the expected host, prompt free, command fits the system, otherwise it stops and inserts
    nothing. Danger needs ⏎ in the task and ⏎ in the window. The companion connects failures across windows (“cause
    probably in window 3”), and `r` writes a recap with a timeline of all windows, undo commands and open points
    (change log as Markdown, or a runbook).
  - **Your own AI servers** (settings › AI): register hosts such as `llm.example.com` that run outside your network
    (reached via API); they count like local endpoints for “own AI only” and the companion's filter switch.
    Goal, agent and plan mode show their progress as a timeline: done steps with ✓ and duration plus the last output
    line, the running step with a moving bar, planned steps as ○.
  - **Runbooks**: save goals with the commands that ran (Ctrl+S) and reuse them; the agent uses them as a template
  - **Endpoint test and model selection** in the AI settings (Ctrl+T tests, Ctrl+L lists the models from `/v1/models`)
  - **Ask AI** (F3) with terminal context, commands from the answer shown as highlighted cards: insert (⏎/1…9), run (a), copy (c), collapsible explanation (z); if a card command fails, the card shows the error and a corrected command (from the companion or asked for separately), u puts it into the card, the same mistake in other cards is fixed too and the correction is remembered for the device; the AI knows today's date and writes dates/times in commands in the program's format (ISO, not "10.11."); Esc or Ctrl+C stops a running answer, n asks a new question, f a follow-up that keeps the conversation
  - **AI commands checked on the host first** (idea from [lxask](https://github.com/arxhr007/lxask), MIT): before a card command is inserted or run, sshTermy asks the real host, invisibly over the open session, whether the program exists (`command -v`) and whether every option and subcommand is in its man page or `--help`. It also catches macOS/BSD forms on Linux (`top -l`, `pbcopy`, `sed -i ''`), the wrong distro's package manager, unclosed quotes and anything the question rules out (“without lsof”, “ohne sudo”); paths, file extensions, ports and durations named in the question must appear in the command, and a delete is flagged when you only asked to look. Known slips are repaired right away (`grep` on a folder gets `-r`, `ps … | head -n 1` keeps the data line, `rpm -qa` becomes `dpkg -l` on Debian). What is still open shows on the card as *unconfirmed* with the reason, and the AI gets one more try with those notes. Network devices and Windows are skipped; turn it off in Settings › AI › *Check AI commands beforehand*
  - **Sentence → command** (Ctrl+G): type what you want at the prompt in plain words (“show the 5 largest files here”) and press Ctrl+G; the line is replaced by a checked command, nothing runs
  - **Explain a command without AI** (Alt+H, `e` on a card): explains the typed line (or the last command) part by part from the host's own man page or `--help`, works offline and with no AI at all
  - **Fits the AI you have**: with no AI set up, every AI feature is hidden and the checks, repairs and explanations above still work. A **small offline AI** can be downloaded with one button (Settings › AI › *Download small offline AI*, about 1 GB: the lxask model, 1.5B, run by [llama.cpp](https://github.com/ggml-org/llama.cpp) `llama-server` on Windows, macOS and Linux, every file is checked against its SHA-256, nothing downloads without a checksum). It only starts when no other AI answers, listens on 127.0.0.1 only with an access key per start and stops after 30 idle minutes. It is good for single commands (Ask AI, Ctrl+G); goal, agent and plan mode, the companion, ghost text from the AI and other demanding features stay hidden until a larger AI is connected. The badge in the header shows *◆ no AI* or *◆ offline AI*
  - **System profile per connection**: sshTermy detects system, version and command set (Linux with package manager and
    init system, macOS, Windows, ArubaOS-Switch/ProCurve, ArubaOS-CX, Cisco IOS, Junos, RouterOS, Comware, UniFi switches …) from the
    SSH banner, an invisible query (servers only) and the terminal it reads along (network devices, no exec).
    The profile goes into every AI prompt; commands the device rejects with “% Invalid input” are remembered and the
    AI stops suggesting them. Editable in the manager (system, command set, AI notes). In the palette,
    “Rewrite for this system” rewrites a command into the matching dialect.
  - **Command sets per vendor**: what sshTermy types on a device (paging off, version, CPU/RAM, ports, VLANs, config, logs,
    syslog setup), how it reads the output and what it tells the AI lives in one YAML file per vendor, with variants for
    older or newer firmware. 48 built in: switches (Cisco, Arista, Aruba, HPE Comware, Huawei, Dell, Extreme, Ruckus,
    Allied Telesis, Netgear, Zyxel, TP-Link, Lancom …), firewalls (FortiGate, Palo Alto, Sophos, Check Point, SonicWall,
    WatchGuard, Cisco ASA, pfSense, OPNsense, VyOS, EdgeOS), WLAN controllers (Aruba, Cisco WLC) and appliances
    (Proxmox, ESXi, Synology, QNAP, TrueNAS, iLO, iDRAC). Palette › Settings › Network devices › *Command sets*: `n` new set based on a
    built-in one, `e`/`o` edit in the form or the file, `t` test on the open device, `k` AI draft from the terminal,
    `l` take over the commands you corrected on a device, `x`/`i` export/import; sets used by shared connections travel
    with the team share, your own sets also with the sync (taken over on the other computer with `f`). Safety: own sets only type read commands, can only add danger rules (never weaken the built-in
    ones), only detect a device when no built-in set matches, syslog steps are shown and danger-checked every time,
    and team sets stay inactive until you approve them (and again after every change, with a diff).
  - **Explain errors**: when a command fails, the suggestion line offers “Why? & Fix” (Alt+0). The AI gets the
    command, exit code and output and answers with the cause and commands you can insert
  - **Log diagnosis**: palette “AI: analyze log/output” (or select text first): the AI reads the selection or the last
    400 lines (journalctl, `show logging`, dmesg …) and answers with the situation, what stands out with timestamps,
    the likely cause and read-only commands to check, as cards
- **Session log** (manager: `l`): every session is recorded locally and encrypted (commands, output,
  failures), searchable, with an AI summary of one session (`z`) or of all matches (`Z`, e.g. search for a host:
  “What did I do on host X?”) and Markdown export (`x`). A day or host shows an activity calendar (one square per day,
  brighter = more commands, click jumps to that day) and the time of day you worked. **Change report** (`b`): the AI writes, for a day, a host or
  one session, what was changed on which host (with commands, failures, open items), ready for a ticket or docs; it
  lands in the clipboard right away and as a Markdown file in Downloads
- **Sync between computers**: connections, tunnels, runbooks and settings end-to-end encrypted via a cloud folder
  (OneDrive, Dropbox, iCloud, Syncthing) or directly via your NAS (Synology, QNAP, Nextcloud, any WebDAV server)
- **Import** of existing connections from `~/.ssh/config`, PuTTY (registry or `.reg` export), MobaXterm
  (`MobaXterm.ini`, `.mxtsessions`), Ansible inventories (INI or YAML) and CSV (also the NetBox device export), with jump hosts and folders, one key press (i in the manager). `e` there exports all connections as CSV (without passwords)
- **Servers live from inventories**: Proxmox VE (VMs, containers, nodes), NetBox (devices and VMs), Hetzner Cloud and
  AWS EC2 via their APIs, read-only (`l` in the import window or palette › Connections & data). Each sync shows what is new,
  changed or gone; automatic mode checks at start and every 6 hours or adds new servers straight away. Never deletes without asking
- **Full backup / move to a new computer** (palette › Connections & data or `sshtermy backup`): the whole data folder
  (connections, keys, logs, switch backups, known_hosts, settings) as one file encrypted with the master password
  (Argon2id + AES-256-GCM). Restoring replaces everything after a confirmation and a restart; the previous state stays
  next to it as `….vorher-<date>`
- **26 themes** with live preview (a in the manager): dark ones like Night, Polar night, Deep sea, Graphite, Vampire, Cherry blossom, Sunset, Neon, Ink, Forest, Chalk, Lagoon, Solar, Campfire, Amber and Matrix, light ones like Light, Paper, Frost, Sand, Dawn and Mint, plus high contrast and color-blind (dark and light), **custom colors** and consistent menu icons (text tags or Nerd Font) and **freely assignable keyboard shortcuts** (b in the manager)
- **English and German**: switch the language in the palette (“Language”/“Sprache”) or in the About dialog (F12 → `l`);
  the choice is saved and synced. On first start sshTermy follows the system language
- **Window style** (palette “Window style”): dialogs, palette and pickers cast a shadow and the background dims a
  little, and the header and logo carry a soft color gradient; optionally with round corners, or flat as before (no shadows, no gradients)
- **Colored frame per tab**: every terminal, alone or as a pane of the split view, gets a frame in its connection's color, and its name in the tab bar and pane title shows in the same color. Pick the color per connection in the form (“Color”); automatic means prod red, test green, lab blue, otherwise each open tab its own color, never red, so red always means production. Palette › Settings › “Colored frame around each tab” turns it off
- **Active window at a glance**: the active tab in the top bar and the title of the active pane are filled in the tab color, bold and marked with ▶, its frame is thick; all others stay muted on their own surface. Readable in all 26 themes and without color (▶, bold, thick frame)
- **Readable in every theme**: output from server programs that don't know the theme (e.g. Claude Code, bat or delta in dark mode on a light theme) is lifted to at least 4.5:1 contrast (7:1 in high contrast), ANSI colors use a palette matching light or dark, dimmed text is computed by sshTermy itself. Selections are drawn in the theme's accent color instead of just inverted. Box, block and Braille characters (pictures, graphs) keep their colors. A test checks every cell of every screen in all 26 themes
- **Accessible mode** (Settings › Appearance): no animations, shapes instead of color only (× for “unreachable”);
  together with the **color-blind themes** (blue/yellow/orange instead of green/red, Okabe-Ito colors)
- **Lively interface** (palette “Motion”: full, subtle, off): a spinner in the tab while connecting, tabs flash green
  on success and red on errors, a pulsing dot shows new output in hidden tabs, hovering a tab shows a card with target,
  duration and latency history. In the manager the online dots “breathe”, an outage blinks and is reported (checked are
  the connections visible in the manager, a folder is checked as soon as you expand it; settings “Online dot”: off,
  visible, all), and the details show the reachability history and CPU/RAM/disk bars for connected servers. While connecting, a card shows
  the steps (connection, host key, login, shell) with timings and a progress bar with a light sweep, then the shell
  fades in from the top. Text you type while it connects is not lost: the card shows it, and it lands at the prompt
  as soon as the shell is ready (⏎ is never sent ahead, Esc cancels). The AI answer shimmers “thinking …” and types out smoothly, panels fade in. In the command
  palette the matched letters light up, rows fade in one after another; the selection bar follows the arrow keys instantly. The header shows
  the latency as a small curve (red and “▲ sluggish” on a bad line). In split view the divider next to the active pane
  lights up, and a frame glides along when you switch panes or zoom (Alt+Z). Redraws only happen while
  something moves; accessible mode turns it all off
- **MCP server** (`sshtermy mcp`, protocol 2026-07-28, older clients keep working): Claude and other AI clients can list your connections and run read-only commands, anything else only after you confirm in sshTermy; with confirmation they can also open tabs, type into a tab and wait for it
- **Audit log** (Settings › Logs & audit): who did what and when, on which host: connections, commands (also from the
  agent mode and broadcast), file transfers, config backups, changed connections, master password, full backups and
  AI requests (host/model only). Each line is chained and signed with a key from the store, so changes, deleted or
  reordered lines are detected. “Verify and save audit log” writes the check result and a readable copy to Downloads.
  Commands with a leading space appear only as “(privat)”
- **Keeps running after errors:** an error in one part (AI answer, device output, file view) is caught instead of
  ending sshTermy with all connections; **self-check** with `sshtermy doctor` or palette › Help › Troubleshooting.
- **Debug log for bug reports** (Settings or `sshtermy --debug`): connection attempts, drops, updates, AI requests and
  sync as events, never passwords or screen content. Help › “Save cleaned debug log” writes a copy without hosts, IPs and
  user names to Downloads, ready to attach to a GitHub issue. Very slow frames (over 50 ms) are logged there too
- **Adaptive frame rate**: when a server floods output (`cat` on a big file), sshTermy draws only as often as a frame
  allows instead of for every chunk; keys and mouse always draw at once. Unchanged terminal content is not rebuilt for
  every frame. Palette “Performance display” rates the draw time in words (smooth/good/a bit slow/choppy), shows a bar per
  frame, frames per second (1 at rest is normal: it only draws on change), the possible frame rate and the output rate;
  in the terminal it sits left of the F6 sidebar
- **Versioning and auto-update** from GitHub Releases (signed). Before the swap the new program file is started once and must report the announced version; if it then fails to start cleanly twice, sshTermy restores the previous version by itself **Update channel** (Settings › Security › “Offer updates”): “immediately” shows every new version, “stable” only versions that have been published for a day or a week. `sshtermy -update` always takes the newest.
- **Two sshTermy at once** (second window, second start): each one notices when the other has saved and reloads connections and settings instead of overwriting them. If saving fails (disk full, read-only folder), a message appears

The AI interaction concept (suggestions, goal mode, fixed danger rules) comes from the remote access assistant of
[speech-on-dgx-spark](https://github.com/db9979/speech-on-dgx-spark); the technology was rebuilt from scratch in Go.

---

## Installation

📖 Guide with animations: **https://db9979.github.io/sshtermy/**

**Package managers** (they also take care of updates):

```
winget install db9979.sshTermy                                   # Windows (once approved in the winget catalog)
brew tap db9979/sshtermy https://github.com/db9979/sshtermy      # macOS and Linux
brew install --cask sshtermy                                     # macOS: the app (sshTermy.app + command)
brew install sshtermy                                            # or just the command (macOS, Linux)
echo "deb [trusted=yes] https://db9979.github.io/sshtermy/apt ./" | sudo tee /etc/apt/sources.list.d/sshtermy.list
sudo apt update && sudo apt install sshtermy                     # Debian, Ubuntu, Raspberry Pi OS (amd64, arm64, armhf, riscv64)
```

Installed via the Homebrew formula or apt, sshTermy does not replace itself but shows the update command instead;
the Mac app (cask) updates itself.

Or download the matching file from the [Releases](https://github.com/db9979/sshtermy/releases/latest):

| System | File |
|---|---|
| Windows 11 ARM64 (Surface Pro X/11, Snapdragon X) | `sshtermy_windows_arm64.exe` |
| Windows x86 32 bit | `sshtermy_windows_386.exe` |
| Windows x64 | `sshtermy_windows_amd64.exe` |
| macOS app (Apple Silicon + Intel) | `sshtermy_macos_app.zip` (unzip, drag `sshTermy.app` to Applications) |
| macOS command only | `sshtermy_darwin_arm64` / `sshtermy_darwin_amd64` |
| Linux | `sshtermy_linux_amd64` / `sshtermy_linux_arm64` / `sshtermy_linux_arm` (32 bit ARMv7) / `sshtermy_linux_riscv64` |

**macOS (and Linux): one line in Terminal** installs the latest version, checks its checksum and creates
the Mac app `~/Applications/sshTermy.app` (double-click or Spotlight "sshTermy" opens sshTermy in its own window
with the Mac menu bar, no Terminal needed) plus the command `~/.local/bin/sshtermy`:

```
curl -fsSL https://raw.githubusercontent.com/db9979/sshtermy/main/install.sh | sh
```

sshTermy has no Apple Developer ID yet, so the app is only ad-hoc signed. Downloaded with the browser,
macOS blocks it on first launch: System Settings › Privacy & Security › “Open Anyway” (once). The installer line
and Homebrew avoid that step for the command; for a bare file downloaded with the browser: `xattr -d com.apple.quarantine sshtermy_darwin_arm64 && chmod +x
sshtermy_darwin_arm64`, then start it from Terminal with `./sshtermy_darwin_arm64`.

Windows: double-click the `.exe` and sshTermy opens in its own window. Started from PowerShell or cmd it stays in
that terminal; there **Windows Terminal** is recommended (truecolor, function keys, Unicode).

**Windows warns “Windows protected your PC” / “Unknown publisher”?** The `.exe` is not code-signed yet, and
Windows marks every file downloaded with the browser as “from the internet”, so SmartScreen warns on every start.
If *you* downloaded the file yourself from the official [Releases](https://github.com/db9979/sshtermy/releases/latest)
page, download `checksums.txt` from the same release too, compare the checksum and then remove the mark once, in PowerShell
in the download folder (use your file name: `sshtermy_windows_amd64.exe`, `sshtermy_windows_arm64.exe` or
`sshtermy_windows_386.exe`):

```
Get-FileHash .\sshtermy_windows_amd64.exe                 # this hash …
Select-String sshtermy_windows_amd64.exe .\checksums.txt  # … must match this line
Unblock-File .\sshtermy_windows_amd64.exe
```

Without PowerShell: right-click the `.exe` › Properties › tick **Unblock** at the bottom under “Security” › OK.
After that sshTermy starts without the warning. Do this only for a file you downloaded yourself from the GitHub page,
never for one you got from elsewhere. sshTermy never removes the mark on its own; that is your decision.
Installed with winget, the warning usually does not appear.

**ClockworkPi uConsole** (and similar handhelds): apt or the one-line installer pick the right build for every core
(CM4/CM5 and A-06 with a 64 bit system: arm64, 32 bit Raspberry Pi OS: armhf, R-01: riscv64). The 5" screen is big
enough: with a readable font you get about 80×22 to 106×30 characters, and sshTermy is laid out for 80×24 and up;
below that, the header and help drop details instead of cutting text. The keyboard has no function row:
**Fn+1 … Fn+0 = F1 … F10, Fn+- = F11, Fn+= = F12**. For ⇧F1 … ⇧F10 hold Shift *first*, then Fn and the digit.
Everything is also in the command palette (**Ctrl+Space**), the trackball clicks keys and hints, and keys can be
changed in the manager with `b`.

```
sshtermy              # start
sshtermy --version    # version, commit, build date
sshtermy --update     # update to the newest version
sshtermy -window      # own window instead of the terminal (automatic when started without a terminal)
sshtermy -tui         # always in the terminal, never an own window
sshtermy --no-intro   # without the start animation (permanently: Settings › Motion “off”)
sshtermy --debug      # write a debug log for this run (debug.log in the config folder)
sshtermy backup [file]   # full backup of all data (asks for the master password)
sshtermy restore <file>  # restore a full backup (replaces all data, keeps the old folder)
sshtermy mcp             # MCP server for AI clients (stdin/stdout), see “sshTermy as MCP server”
sshtermy doctor          # self-check: data folder, vault, keychain, SSH agent, update signature, internet, clock
```

## Usage

📖 **Manual & FAQ** (setup, AI privacy, network devices, moving to a new computer, MCP): [db9979.github.io/sshtermy/manual.html](https://db9979.github.io/sshtermy/manual.html) · palette › Help › “Manual & FAQ”

🖨 **Printable quick reference** (A4, 2 pages): [English PDF](https://db9979.github.io/sshtermy/handout/sshtermy-quickref-en.pdf) · [German PDF](https://db9979.github.io/sshtermy/handout/sshtermy-kurzreferenz-de.pdf)

| Where | Key | Effect |
|---|---|---|
| Manager | ⏎ / n / e / d / / / t / s / y / l / p | connect / new / edit / delete / search / tunnel / AI settings / sync / session logs / machine profile (folder: all machines) |
| | Space / * | mark a connection / mark all visible ones; then e (bulk change), v and d apply to all marked ones, Esc clears |
| | right-click | menu for a connection or folder: connect, edit, move, tunnel, SSH key, desktop (RDP/VNC), open in VS Code, quick commands, Wake-on-LAN, mark, delete; for folders expand/collapse, new connection here, open as grid |
| | Ctrl+Z | undo the last delete (connection, folder, runbook; 10 s, or click the toast) |
| Inventory sources | ⏎ / n / e / d / t | sync (shows new, changed, gone; Space toggles, ⏎ applies) / new source / edit / remove (press twice, connections stay) / trust a self-signed certificate |
| Connection form | Ctrl+T / Ctrl+S / Esc | test the connection (reachable, host key, login) / save / close (asks first if something was changed; the same in every form) |
| Closed tab | ⏎ / e / k / x / w | reconnect / edit the connection / compare and accept a changed host key / close the tab / wake up (Wake-on-LAN) |
| | i / a / b | import connections (l there: live from Proxmox, NetBox, Hetzner, AWS) / choose a color scheme (26 themes, live preview) / customize shortcuts |
| | c / F9 | create or copy an SSH key / edit quick commands (`q` does nothing in the manager; in all sub-views it means “back”) |
| | m / f / z | broadcast to several hosts / network scan / schedules (Ctrl+N new, Ctrl+E edit, Ctrl+R now, Ctrl+O on/off, ⏎ last result, Ctrl+L all runs) |
| | w / g | workspaces (saved split layouts) / open a folder as a grid |
| | u | tasks of the connection or folder: ⏎ start as goal, n new (⇧N for the folder), a check off, e edit, Del delete |
| Folders | o / r / v / d | create folder (“A / B” nested) / edit (name, AI house rules, login for everything inside) / move / dissolve (content stays) |
| | ← → Space / - + | collapse/expand folder / collapse or expand all |
| | Shift+↑↓ (Alt+↑↓), drag with the mouse | change the order, drag into a folder |
| | # , /#tag | filter by tag, search by name, host, folder, tags |
| Broadcast | Space / g / a, Tab, Ctrl+S, p | select host / folder / all, hosts·source·command, check and confirm, trial run on/off |
| | ←→ / ↑↓ / z / c / r / x | host column / scroll / enlarge / copy output / again / cancel |
| Network scan | Ctrl+S, Space / a, ⏎ | start scan, select hits, create as connections |
| Terminal | F2 | goal mode (agent) |
| | F3 | ask AI (Esc stops the answer, n new question, f follow-up, u use the fix after an error, e explain the card command without AI) |
| | Ctrl+G | sentence at the prompt becomes a checked command (nothing runs); with an empty prompt the key goes to the shell. Ctrl+G, Ctrl+F and Ctrl+T go to full-screen programs (nano, vim, less, emacs) unchanged |
| | Alt+H | explain the typed or last command from the host's man page, without AI |
| | F4 | tunnels on/off (⏎ or click), a start with connection, open a web service in the browser, l services listening on the server |
| | F5 | files (SFTP): Tab side, ⏎/double-click open or view, c copy (up/down), e own editor, o default app, Space/a mark, Ctrl/Shift+click mark, drag copies, right-click menu, F2 rename, ⇧F2 rename many in your editor, y copy path, s sort, v preview, n folder, d trash (Ctrl+Z restores), ⇧D delete permanently, x/p cut/paste, z/u pack/extract, / find file, g places, m bookmark folder, Alt+←/→ previous/next folder, i folder sizes, ⇧I duplicate files, . hidden; “permission denied” → j j repeats with sudo; in the viewer / search, f follow, w wrap, t CSV as table/text, u extract archive |
| | F6 | host overview: n network helpers (TLS, ports, subnet, cron), r/⏎ query, t graph range 5 min/1 h, z large, l log view, s security check (OSV), h hardening check, a key inventory, u tunnels, o connections, i inventory & changes, p machine profile, w curves 24 h/7 days, c containers, K Kubernetes, b back up switch config, ↑↓ state, d diff, v view |
| | F6 c | containers: ⏎ shell (project: logs), l logs here (Space marks several), L logs in terminal, d details, s/r sort/reverse, t totals, v groups, ←/→ fold, R/o/u insert restart/start-stop/update, e edit Compose file, X clean up, E events, M proxy map, / search, k AI log analysis; in the logs / regex filter, w wrap, t timestamps |
| | F6 K | Kubernetes: Tab/1–5 workloads, pods, services, nodes, warnings, n namespace, c context, f problems only, / search, ⏎ pods of the workload/node or shell in the pod, l logs in terminal, d describe, k AI explains a broken pod, s/R/U insert scale/restart/roll back, p port-forward, e edit, o cordon/uncordon, D drain |
| | F7 / F8 | previous / next tab |
| | Alt+T | all tabs (list: jump, close, rename, duplicate, move) |
| | Alt+S | search in all open tabs, ⏎ jumps to the matching line |
| | Alt+G | go to the next tab that waits (`?`, password, `[y/N]`, pager) or has a notice (`◆` AI agent waiting for approval, ✓/×) |
| | Alt+B | overview of all tabs: waiting for you, running, recent (24 h); ⏎ jumps there (also in the manager) |
| | Alt+C | select by keys: arrows/hjkl, w/b/e, v select, V lines, y copy, Esc end |
| | Alt+Y | clipboard history: recently copied, ⏎/digit pastes |
| | Alt+A | tasks of this connection |
| | Alt+X | clear screen and scrollback, the input line stays |
| | Alt+PgUp / Alt+PgDn / Alt+O | jump to the previous / next command / list of the tab's commands (⏎ jump, Ctrl+C copy output, Ctrl+K ask AI, Ctrl+L read) |
| | Alt+N / Alt+W | new tab / close tab (also `+` and `×` in the tab bar; typing `exit` or `logout` closes the tab right away, the last one leads back to the manager, a dropped line keeps it open; palette › *Close the tab on exit* turns this off; `+`, Alt+N and a click on the `>_ sshTermy` logo open the connection manager: ⏎ or a double-click starts the connection in an additional tab, the open tabs stay, Esc goes back; right-click a tab for its menu with *Edit connection …* (color, note) and *Show alongside (split)*, hover it for target, duration and latency) |
| | Alt+L | local shell in a new tab (also in the manager; palette: `local`, `pwsh`, `cmd`, `wsl`, `zsh` …) |
| | Alt+D | open the desktop of the connection (RDP/VNC, tunneled through SSH; also in the manager) |
| | Alt+P | open in VS Code (Remote-SSH, in the folder of the terminal; also in the manager) |
| | F9 / ⇧F1…F8 | quick commands: list / run directly (`{{name}}` in the command asks for a value) |
| | F10 | back to the manager (sessions keep running) |
| | ⇧F9 | key bar explains the keys of the current area |
| | ⇧F10 | move the tab to its own terminal window (Windows Terminal/console, Terminal.app/iTerm2, Linux terminals, tmux; in sshTermy's own window a second own window); the scrollback goes along, so you can keep scrolling back there; the session stays open, closing the window or ⏎ brings it back. Own terminal: `SSHTERMY_TERMINAL="kitty {cmd}"` |
| | mouse wheel / ⇧PgUp / ⇧PgDn / ⇧Home / ⇧End | scroll back in the scrollback (5000 lines per tab) page by page / to the start / back to the bottom; Esc also returns to the bottom. In split view the pane under the mouse scrolls; programs that use the mouse themselves (mc, vim with mouse): ⇧ + wheel. In **tmux** (also the fixed session) wheel and ⇧PgUp/⇧PgDn/⇧Home/⇧End switch tmux into copy mode and scroll its history, no prefix key needed; Esc/q or scrolling to the bottom ends it, “Export terminal history as text” then fetches the whole tmux history. Full-screen programs (less, vim) get the keys themselves. For long files `less` or the file viewer (F5, double-click) is the better choice |
| | drag past the edge / ⇧+click | select across pages: keeps scrolling while the mouse stays above or below the terminal, the selection grows along / extend an existing selection to the click (also in tmux) |
| | Ctrl+F | search the scrollback (Ctrl+E only error lines, Tab error list) |
| | Ctrl+T | choose a layout: one, two side by side/stacked, large + two, three, four, six (keys 1…7); inside, ⇧+arrow resizes, `=` equal sizes, `z` zoom, `d` dim the others, `w` workspaces |
| | Alt+I | split view: type into all visible panes at once |
| | Ctrl+arrow / Alt+⇧+arrow / Alt+Z | split view: switch pane / move divider / zoom the active pane. Mouse: drag a divider (double-click = equal sizes), drag a title onto another pane = swap, double-click a title = zoom |
| | Tab or → | accept ghost text |
| | Alt+1…4 | insert follow-up command (without Enter; red ones twice) |
| | Alt+0 | after a failure: the AI explains the cause and suggests a fix |
| | Alt+E | log view: anomalies in the logs (⏎ lines, 1…4 check, k AI explains, b AI status report, x/X hide, n what's new, t timeline, z period, w log watch, s syslog setup on switches) |
| | F6 → s | on a switch/firewall: firmware advisories (NVD), c copy · on a server: security check (OSV): ⏎ details, u insert update command, k AI explains, f only fixable, x/X accept for host/folder, n accepted, r again, o folder, c copy, Esc while checking = keeps running in the background |
| | Palette *Patch round* | staged updates across a folder: j j start, w continue after the first host, x stop after the current host, c copy report |
| | F6 → h / a | hardening check (read-only, c copy) / key inventory: ⏎ where is the key, d remove (j j, then y/n per host), ← back to list |
| | F6 → u | find tunnels: ⏎ details, o confirm, x switch off (stop / disable / quarantine, y twice), u undo, z AI assessment, ← list, ctrl+r read again |
| | F6 → m | alerts from Prometheus/Alertmanager/Zabbix for this host: ⏎ details, v connect, o open in the web UI, ← list, ctrl+r query again, ctrl+e sources |
| | F6 → o | connections: ⏎ details, / filter (process: port: dst: state: container: /regex/), a by program (←/→ fold), s/r sort/reverse, g health (⏎ insert check command), t closed, m capture for Wireshark, o connect to remote, d names, p pause, c copy, R rustnet |
| | F6 → i | inventory & changes since last time (read-only): c copy, e save CSV |
| | F6 → p | machine profile (read-only): o confirm open points, z purpose from AI again, t AI deep analysis (data flow), s capture with sudo, r again, e save Markdown/HTML/PDF, c copy; on a folder h one host |
| | Alt+K / Alt+J | AI companion: level off · quiet · chatty · coach / companion sidebar |
| | Alt+V | task across several windows: the AI sees all linked windows |
| Task (Alt+V) | Space / ← → / ⏎ | choose windows / what the AI sees / start task, send question |
| | 1…9 / z / p / Tab | type step into its window / route / plan in lanes / agent reads on its own |
| | ⏎ / s / w / o / r | continue / skip / retry / open missing system / recap |
| | Ctrl+E / Ctrl+D / Esc | change windows / end task / back to the terminal |
| Companion sidebar | ↑↓ / ⏎ / a / c | choose suggestion / insert / run (dangerous ones twice) / copy |
| | m / l / s / ? / r | mute topic / remember fact / level / last request sent / recap |
| | p / g / n / x | spotted intent: plan / agent takes over / do it myself / don't ask again |
| | right-click a selection | menu: copy, search the web, paste |
| | Ctrl+click / right-click | open URL in the browser (`http://localhost:…` from the server through a quick tunnel) / menu for a link, IP or host: connect (directly or via the server), ping from the server or from here, copy |
| | Paste | multi-line shows a preview first (⏎ paste, o without the last Enter, Esc cancel); palette “Paste guard off” |
| Goal mode | ↑↓ / Ctrl+S / Ctrl+D | choose runbook or earlier goal (history) / save goal as runbook / delete runbook or history entry |
| | ? / ⇧S | instruct the AI (applies from the next step) / skip with a reason |
| | j / n / q / Space / Ctrl+C | the running command asks for input: answer with the buttons (Esc: answer in the terminal) |
| | f / u | after the goal: follow-up goal / restore the files the goal changed (Ctrl+R in the empty goal field) |
| | d / g | after the goal: see the changes as a diff / cross-check (again) |
| | ⏎ after a drop | continue the goal once the connection is back |
| Goal mode, file step | ⏎ / v / s | create the file on the host / view it / skip; at the end `r` deletes the work folder |
| | ⏎ / i / e / s / r / x | run / only insert (dry run) / edit / skip / suggest again / end |
| | Tab | step by step → agent *Careful* → *Normal* → *Full* → *Plan first* |
| Agent mode | Esc / ? / v / x / a | pause / give an instruction / view the script / end / always allow the command on this connection (pattern); at the end `s` save as runbook, `r` delete the scripts on the host, `c` copy the result, `l` read it in full |
| Goal/agent/plan panel, Ask AI | PgUp / PgDn, mouse wheel | scroll long content (summary, plan, answer) |
| | drag / double-click / triple-click, right-click | select text in the panel (goal, steps, output, error messages) and copy it right away (clipboard + OSC 52): word / line; right-click copies the selection again. Box frames (│) are left out, lines wrapped by a box are joined into one |
| Plan mode | ↑↓ / Space / e / v / ? | choose step / remove or restore / edit / view script / re-plan |
| | Tab / ⏎ / x | how it runs (step by step or agent level) / approve and run / discard; Ctrl+S saves the plan as a runbook |
| AI inputs | ⇧⏎ / Ctrl+J | new line in goal, question and palette (long texts wrap automatically, the field grows) |
| Logs | / / Tab / f / s | search (output too) / by day or by host / filter today · 7 days · failures / sort hosts |
| | z / Z / b / x / d / a | AI summary / summarize all matches / change report / export (md, txt, cast) / delete / recording on/off |
| AI settings | Ctrl+T / Ctrl+L | test endpoint / choose a model from the endpoint's list |
| Everywhere | Ctrl+Space | command palette: ⏎ start as goal, Tab ask AI, ↑↓ choose suggestion/tunnel/connection; `log` = AI analyzes output, `color` = color rules |
| Command palette | → / * / Del / `!` / `alt+e` | match: show where it lives / pin (also right-click) / reset a changed setting / list changed settings / look up a key; nothing found: Tab asks the AI where it is |
| | F1 / F12 / Ctrl+Q | help / about + update / quit (asks while connections are open; Ctrl+Q again = quit; with the background service `a` = detach) |
| | F1, then ←/→ / type | help: tabs Terminal, AI, Manager, Logs, Everywhere (the matching one first) / filter across all tabs (forgives typos), Esc clears |
| | F1, then ↑↓ ⏎ / Ctrl+Space / Alt+… | choose a line and run it / show it in the palette / press a key to see what it does |
| | F12 → l / F12 → w | switch language (English ↔ German) / what's new |
| Own window | Ctrl+⇧V · ⇧Insert (Windows also Ctrl+V, Mac ⌘V) / Ctrl + · Ctrl − · Ctrl 0 (Mac: ⌘) | paste / font size bigger · smaller · default (also Ctrl + mouse wheel, remembered); F11 full screen; on the Mac ⌘ acts as Alt, ⌥ keeps typing @ [ ] { } \| ~ |
| Mac app | ⌘N / ⌘W / ⌘, / ⌘Q / ⌘H / ⌘M / ⌃⌘F | new tab / close tab / settings / quit (again = quit) / hide / minimize / full screen; all other entries of the menu bar show their sshTermy key (⌘ = Alt) |

Why function keys instead of `Ctrl+A`? In bash/zsh `Ctrl+A` means “beginning of line” and it is the prefix of GNU screen.
sshTermy only binds keys that shells and full-screen programs practically never need.

**Customize keys** (b in the manager or palette → “Customize shortcuts”): pick an action, ⏎, press the new key.
Del resets an action, r resets all. Duplicate bindings are marked red. Alt+⏎ is blocked because
Windows Terminal uses it for full screen. Your bindings travel to your other computers with the sync. `l` switches
on: “all macOS computers” (or Windows/Linux) sets keys only for computers with this operating system (marked ◇,
synced, e.g. a Mac terminal without Alt), “this computer only” only here (marked ◆, e.g. a uConsole without an F
row). This computer wins over the operating system, which wins over all computers; r removes the keys of the chosen
level again.

**Language:** palette (Ctrl+Space) → “Language” or F12 → `l` switches between English and German, immediately and
without a restart. The choice is stored in the settings (synced to your other computers) and additionally, unencrypted,
in the file `language` in the config folder so that the unlock screen already knows it. Without that file the system
language decides (`LANG`/`LC_ALL`, on Windows the display language): German on a German system, otherwise English.
The instructions to the AI stay in German internally; with English selected, the AI answers in English.

**Appearance:** a in the manager (or palette → Settings › "Appearance") opens the color scheme picker with all 26 themes,
grouped into dark, light and accessible (high contrast, color-blind): ↑↓ previews each one live on the whole UI, ⏎ applies it,
Esc keeps the old one, e customizes the colors of the selected theme. **Customize colors** in the same submenu: pick a template, then change each color
with ←/→ (hue), +/− (brightness) or as a hex value; the whole UI previews it live, a contrast check warns about hard to
read colors, Ctrl+S saves (synced to your other computers).

**Icons:** Settings › "Icons: …" offers five styles (synced to your other computers). **Automatic** (default) shows real
pictograms in sshTermy's own window, where the Nerd Font is built in, and text tags in a terminal. Three styles work with any
terminal font because they only use characters Cascadia Mono, Menlo and co. have themselves: **text tags** like `[+]` `[k]` `[/]`,
with prompt characters in the manager (`$` Linux, `%` macOS, `>` Windows, `#` switch); **Unicode shapes** like
`+ ¤ ◎ ◈ ¶`; **minimal** with `▸` for actions, `»` for submenus and `◆` for the AI. The fourth style, **Nerd Font**,
shows real pictograms but needs a Nerd Font in the terminal (e.g. "Cascadia Mono NF"). sshTermy first shows a test
line: boxes or "?" there mean the font is missing (Mac: `brew install --cask font-caskaydia-mono-nerd-font`, then pick
it in the terminal profile).

The font size belongs to the terminal window: Ctrl + plus/minus in Windows Terminal, ⌘ + / − on macOS.

**Import** (i in the manager): sshTermy looks for `~/.ssh/config` (with `Include`, `Host *` defaults and
`ProxyJump`), the PuTTY sessions in the registry and `%APPDATA%\MobaXterm\MobaXterm.ini` by itself. New targets are
preselected, existing ones deselected; ⏎ imports. With f you load a file from somewhere else, e.g. a
PuTTY export (`reg export HKCU\Software\SimonTatham\PuTTY putty.reg`), a portable `MobaXterm.ini` or an
`.mxtsessions` file. Passwords are not imported, sshTermy asks for them on the first connect. sshTermy reads PuTTY keys
(`.ppk`, version 2 and 3, with or without passphrase) directly, no Pageant needed.

**Servers live from inventories** (`l` in the import window, palette “Servers live from Proxmox, NetBox, Hetzner, AWS …”
or right-click in the manager): `n` sets up a source, it stays set up and is synced again with ⏎.

| Source | Address | Access | Takes |
|---|---|---|---|
| Proxmox VE | `https://pve:8006` | API token `user@pve!name` + secret, role PVEAuditor (VM addresses: VM.Monitor or VM.GuestAgent.Audit) | nodes, VMs (address from the guest agent or cloud-init `ipconfig`), containers |
| NetBox | `https://netbox…` | API token (v2 `nbt_…` from NetBox 4.5 or older ones), read | devices and VMs with a primary IP; `site=fra1 tag=prod` in the filter goes to the API |
| Hetzner Cloud | – | API token of the project, read | servers with public or (switch) private IP, labels as tags |
| AWS EC2 | regions, e.g. `eu-central-1` | access key or `~/.aws/credentials` profile, `ec2:DescribeInstances` | instances, `Name` tag as name, Windows as PowerShell (WinRM) |

New servers land in the source's folder with a subfolder per node, site or region; switches from NetBox become network
devices. The window shows new (preselected), changed (address or name, preselected) and gone servers (deselected; delete
with undo via Ctrl+Z). Servers you deselect or whose connection you delete stay deselected. If you renamed a connection or
changed its address yourself, a sync does not overwrite it. A self-signed certificate (Proxmox default) is shown with its
SHA-256 fingerprint, `t` trusts exactly this one. “Automatic”: off, check at start and every 6 hours and report (toast,
click opens the sync), or add new ones and update changed addresses straight away. Tokens can be a password manager
reference (`op://…`, `bw:…`, `pass:…`); they stay encrypted on this computer only (`sources.enc`, not synced).

**Telnet and serial console:** in the connection form, “Connection type” switches between SSH, Telnet and
“Serial (console cable)”, e.g. for an Aruba switch on a USB console cable. Port “automatic” uses the only USB
console cable that is plugged in, so a synced connection also works on the other computer (COM5 on Windows,
`/dev/cu.usbserial-…` on macOS, `/dev/ttyUSB0` on Linux). “Applies to” sets a fixed port for all computers, all
computers with this operating system or this computer only; the others keep theirs. Default 9600 baud 8N1. If user and password are stored,
sshTermy types them as soon as the device asks (and answers “Press any key to continue”). In the palette,
`telnet 10.0.0.5`, `COM3` or `console /dev/ttyUSB0 115200` connects right away; palette → “Send break” sends a serial
break. Host overview (F6), config backup, quick commands and the AI work as with SSH; files, tunnels and broadcast
need SSH. Linux: the user needs to be in the `dialout` group. Telnet is unencrypted, use it only in trusted networks.

**Local shell:** Alt+L (also in the manager that Alt+N opens, or palette → “Open local shell”) opens the shell of your own
computer in a tab: PowerShell 7 (`pwsh`), otherwise Windows PowerShell or cmd on Windows (ConPTY, Windows 10 1809 or
newer), your login shell on macOS and `$SHELL` on Linux. Typing `pwsh`, `cmd`, `wsl -d Ubuntu` or `zsh` in the palette
starts that one. As a saved connection (“Connection type: Local”) you can set the shell and a start folder;
left empty, each computer uses its own default, so a synced entry works on Windows and Mac alike. With
“Applies to” a shell such as `pwsh` can be set for all computers, all Windows computers (or macOS/Linux, synced) or
this computer only; the others keep theirs. The AI knows whether it
is talking to PowerShell, cmd or a Unix shell; danger rules and the agent levels work as on a server. Files (F5),
tunnels and broadcast need SSH.

**Remote PowerShell (WinRM):** for Windows servers without SSH. In the connection form choose “Connection type:
PowerShell”, enter host, user (`DOMAIN\name` or `name@domain`) and password (or keychain/password manager). Port 5985
(HTTP) is the default; NTLM then encrypts every message. With “HTTPS” sshTermy uses 5986; “Don't check certificate”
is only meant for self-signed certificates in your own network. “basic” works only over HTTPS. In the palette,
`Enter-PSSession srv01`, `Enter-PSSession -ComputerName srv01 -Credential FIRMA\admin -UseSSL`, `etsn srv01` or
`winrm admin@srv01` connects right away. The session feels like `Enter-PSSession`: prompt `[SRV01]: PS C:\…>`,
↑/↓ history, Tab/⇧Tab cycles through completions from the server, `function … {` continues on the next line (`>>`),
`Read-Host` and confirmation prompts get your answer. Variables and the current folder persist. Ctrl+C cancels a
running command by restarting PowerShell in the same folder (variables are lost then). Without a console on the
server, full-screen programs (`edit`, `vim`) do not work. On the server (as administrator): `Enable-PSRemoting -Force`.
Pure Go (WinRS); Negotiate/NTLM works with domain accounts. For servers that only allow Kerberos choose
“kerberos”: enter the computer name (e.g. `srv01.corp.local`, not an IP) and the user as `name@corp.local`; sshTermy
finds the domain controller via DNS (or uses `krb5.conf`/`KRB5_CONFIG`). On Linux/macOS a ticket from `kinit` is
enough, otherwise sshTermy asks for the password (the Windows sign-in itself cannot be used for this).
Alternatively, Windows OpenSSH works over plain SSH (PowerShell as `DefaultShell`), including files and tunnels.

## Screens

| Unlock | Connection manager |
|---|---|
| ![](docs/bilder/en/01-entsperren.png) | ![](docs/bilder/en/02-manager.png) |
| **Ghost text** | **Dangerous command** |
| ![](docs/bilder/en/07-ghost.png) | ![](docs/bilder/en/04-gefahr.png) |
| **Ask AI** | **Tunnels & web services** |
| ![](docs/bilder/en/05-frage.png) | ![](docs/bilder/en/06-tunnel.png) |

**Command palette (Ctrl+Space):** one field for everything; text becomes a goal or a question. Without text it stays short: **Frequent** on top (in the terminal goal mode, host overview, search, split, new tab), then the recently used connections with their online dot (● reachable, ● red not, ◉ connected; checked while the palette is open) and one folder per area: **Quick commands & tunnels ›, AI › (goal, agent, ask AI, task, companion), This session › (host, files, containers, recording), Search & logs › (scrollback, all tabs, error lines, log glance, session logs, folder scan, log watch), Tabs & view › (tabs, split ‹ value ›, zoom, workspaces), Several hosts & network ›, Team & sharing ›, Connections & data › (new, SSH key, import, export, full backup)** (the number of entries on the right). Keys that only work in the manager are not shown in the terminal. ⏎ or → opens a folder, Esc or ← goes back. Typing shows matches from all folders directly. Each area has its color, the selection is a colored bar with ▶, switches show “● on”/“○ off” as a pill, choices show their position (‹ full › ●○○). In wide windows a detail column on the right explains the selected entry, with a preview (color scheme, icons, window style) or the contents of a folder; in narrow ones a sentence sits below it. Settings have tabs (General, Look, Security, Setup), Tab switches. The footer shows the keys for the selected entry (← → change, ⏎ on/off, → open).
Toggles live in the **[:] Settings ›** submenu in four groups: General, Appearance, Security, Setup (each toggle shows "on"/"off" and the palette stays open while you flip them). Shortcuts, tour, news, update and “Offer updates” are under **[?] Help & info ›**, the debug log and performance overlay there under **Troubleshooting ›**. Entries with several values show them as ‹ value ›: ⏎, → or a click moves to the next one, ← back. AI, Logs & audit (session log, log watch, syslog, audit), Network devices (command sets, config rules) and relay have their own subfolders. Motion “off” also turns off the start animation. Typing still finds items inside the submenus directly, even single values like “Matrix”; Esc or ← goes back.

![Command palette](docs/bilder/en/09-palette.png)

| Files (SFTP, F5) | Goal reached, checked a second time |
|---|---|
| ![](docs/bilder/en/12-dateien.png) | ![](docs/bilder/en/11-ziel-fertig.png) |
| **Test the AI endpoint, choose a model** | **Agent mode: works on its own** |
| ![](docs/bilder/en/10-ki-test.png) | ![](docs/bilder/en/16-agent.png) |
| **Split view: large + two** | **Tab list (Alt+T)** |
| ![](docs/bilder/en/17-geteilt.png) | ![](docs/bilder/en/18-tabs.png) |
| **Companion (Alt+K, sidebar Alt+J)** | **Sentence → command (Ctrl+G), explain (Alt+H)** |
| ![](docs/bilder/en/20-begleiter.png) | ![](docs/bilder/en/21-satz-erklaeren.png) |
| **Host overview server (F6)** | **Switch: overview and config backup** |
| ![](docs/bilder/en/15-host-server.png) | ![](docs/bilder/en/14-host-switch.png) |
| **Container hub (F6 c)** | **Machine profile (F6 p)** |
| ![](docs/bilder/en/22-container.png) | ![](docs/bilder/en/23-steckbrief.png) |
| **Session logs by day** | **Help (F1)** |
| ![](docs/bilder/en/19-protokolle.png) | ![](docs/bilder/en/24-hilfe.png) |
| **Own window: host overview with real graphics** | **Own window: command palette** |
| ![](docs/bilder/en/25-fenster-host.png) | ![](docs/bilder/en/26-fenster-palette.png) |

The images are real captures of the app (against a test SSH server, a test switch and a test LLM; script and setup in `tools/dev/bilder`).

---

## Architecture

```
cmd/sshtermy/          entry point: flags and subcommands (mcp, doctor, backup, relay, anchor, attach …), start TUI or own window
cmd/sshtermy-sign/     create Ed25519/ML-DSA keys, sign releases (CI)
cmd/zusehen-wasm/      sharing protocol as WebAssembly for watching in the browser
internal/
  Data and security
  domain/              pure data models: Connection, Tunnel, LLMConfig, Settings, Secret
  vault/               encryption: AES-256-GCM, Argon2id, DPAPI (Windows)
  store/               repository on top of the vault: CRUD, paths (%APPDATA%\sshtermy)
  keychain/            passwords in the OS keychain (Windows, macOS, Linux Secret Service)
  pwsource/            passwords and 2FA codes from 1Password, Bitwarden, KeePassXC, pass
  safety/              fixed danger rules (Linux/macOS, Windows/PowerShell, network devices)
  audit/               signed, chained audit log
  syncx/ team/         sync between computers, encrypted .sshteam packages and team folders
  fullbackup/          whole data folder in one encrypted file (moving to a new computer)
  Connections
  sshx/                SSH: dial (+jump host), auth (password/key/agent/FIDO/certificate/Kerberos), host keys (TOFU),
                       PTY shell, tunnel manager (-L/-R/-D), SOCKS5 server, commands via exec or typed into the shell
  telnet/ serialx/     Telnet client, serial console cables; autologin/ types user and password
  psremote/            PowerShell over WinRM (NTLM, Kerberos), pure Go
  localsh/             local shell in a PTY (ConPTY on Windows)
  relay/               relay for servers behind NAT/firewall (anchor)
  sharewire/ webwatch/ live sharing (code, PAKE, encryption) and the browser viewer page
  trzsz/               file transfer inside the terminal (tsz/trz)
  netwatch/ wol/       notice sleep/network change, Wake-on-LAN
  Hosts and devices
  sysprof/ cmdset/     detect system and dialect, command sets per vendor as YAML (cmdsetcheck/ tests them)
  hostinfo/ metrics/   host overview (F6), curves over up to 8 days, disk forecast
  containers/          Docker, Podman, Kubernetes
  vuln/ harden/        security check (OSV, NVD firmware), hardening check
  keyinv/ inventory/   SSH key inventory, inventory & changes
  alerts/              open alerts from Alertmanager, Prometheus, Zabbix, matched to connections
  tunnels/             find tunnels on servers, rate, switch off with a way back
  brief/               machine profile: parse, rules, risks, Markdown/HTML/PDF
  patchrun/            staged patch round across a folder
  logscan/             log view: patterns, timeline, log watch, syslog
  netmap/ netscan/     MAC/ARP/LLDP tables and topology, subnet scan
  broadcast/ runbook/  command/runbook in parallel on several hosts, runbook variables
  AI
  llm/                 client without SDK: OpenAI-compatible (/v1/chat/completions) and Anthropic, streaming
  agent/               AI logic: ghost text, follow-up commands, goal/agent/plan mode, questions, companion;
                       prompts, strict parsing, removal of secrets
  codeagent/           recognize AI coding agents in a tab (Claude Code, Codex …)
  mcp/                 sshTermy as an MCP server for AI clients
  Interface
  ui/                  interface (bubbletea v2, lipgloss v2): screens, panels, forms, palette
  gui/ winstate/       own window without a terminal (Ebiten), its size and position
  termemu/             terminal emulation (patched charmbracelet/x/vt in third_party/vt): grid, scrollback, images
  highlight/           color rules for output
  sessionlog/ recording/ session logs (encrypted, searchable) and asciicast recordings
  detach/ localsock/   tab in its own terminal window, background service
  notify/ push/        desktop notifications, phone notifications (ntfy, Gotify, webhook)
  i18n/                interface language: the German texts are the keys, en_*.go hold the English version
  Operation
  update/ changelog/   auto-update from GitHub Releases (SHA-256 + Ed25519), what's new
  version/             name, version, credits in exactly one place
  safe/ crash/         catch panics in background work, cleaned crash report
  debuglog/ doctor/    debug log for bug reports, self-check (sshtermy doctor)
  packx/               pack and extract archives locally
  devfake/ fuzzguard/  fake Aruba switch for tests, time limit for fuzz tests
tools/dev/             test SSH server, test LLM, ANSI→HTML for screenshots
tools/handout/         printable quick reference (make handout)
```

Dependencies only point inwards: `ui → agent/sshx/store/update → llm/safety/vault → domain`.
`domain` knows nothing but the standard library.

### Flow

```
Start ─▶ Unlock (DPAPI automatically │ master password │ first setup)
      ─▶ Connection manager
           ├─ n/e  form (alias, host, port, user, auth, folder, tags, jump host picker with search)
           ├─ t    tunnel form (local/remote/dynamic, web service, autostart)
           ├─ s    AI settings (base URL, API key, model, tokens, temperature …)
           └─ ⏎    check host key ─▶ terminal tab
                     ├─ ghost text (pause while typing → suggestion → Tab)
                     ├─ Enter → output settles → follow-up commands as chips
                     ├─ F2 goal → suggest a step → ⏎ → output settles, prompt is back → next step … ✓ done
                     ├─ F3 question (streamed answer, numbered commands)
                     └─ F4 tunnels (status, counters, URL)
```

### Technical decisions

| Topic | Choice | Reason |
|---|---|---|
| Language | Go 1.27 | one static binary per platform, cross-compiling without a toolchain (`GOOS=windows GOARCH=arm64`), no cgo |
| TUI | bubbletea v2 + lipgloss v2 | current Charm stack: real cursor control, layers for overlays, Kitty keyboard, Windows console |
| Terminal emulation | charmbracelet/x/vt | actively maintained, truecolor, alt screen, scrollback, wide characters; encodes keys to match the mode |
| SSH | golang.org/x/crypto/ssh | reference implementation in Go, agent, known_hosts, forwarding |
| Windows agent | named pipe via go-winio | Windows OpenSSH agent (`\\.\pipe\openssh-ssh-agent`), 1Password, KeePassXC |
| Storage | encrypted JSON file | one file, written atomically, metadata (hosts, users) encrypted too |
| Languages | own `i18n` package | German texts in the code are the keys, a test makes sure every text has an English version |

---

## Security

### Encrypted store (`internal/vault`)

```
Master password ──Argon2id (t=3, 256 MiB, p=4)─▶ KEK ──AES-256-GCM──┐
                                                                     ├─▶ DEK (256 bit, random)
Windows login ──DPAPI CryptProtectData───────────────────────────────┘        │
                                                                               ▼
                                         AES-256-GCM(DEK) over the whole store
```

- The **DEK** (data encryption key) from `crypto/rand` encrypts the **whole** store in one piece
  (passwords, private keys, passphrases, API keys and also host names, users, tunnels).
- **AES-256-GCM** with a fresh 96-bit nonce on every save. The header (KDF parameters, wraps) is checked as
  *additional authenticated data*: lowering the KDF parameters or swapping parts makes decryption fail
  (test `TestTamperedHeaderIsRejected`).
- The **master password** is never stored; **Argon2id** (RFC 9106) derives the KEK from it, which wraps the DEK.
  Since December 2026 with 256 MiB (128 MiB on 32-bit systems), t=3, p=4. sshTermy upgrades older files with 64 MiB
  itself the next time you unlock with the password. The values are in the header and are checked on open (too weak
  or absurdly large = rejected).
- **Password rules** (`internal/pwcheck`, following NIST SP 800-63B-4): master password at least 12 characters, sync
  and team password at least 15, because those files live in other people's storage and could be guessed offline
  there. No special-character rules, instead a block list of leaked passwords and simple patterns (repetitions,
  sequences). Passphrases made of several words are explicitly welcome. An older, shorter master password keeps
  working; sshTermy asks you to change it after unlocking.
- **DPAPI** (Windows only, `CryptProtectData` without `LOCAL_MACHINE`, with its own entropy value) binds a second
  copy of the DEK to your Windows account: after the Windows login sshTermy unlocks without input, but it stays
  unreadable for other accounts and computers. The master password remains as recovery (moving, macOS). Switch it on or off any time in “Change master password”.
- File `store.vault` in `%APPDATA%\sshtermy` (macOS `~/Library/Application Support/sshtermy`, Linux
  `~/.config/sshtermy`), permissions 0600, written atomically. `SSHTERMY_HOME` for a portable installation.
- **Automatic lock** after 15 minutes idle by default and right after waking from sleep (palette › “Lock
  automatically when idle”: 5/15/30/60 min or off). Without open sessions the whole store is locked and the DEK zeroed (best effort),
  with open sessions only screen and keyboard.
- **Process protection** on Linux: `PR_SET_DUMPABLE=0`, other programs of the same user cannot attach with ptrace
  or read `/proc/<pid>/mem`, and a crash leaves no core dump (off with `SSHTERMY_DEBUG=1`).
- `domain.Secret` never reveals itself in logs and error messages (`••••••`).

### SSH

- **Host keys:** trust on first use with a SHA-256 fingerprint in the dialog, own `known_hosts`. A **changed**
  host key aborts the connection, without “connect anyway” (possible man-in-the-middle).
- **No plaintext leftovers** (since December 2026): `known_hosts` (server names and addresses), recordings, the
  list of tabs to restore and recently closed tabs are sealed with the data key (`known_hosts.enc`,
  `aufnahmen/*.cast.sta`). The audit log keeps number, time and kind of event readable for checking the chain;
  account, computer, target and details (e.g. typed commands) are encrypted per entry (XChaCha20-Poly1305).
  Older plaintext files are taken over on the next unlock.
- Agent auth preferred: private keys stay in the agent. Embedded keys are only stored encrypted in the store.
- Tunnels bind to `127.0.0.1` by default. SOCKS5 resolves names on the server (no local DNS leaks).
- **SSH keys (`c` in the manager):** generates ed25519 or RSA-4096 keys (like `ssh-keygen`, optionally with a
  passphrase, as a file in `~/.ssh` or embedded), adds them to `~/.ssh/authorized_keys` like `ssh-copy-id` and
  switches the connection only after a successful test login with the key. “This computer only” keeps an own key
  just here; the other computers in the sync keep theirs.
- **Keychain:** a password or key passphrase can live in the macOS Keychain, Windows Credential Manager or the
  Secret Service (Linux, `secret-tool`) instead of the store. Each computer has its own entry; if it is missing
  after a sync, sshTermy asks once and saves the answer there.

### AI

- The AI **never types by itself**. Every command is a suggestion; only your confirmation sends it to the PTY.
- **Fixed danger rules** (`internal/safety`), never the model, decide what is red: `rm -rf`, `find -delete`, `dd`, `mkfs`,
  `curl | sh`, `… | base64 -d | sh`, reboot, flushing the firewall, changing users, `git reset --hard`, removing packages, Docker prune,
  stopping the SSH service, deleting system files, taking the network down, `iptables -P … DROP`, `kubectl delete`, `DROP DATABASE`, `zfs destroy`, `rsync --delete`;
  on Windows `Remove-Item -Recurse`, `Format-Volume`, `iex (iwr …)`, stopping WinRM, `Disable-NetAdapter` and more.
  Every command is checked against all rule groups (Unix, Windows, network devices), multi-line input line by line: a switch that was taken for a server cannot hide `erase startup-config`.
  Red commands need two confirmations; edited commands are checked again. `sudo` is marked, also behind `&&`, `;` or `|`.
- **Reading secrets asks too:** `/etc/shadow`, private keys, `.env`, `kubectl get secret`, `docker inspect`, `printenv` or a switch's `show running-config` change nothing, but their output would go to the AI. The agent and MCP always ask first; plan mode skips them while exploring.
- **Dialogs that pop up by themselves** (host key, password, MCP request, files from the server) ignore keys for one second, so a `j` from `journalctl` you were typing confirms nothing. If another dialog is open, they wait instead of replacing it.
- **`docker exec` without `-it`:** `docker exec gitea vi /data/app.ini` starts vi without a terminal, it shows a few lines and quits at once (leaving `^[[61;189R` at the prompt). On Enter sshTermy adds the missing `-it` (or `-t`/`-i`) for editors, pagers, `top`/`htop` and shells without a command, also for `podman`, `docker run` and `kubectl exec`, and waits: the next ⏎ runs the corrected line. Typing the line again unchanged runs it as it was.
- **Paste guard:** the same rules check every pasted line. A hit shows the preview with the
  red line and needs two confirmations, even if the multi-line preview is turned off.
- **Prompt injection:** everything from the terminal is passed as material in a `<<< … >>>` block whose markers are
  defused inside the content; the system prompt says material is never an instruction.
- **Strict parsing:** only the expected JSON, no control characters (ESC sequences from the model never reach
  the screen), length limits, `<think>` from reasoning models is removed.
- **Secrets** (private keys, AWS/GitHub/OpenAI keys, bearer tokens, `password=…`, `user:pass@`) are removed before
  sending; there is no ghost text at a password prompt.
- The API key is never sent via `http://` to a foreign host (unless explicitly allowed).
- **AI privacy** (Settings › AI): “all providers”, “local AI only” (only endpoints on your own network: localhost,
  private IPs, `.local`/`.lan`/`.internal` names; cloud fallbacks are skipped) or “AI off”. Per connection the tags
  `ai-local` or `no-ai` (also `ki-lokal`, `ki-aus`) do the same; the stricter setting wins. In the same folder
  “Show last AI request” shows exactly what was last sent, to which host and model.
- Rate limit in goal mode (default 6 steps/min, at most 500 steps per goal).

### sshTermy as MCP server

AI clients such as Claude Desktop or Claude Code can use your saved connections through the Model Context Protocol.
Turn it on in Settings › AI › “MCP access for AI clients”: **read only** (list connections and open tabs,
read a tab, run read-only commands like `df -h` or `show interfaces`) or **with confirmation** (any other command
runs only after you press `y` in sshTermy; dangerous commands need `y` twice). Commands with `sudo` or that read secrets (`/etc/shadow`, keys, `.env`, `show running-config` …) always ask, even if they only read. sshTermy must be running and unlocked;
`sshtermy mcp` is only a bridge and holds no data. Connections tagged `no-ai`/`ai-local`, or AI privacy “AI off”, are
never shown. Secrets in output are redacted, every call lands in the audit log.

With confirmation, AI clients can also **control** tabs: `open_tab` opens a connection in a new tab, `send_input`
types text into a tab (a read-only command at the prompt runs directly, anything else asks first, passwords and control
characters are refused), `wait_tab` waits until the tab is back at the prompt, waits for input, shows a text or goes quiet
(at most 10 minutes). `list_tabs` reports for each tab whether it is working, at the prompt or waiting.

```
claude mcp add sshtermy -- sshtermy mcp
```

Claude Desktop (`claude_desktop_config.json`): `{"mcpServers": {"sshtermy": {"command": "sshtermy", "args": ["mcp"]}}}`

### AI providers and fallback

- **Provider** in the AI settings (`s`): Spark / any OpenAI-compatible server (vLLM, SGLang, LiteLLM, LM Studio),
  Ollama, OpenAI or Claude (Anthropic Messages API). ←/→ switches and prefills address and model; Ctrl+L lists
  the provider's models, Ctrl+T tests.
- **Fallback providers** (settings → “Fallback providers”, or `r` in the AI status): up to three, tried in order
  when the endpoint does not answer. A failed endpoint is skipped for 5 minutes or until the background check
  reaches it again. The status dot turns yellow and shows “fallback: Claude” while a fallback answers.
- Cloud providers always need an API key; keys are stored encrypted like passwords.

### Faster and more focused AI

- **Every function has its own role:** ghost text, follow-up commands, goal mode, agent, plan, companion, explain,
  log diagnosis, report and “adapt for all” each send their own system prompt with their own token limit and temperature.
- **House rules** (AI settings → “House rules”, and per folder with `e` in the manager → “AI house rules”): free text
  that goes along with every AI task, e.g. “Debian 12, never suggest reboot”. Folder rules apply to the subfolders too.
  They never override the safety rules.
- **AI usage** (AI status, click the AI dot): tokens sent and received for today, 7 and 30 days, plus the tasks that used
  the most today. The numbers come from the server's answers; where it gives none (streams, some local servers), sshTermy
  estimates and marks it with `~`. With *Price/1M tokens* in the AI settings (e.g. `3 / 15`) the cost is shown next to it.
  Only on this computer, without any content.
- **Fast model** (AI settings): optionally a second, small model on the same endpoint for ghost text, follow-up commands
  and the companion; goal mode, agent, plan and diagnosis stay on the main model. If the fast model fails, the main model
  answers and the fast one is skipped for 5 minutes.
- **Quicker answers:** the fixed part of the request (system profile, recent commands, screen) comes first and what you
  just typed comes last, so vLLM, SGLang and Ollama can reuse their prefix cache. Ghost text sends only the last 25 screen
  lines, follow-ups 40. No new request while the shown suggestion still fits, and the same input within 3 minutes is answered
  from memory. Short answers ask reasoning models not to think long (Qwen, gpt-oss, OpenAI o/gpt-5, Ollama thinking models, Claude).
- **Reliable answers:** goal mode, agent and plan ask the server for exactly one JSON object (`response_format`, if the server knows it).
  With Claude the long system text is cached (prompt caching), newer Claude models get the right settings by themselves
  (no own temperature, little thinking for short answers), and a refusal by Claude's safety filter is reported as such.
  New AI setups start with `qwen3:8b` (Ollama), `gpt-5-mini` (OpenAI) or `claude-haiku-5-5`.
- **Kept warm:** while tabs are open, a one-token request every 4 minutes keeps your own model loaded (Ollama unloads
  after 5 minutes). Cloud providers are not pinged.
- **AI status** (click the dot) shows the response time per task (average and last), so you see what is slow.

### Error detection and session log

- **When is a command done?** After Enter, as soon as an empty prompt is back and the output settles. Its
  output is the text between the command line and the new prompt.
- **Exit code:** if the shell reports it via shell integration (OSC 133;D or 633;D, as in VS Code, WezTerm, iTerm2),
  the real code counts (130 = Ctrl+C is not a failure). For bash, e.g. this in `~/.bashrc` is enough:
  `PROMPT_COMMAND='printf "\033]133;D;%s\007" $?'"${PROMPT_COMMAND:+;$PROMPT_COMMAND}"`.
  Without shell integration sshTermy estimates from typical error messages in the last lines (`command not found`,
  `No such file`, `Permission denied`, `E: …`, `% Invalid input` on switches and more). This is only an offer, never a block.
- **Logs** are stored in `logs/` in the config folder (synced only with the archive switched on, see below), one file per session,
  AES-256-GCM with a key derived from the store key (HMAC-SHA256); the AAD binds format and file ID.
  Without an unlocked store no log is readable.
- **Not logged:** password inputs (they are not a command at the prompt and are not displayed) and commands with
  a **leading space** (like `HISTCONTROL=ignorespace`). Before saving, the same secret filter as for the AI removes
  tokens, `password=…`, `--password …` and private keys. Recording can be turned off entirely via the palette or `a` in the
  logs. The Markdown export (to `Downloads`) is plain text and only happens on request.

### Crash report

- If sshTermy crashes, it writes a plain-text report to `crash/` in the config folder: version, system and the
  stack trace. **Before saving**, all passwords, keys, passphrases and API keys from the store are removed
  verbatim, as are hosts, aliases, IP addresses, the home folder and typical patterns (`password=…`, `Bearer …`,
  private keys).
- **Crash protection:** an error in one part (reading an AI answer, parsing device output, the file view, a
  background task) no longer ends sshTermy and all your connections. The error is caught, a report is written,
  a message appears top right, and everything else keeps running. Only if errors pile up (more than 5 in a
  minute) does sshTermy end as before.
- A crash in the interface that cannot be caught: the terminal is restored and sshTermy asks whether to report it as a
  GitHub issue. A hard crash (the process ends immediately) is turned into a report after the next unlock and
  shown in a dialog (`g` = report as issue, `o` = open report).
- Nothing is sent automatically. The issue opens in the browser with the report pre-filled; you see everything
  before you submit. The last 10 reports are kept. Try it: `sshtermy -crash-test ui` or `cmd` (caught, sshTermy keeps running) or `fatal`.
- **Self-check** (palette › Help › Troubleshooting › “Self-check” or `sshtermy doctor`): data folder and permissions,
  vault, keychain, SSH agent, update signature, internet and clock (a wrong clock breaks one-time codes and
  certificates), crash reports and, in the app, the AI endpoint. `c` copies the result for a bug report.

### Auto-update

- Checks `releases/latest` of `db9979/sshtermy`, HTTPS to github.com only, redirects are checked.
- **SHA-256** from `checksums.txt` and **Ed25519 signature** `checksums.txt.sig` with a built-in public key. The signed
  file names its version (`# sshtermy v1.0.42`), so an older signed release cannot be passed off as a new one.
- Optionally a second, **quantum-safe signature** with ML-DSA-65 (FIPS 204, `checksums.txt.mldsa`). Builds with that
  key require both signatures; older apps keep checking Ed25519. Setup: [docs/signatur.md](docs/signatur.md).
- Every release also carries a **build provenance attestation** (`gh attestation verify sshtermy_linux_amd64 --repo db9979/sshtermy`)
  and a list of all built-in libraries (`sshtermy.sbom.cdx.json`, CycloneDX).
- A build without that key (self-built without `UPDATE_PUBKEY`) says so in the About dialog (F12) and asks before
  installing an update; `--update` prints a warning.
- Replacement: running file → `.old`, new one in its place (works on Windows too), cleaned up on the next start.
- **Mac app**: the update replaces the whole signed `sshTermy.app` from `sshtermy_macos_app.zip` (the old one waits
  hidden next to it as `.sshTermy.app.old` until the new version has run cleanly). Nothing is changed inside the app any
  more, so its signature stays valid and macOS keeps recognizing it for “Local Network”. After the update macOS itself
  reopens the app. Esc cancels a running download.
- **Local network on the Mac**: if macOS blocks sshTermy from the local network, connections fail with “no route to
  host”. sshTermy retries a few times (macOS refuses while its question is still open) and then says so in the tab;
  `o` opens System Settings › Privacy & Security › Local Network.

---

## Versioning and releases

- Version = `MAJOR.MINOR` from [`VERSION`](VERSION) + number of commits, e.g. `1.0.42`. **Every push to `main`
  counts up automatically** and creates a release (`.github/workflows/release.yml`) with all platforms,
  `checksums.txt` and signature. The app shows the version in the About dialog (F12), in the help (F1) and via `--version`.
- New major version: set `VERSION` to e.g. `1.1`.
- Create the signing key once:
  ```
  go run ./cmd/sshtermy-sign keygen
  ```
  Public key as repository **variable** `UPDATE_PUBKEY`, private key as **secret** `UPDATE_SIGNING_KEY`
  (Settings → Secrets and variables → Actions). Without a key the update only checks the SHA-256 sum.

## Development

```
make test         # go vet + tests
make bench        # performance: terminal throughput, memory per tab, manager with 500 connections
make loadtest     # load test: 1000 hosts (store, manager, palette, broadcast, sync, MCP)
make build        # bin/sshtermy
make dist         # all platforms to dist/ + checksums.txt
make fuzz         # fuzz tests for parsers of data from foreign devices (FUZZTIME=5m for longer)
make vuln         # known vulnerabilities in Go and the libraries (govulncheck)
make golden       # rewrite the screen tests after an intended UI change
make handout      # printable quick reference site/handout/*.pdf (Node + Playwright; content in tools/handout/content.mjs)
                  # TestHandoutKeysCurrent fails when keys or help change until this has run again
```

**Screen tests:** `internal/ui/golden_test.go` draws every view (manager, forms, dialogs, terminal with panels,
split view …) at a fixed size in German and English, as plain text without colors, and compares it with
`internal/ui/testdata/golden/*.txt`. It also checks that every screen fills the window exactly. After an
intended change run `make golden` and look at the diff of the `.txt` files before committing. On a merge
conflict in these files simply run `make golden` again after the merge. If CI fails, the job artifact
`golden-actual` contains the screens as they look now. New view: add a line to `goldenCases`.

**CI** runs the tests on Linux, Windows and macOS, plus the race detector, `govulncheck` and a short fuzz run.
Dependabot proposes library updates weekly. Signing updates (one-time setup): [docs/signatur.md](docs/signatur.md) (German).

**Interface texts** are written in German in the code and go through `i18n.T("…")` (formats: `i18n.F`, fixed
errors: `i18n.NewError`). Every new text needs an entry in `internal/i18n/en.go`; `go test ./internal/i18n`
reports missing entries and mismatched placeholders.

Test locally without a real server and without a GPU:

```
cd tools/dev/devsshd && go run .          # test SSH server on 127.0.0.1:2222 (any password)
python3 tools/dev/fakellm.py              # test LLM on 127.0.0.1:11434 (/v1/chat/completions)
SSHTERMY_HOME=/tmp/sth go run ./cmd/sshtermy
```

The terminal emulator is a patched copy in `third_party/vt` (faster scrolling, compact scrollback),
see `third_party/vt/README.sshtermy.md`.

## Next steps (suggestions)

1. Code signing of the `.exe` and macOS notarization: the release workflow is ready and signs as soon as the certificates
   are stored as secrets ([docs/codesignatur.md](docs/codesignatur.md), German).
2. macOS keychain as a second unlock path (like DPAPI on Windows).

## Relay: servers behind NAT/firewall

In short (details in [docs/vermittler.md](docs/vermittler.md), German):

```
# 1. on a reachable machine (VPS, Pi, NAS)
sshtermy relay start --url https://relay.example.org:8022
sshtermy relay code --anker             # line for a server
sshtermy relay code                     # line for sshTermy

# 2. on the server that should become reachable
sshtermy anchor koppeln 'https://relay.example.org:8022#termy=…&fp=…'
sshtermy anchor dienst | sudo tee /etc/systemd/system/sshtermy-anker.service
sudo systemctl enable --now sshtermy-anker
```

3. In sshTermy: Ctrl+Space → “Pair / manage relays”, paste the line. “Systems via relay” lists all servers with an
   online dot, ⏎ creates the connection or connects.

With the sync, your other computers know the relay (address, name, certificate) but not its device key: each computer
pairs itself and stays individually revocable on the relay. Under “Pair / manage relays” it shows up there as
“Pair (another computer fetches the code)”: a computer with admin rights fetches a pairing line at the next sync and
puts it encrypted into the sync, then the requesting computer pairs itself (both need to be running). Synced
connections via the relay then work right away, since the relay has the same ID everywhere.

The relay only passes encrypted bytes. The anchor reports the host key; if it does not match, sshTermy aborts.
Without a relay nothing changes.

## Sync between computers

Press **y** in the manager. The wizard only asks for what is needed and checks every entry live right away
(name, port, certificate, login, folder, write permission, existing sync file). If something fails, the line
below says what to do, e.g. where to enable WebDAV in DSM or QTS.

![Sync wizard](docs/bilder/en/13-sync.png)

| Location | What you enter | Notes |
|---|---|---|
| **Folder (cloud)** | a folder in OneDrive, Dropbox, iCloud Drive, the Nextcloud client, Syncthing or on a network drive | Cloud folders that are found are suggested. Conflict copies of the cloud service are merged automatically. |
| **NAS / WebDAV: Synology** | name/IP, user, password | Install the “WebDAV Server” package, enable HTTPS. sshTermy finds port 5006/5005 by itself. Folder e.g. `/home/sshtermy`. |
| **NAS / WebDAV: QNAP** | name/IP, user, password | Control Panel › Network & File Services › enable WebDAV. Ports 8081/443/8080/80 are tried. |
| **NAS / WebDAV: Nextcloud** | address, user, app password | The path `/remote.php/dav/files/<user>/` is built automatically. |
| **Other** | full WebDAV URL | any WebDAV server (Apache, nginx, rclone serve webdav …) |

Self-signed NAS certificates: sshTermy shows the SHA-256 fingerprint and, after your confirmation, remembers exactly
this certificate (pinning). If it changes later, the sync aborts with a warning.

**Security:** only the file `sshtermy-sync.vault` is synced. Before uploading it is encrypted with its own
sync key (AES-256-GCM), which is protected by your sync password (Argon2id). NAS and cloud never see
plain text, not even host names. The local store stays bound to each computer via master password/DPAPI as before;
you enter the sync password only once per computer during setup.

**Merging per entry:** every connection and every tunnel carries a change timestamp. When syncing, the newer change
wins per entry, deleted entries are remembered as tombstones (180 days), and “last used”
does not count as a change. This way changes on two computers are not lost as long as they affect different entries.
Syncing happens at start, a few seconds after every change and every 5 minutes; manually via the palette
(“Sync now”). All settings travel along: look, colors, icons, language, keys, AI, lock, notifications, monitoring
limits, danger check, paste preview, session logs, intro animation and so on. Your own command sets sync too; on another computer
a changed or new set only takes effect after you take it over there (Settings › Network devices › Command sets, `f`, with a diff), and a
set deleted on one computer is moved aside to `befehlssaetze/.geloescht` on the others. **Three levels:** keys,
shell, start folder and serial port can apply to all computers, to all computers with the same operating system
(synced) or to this computer only; the narrower level wins. Editor and the font size of the own window apply per
operating system (palette “Window: font size for this computer only” keeps it here). Phone notifications, security
check (including the NVD key), search engine, update channel, cross-check, command check, ghost text from history,
container alerts and “keep tab after exit” sync too; phone notifications are sent only by the computer where you set
them up (switchable to “all computers”). “Audit log on all computers in sync” turns the audit on everywhere; a sync
never turns it off silently. The sync never turns MCP access on by itself: the other computers offer it once as a
notification. Only computer-specific things stay local: DPAPI, the sync settings themselves, key file paths, paired
relays, team folder paths and the MCP server; debug log, mouse switch, panel layout, header command and everything
marked “this computer only” only take effect here but are stored in the computer profile (see below). Passwords in the OS keychain stay on each computer; only the switch
travels, and each computer asks once.
**Secrets only on request** (sync wizard, both off by default, apply to all computers): “Key files” embeds, before
each sync, the SSH keys that exist as a file on a computer; another computer uses its own file if it has one,
otherwise the key taken along. Switching it off removes those keys everywhere at the next sync, the path stays.
“Keychain” takes passwords and passphrases from the keychain along encrypted and stores them in each computer's own
keychain. Instead of taking a key along you can use **one key per computer**: if the key file is missing here, the
prompt offers “new key for this computer” (or `c` with “This computer only”); sshTermy generates it, logs in with the
server password, installs it and remembers it only here. Nerd Font icons sync too, but on another computer they only turn on after the
test, since the font may be missing there. Schedules sync per entry and run only on their computer. With “Command
history” (on by default) the favorite suggestions (F9) count the commands from all computers; each computer only
writes its own count. Below the form the wizard lists the computers in the sync with their last sync and what
travels or stays.

**Rollback protection:** The sync file carries a write counter (inside the encryption). Every computer remembers the
highest one it has seen and stops syncing with a notice if an older, validly encrypted file shows up, e.g. because
someone with access to the cloud folder or NAS put an old copy back to revive a replaced host key or a deleted
connection. If you restored an older file on purpose: open the sync wizard (y) and save.

**Archive (optional):** With the “Archive” switch in the sync wizard (y), the config backups of your switches (F6)
and the session logs also travel to your other computers. They are stored in the subfolder `sshtermy-archiv/` next to
the sync file, one encrypted file per backup or log (key derived from the sync key; the file name only shows kind and
day, no host names). Every file is written only once, so there are no conflicts. “Keep” (30, 90 or 365 days) sets how
long entries stay in the archive; local copies are kept. A deleted log also disappears on the other computers. Running
sessions go into the archive after they end; the log view shows which computer a log came from. Two more
switches also take the **goal history** (earlier goals from goal, agent and plan mode) and **recordings**
(`sshtermy-*.cast` in the downloads folder, up to 20 MB); both are off by default.

**Computer profile:** Whatever applies to one computer only (keys and values “this computer only”, panel layout,
header, own key paths, saved folders, open tabs) is stored encrypted in the sync file under that computer's name
(switch “Computer profile” in the wizard, on by default). It only takes effect there: if a computer is set up again
under the same name, its profile comes back with the first sync. Palette “Copy computer profile …” uses another
computer's profile as a template (without key paths, serial ports, saved folders and syslog). **Continue on another
computer:** palette “Open tabs from another computer …” opens the connections that were last open there and
re-attaches tmux/screen.
**Pair a new computer with a code:** on the computer with sync, palette “Pair a new computer (show code) …”; on the
new one “Pair this computer with the sync …” and type the code (e.g. `42-taube-kompass-ofen`). Both find each other on
the local network; from the code they derive a key with CPace (PAKE) plus ML-KEM-768 (post-quantum: a recording made
today cannot be decrypted later even with a quantum computer), and location, access and sync key travel over it
encrypted. Both computers need sshTermy from December 2026 or later. The code is valid for 10 minutes and exactly one try. The new computer then opens the sync wizard: check
the location (other operating system, other cloud path), Ctrl+S, done, without the sync password.

To try it without a NAS: `go run ./tools/dev/devdav` (http on port 5005) or `go run ./tools/dev/devdav -tls -addr 127.0.0.1:5006`
(self-signed), user `dominik`, password `nas-pw`.

## Sharing with the team

Ctrl+Space → “Share with the team”: choose connections (Space, `g` folder, `a` all), then password and options.
sshTermy writes an encrypted `.sshteam` file (Argon2id + AES-256-GCM, nothing readable without the password,
not even the sender). Jump hosts are added automatically; tunnels, runbooks and quick commands are optional.
**Never included:** passwords, embedded keys, passphrases, key paths outside `~/`, user names (optional),
learned rejected suggestions, AI and sync settings. Leave the password empty and sshTermy creates one.

The colleague uses Ctrl+Space → “Import team package”: file, password, target folder (default “Team”). A
preview shows new and updated entries. Importing the same package again updates the entries but keeps the
colleague's own passwords, keys and user names. For safety, new entries arrive without agent or X11
forwarding, without a local shell command and without a `cmd:` password source; turn those on yourself if needed. If the team changes the address of a connection that has your password, key or agent forwarding stored, sshTermy asks before using the new address.

### Team folders: kept up to date

When sharing, put the file into a folder everyone can reach (network drive, OneDrive or Teams folder) or enter an
https/WebDAV address (`https://user:password@nas:5006/team/acme.sshteam`) and turn on “Keep up to date”. sshTermy
then rewrites the file whenever the connections change (checked every minute). If you shared from a folder in the
manager, the whole folder is shared: new connections in it are included automatically.

Colleagues leave “Subscribe” on when importing. sshTermy then re-reads the file every 5 minutes and applies changes:
new connections are added, changed ones updated, and ones the sender deleted disappear here too. Their own
passwords, keys and user names stay. A package never removes protection: a “prod” tag or the device type
“network device” stays even if the sender removed it. Changed quick commands show the command on the first key
press and only run on the second; new or changed runbooks wait before any schedule runs them; tunnels from the
team never start by themselves. Ctrl+Space → “Team folders” shows the status, checks right away or ends a
subscription (the connections stay). Team folders sync too (including the team
password, encrypted): subscriptions then run on all your computers, and only the computer where you set up publishing
publishes (“Publish from here from now on” takes it over). If the shared folder lives elsewhere on another operating
system (OneDrive on Windows and macOS), “Location on this operating system …” sets the path for all computers with
that system; paths under the home folder work everywhere as `~/…` anyway.

## License

sshTermy is released under the [MIT License](LICENSE): you may use, copy, change and pass it on, also commercially,
as long as the copyright notice and the license text stay included. Idea: Dominik Bornhäußer.
Built-in fonts keep their own licenses (Cascadia Mono, Inter, Noto Emoji: SIL Open Font License; DejaVu: own license; see `internal/gui/fonts/`).
