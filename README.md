# SNI Wi-Fi: your FX Pak Pro / SD2SNES without the USB cable to the PC

**English** · [Français](README.fr.md)

### ⬇️ [Download SNI Wi-Fi (Windows and Linux)](https://github.com/JohnnyGretis/sni-wifi/releases/latest)

This is an unofficial fork of [SNI (Super Nintendo Interface)](https://github.com/alttpo/sni) that adds one
thing: it can reach an **FX Pak Pro / SD2SNES over your home network**, through an ESP32-S3
[sd2snes+ Link](https://sd2snes.ludufre.com/link/?lang=en). Your trackers and tools keep working with SNI as before.

**In short**

1. [Set up the cartridge and the Link](#setting-up-the-cartridge-and-the-link-once), including your Wi-Fi (only once).
2. [Run SNI Wi-Fi](#running-sni-wi-fi) on your PC (`sni.exe` on Windows, `./sni` on Linux).
3. [Open your application](#applications): tracker, file manager, etc.

**Contents:** [Two ways to connect](#two-ways-to-connect) · [What you need](#what-you-need) ·
[Setup](#setting-up-the-cartridge-and-the-link-once) · [Running](#running-sni-wi-fi) · [Applications](#applications) ·
[Troubleshooting](#troubleshooting) · [Safety](#safety) · [What was tested](#what-was-tested)

> [!NOTE]
> This project is not affiliated with or endorsed by the SNI authors or by the sd2snes+ Link project.
> Please report problems with the Wi-Fi driver [here](https://github.com/JohnnyGretis/sni-wifi/issues), not to them.

## Two ways to connect

| Connection | The path |
| --- | --- |
| 📶 **Wi-Fi** (new) | Your PC with SNI → your Wi-Fi network → sd2snes+ Link **plugged into the cartridge** |
| 🔌 **USB cable** (as before) | Your PC with SNI → USB cable → cartridge |

Use one at a time: the Link and the cable use the same port on the cartridge. With the cable, the cartridge shows up
as “FX Pak Pro USB (COM…)”. No setting to change.

**What about an ESP32 inside the cartridge?** Some people have started building mods that fit the ESP32 inside the
FX Pak, and there may one day be a revision with built-in Wi-Fi. Nothing official so far. These should work with this
SNI **if they speak the same protocol as the sd2snes+ Link**, but none has been tested.

> [!WARNING]
> Modifying your cartridge is **at your own risk**. The author of this project takes no responsibility for any damage,
> and a modification may void your warranty.

## What you need

| | |
| --- | --- |
| Cartridge | FX Pak Pro or SD2SNES with the [sd2snes+ firmware](https://github.com/ludufre/sd2snes) **3.0 or newer** |
| Board | **ESP32-S3 N16R8** with two USB-C ports |
| Power | 5 V USB charger (1 A recommended) with its cable |
| Cable | From the board to the cartridge (USB-C to micro-USB on the official photo) |
| Computer | Windows 64-bit, or Linux (experimental). Other systems: [build from source](https://github.com/JohnnyGretis/sni-wifi/blob/main/BUILD.md), untested |
| Network | A 2.4 GHz home Wi-Fi, with the PC on the same network |

## Setting up the cartridge and the Link (once)

> [!IMPORTANT]
> SNI never asks for your Wi-Fi. You enter your network name and password **in the Link (the ESP32-S3 board)**,
> from the console. Until that is done, SNI cannot find the cartridge over Wi-Fi.

This is a short version of the official sd2snes+ guides by [ludufre](https://github.com/ludufre/sd2snes).
**Follow them if anything differs:** [firmware](https://sd2snes.ludufre.com/?lang=en#comecar) ·
[Link installation, with photos](https://sd2snes.ludufre.com/link/install/?lang=en).

### 1. sd2snes+ firmware on the SD card

1. Back up your SD card.
2. Download the full package from the [sd2snes+ site](https://sd2snes.ludufre.com/?lang=en#downloads).
3. Copy **everything** in the zip to the root of the SD card, replacing files when asked. The site says your ROMs and
   saves stay.
4. Put the card back and turn the console on.

Some special-chip games also need BIOS files that you supply yourself: see the site.

### 2. Flash the ESP32-S3 board

Nothing to solder.

1. On a computer, open the [installer](https://sd2snes.ludufre.com/link/install/?lang=en) in Chrome, Edge or Opera
   and click **Connect and flash**.
2. Plug the board into the computer by its **COM** (or UART) port and choose the new port that appears.
3. Choose **Install sd2snes+ Link**. On a new board, tick **Erase device**. Click **Install** and wait.

No new port? Try another cable (some only charge) or install the board's USB driver. If it will not connect, hold
**BOOT**, press and release **RST**, release **BOOT**, and try again.

### 3. Plug it in

* The board's **USB** (OTG) port goes to the **cartridge's USB port**.
* The board's **COM** (UART) port goes to the **5 V charger**: this powers the Link.

### 4. Put your Wi-Fi in the Link

1. Turn the console on. In the sd2snes+ menu, press **X** and open **Main menu › Link › Wi-Fi**.
2. Choose **Look for networks** and select yours.
3. Type the password with the on-screen keyboard and confirm.
4. After a few seconds the screen shows the network, the **IP address** and the signal.

Good to know:

* The ESP32-S3 only connects to **2.4 GHz** Wi-Fi, not 5 GHz.
* Your computer must be on the **same home network** as the Link. Guest networks often block this.
* If the Link knows no network, after about 30 s it creates its own, named `sd2snes-XXXX`. Connect a phone to it and
  open `http://192.168.4.1` to set up your Wi-Fi.
* Keep the Link up to date, from the console: **Main menu › Link › Firmware updates**. With Link 1.1.0 or newer, reading
  the memory is much faster.

## Running SNI Wi-Fi

### Which file do I download?

On the [releases page](https://github.com/JohnnyGretis/sni-wifi/releases/latest):

| Your computer | File |
| --- | --- |
| **Windows** 64-bit | `sni-wifi-v0.1.4-windows-amd64.zip` |
| **Linux** PC with a desktop (experimental) | `sni-wifi-v0.1.4-linux-amd64.tar.xz` |
| **Linux** PC, terminal only (experimental) | `sni-wifi-v0.1.4-linux-amd64-notray.tar.xz` |
| **Linux** ARM 64-bit board, no file manager (experimental) | `sni-wifi-v0.1.4-linux-arm64.tar.xz` or `...-arm64-notray.tar.xz` |

Nothing to install: extract, then run `sni.exe` (Windows) or `./sni` (Linux).

### Windows

1. Extract the zip.
2. Close any other SNI or QUsb2Snes.
3. Run `sni.exe`. Windows may warn you because the program is not signed.
4. An icon appears near the clock. In its **Devices** menu, the cartridge shows up as
   `FX Pak Pro Wi-Fi (sd2snes.local:23074)`. Use **Refresh** if needed.

There is nothing to configure in SNI: it finds the Link by itself, usually in less than a second. After the console is
switched off and on, it comes back on its own after a short wait.

### Another name, or several consoles

With Link 1.2 or newer, the Link's web page lets you change its name (**Link's name on the network**). SNI finds every
Link by itself, whatever its name:

* **After a change of name**, there is nothing to do. If SNI is already open, wait about ten seconds. Only if you give
  a Link the old name of another one, choose the console again in your application.
* **Several consoles** all show up in the **Devices** menu. Give each Link its own name, to tell them apart, then choose
  the right one in your application. `send_file` does not let you choose, it takes the first one: use `manage_files`
  instead.
* **To use only one of them**, write its name in the [settings](#settings).

### The tray menu

Right-click the icon near the clock to see:

* a line about the connection (`Wi-Fi` or `USB`), with the cartridge's firmware and, over Wi-Fi, the Link's version;
* **Reset to menu** (Windows): goes back to the console's menu;
* **Reset game** (Windows): restarts the running game.

SNI asks before a reset: progress that is not saved is lost. When it finds more than one console, it also asks which
one. Both are greyed out when no console is found.

### SNI's windows

On Windows, SNI opens a small window:

* while a file is being sent: a progress bar, if sending takes more than a second;
* when it is done: **File sent**, or what went wrong and what to do;
* when the console stops answering, and when it is back. Over Wi-Fi, the window gives the name and the address of the
  Link, and SNI notices while an application uses the console.

> [!IMPORTANT]
> **Only one SNI can run at a time, and other programs ship their own, without Wi-Fi** (Archipelago, for example, can
> start it by itself). Start this one **first**. To check which one is running, right-click the tray icon: the top line
> of this one says **wifi**.

### Linux (experimental)

The `notray` builds have no icon near the clock: they run in a terminal.

```
tar xf sni-wifi-*-linux-amd64.tar.xz
cd sni-wifi-*-linux-amd64
./sni
```

Settings are in `~/.config/sni/config.yaml` (or `~/.sni` if that folder already exists). If the cartridge is not found,
give the Link's address: `SNI_FXPAKLINK_HOSTS=192.168.1.50:23074 ./sni` (use the address shown on the console).

On Ubuntu, `manage_files` may need two libraries: `sudo apt install libsm6 libice6`. Inside Ubuntu under Windows (WSL),
SNI cannot find the Link by itself, so give the address.

On Linux there is no progress bar, the messages are notifications, and the menu has no **Reset to menu** or **Reset
game**: use your application's reset.

These builds are new. The two `amd64` ones were run in Ubuntu 24.04 under Windows and on an Ubuntu 24.04 server
with no desktop. On the server, the `notray` build found the cartridge by its name, sent files and read them back
identical, and read memory. An earlier build also read and wrote memory during a game. The tray icon and its
notifications on a Linux desktop, ARM boards and the USB cable on Linux have not been tried.

## Applications

**Open `sni.exe` first, then your application. That's it.**

| Application | Setup |
| --- | --- |
| [PopTracker](https://github.com/black-sliver/PopTracker) (auto-tracking) | Nothing special |
| [EmoTracker](https://github.com/EmoTracker-Community/EmoTracker) (auto-tracking) | Provider **SNI**, Address Space **SnesABus**, Memory Mapping **Auto** ([details](#emotracker-settings)) |
| [Muffins ALttPR tracker](https://alttprtracker.mfns.dev/) (web, in Chrome, Edge, Firefox or Brave) | Keep Host `localhost` ([details](#muffins-tracker-settings)) |
| [LiveSplit](https://livesplit.org/) (autosplitter) | Nothing special |
| [Archipelago](https://archipelago.gg/) SNI Client | Use this `sni.exe` in Archipelago's `SNI` folder ([details](#archipelago)) |
| [samus.link](https://samus.link/) multiworld (*Super Metroid* and *A Link to the Past* combined) | Click **Connect** on your game's page ([details](#samuslink-multiworld)) |
| `manage_files` and `send_file` (included) | Nothing special |

These were tried on real hardware, on Windows. Other applications that work with SNI should work too, and you can use
several at the same time.

### EmoTracker settings

Start `sni.exe` first, then in EmoTracker's auto-tracking menu choose:

| Setting | Value |
| --- | --- |
| Provider | **SNI** |
| Device | **FX Pak Pro Wi-Fi** (`sd2snes.local:23074`, or the name of your Link); use **Refresh** if it is not listed |
| Address Space | **SnesABus** |
| Memory Mapping | **Auto** |

Then click **Start**. **Reset System** and **Reset to Menu** (back to the sd2snes menu) work from the same menu.

### Muffins tracker settings

Start `sni.exe` first, then open the tracker in **Chrome**, **Edge**, **Firefox** or **Brave**:

| Setting | Value |
| --- | --- |
| Autotracking | **Yes** |
| Host | `localhost` (the default) |
| Port | `23074` (the default) |

Then click **Launch Tracker**. The first time, your browser asks to “access other apps and services on this device”: click **Allow**, otherwise
the tracker cannot reach SNI. An **error** status usually means `sni.exe` is not running.

### Archipelago

Archipelago starts its own SNI, which has no Wi-Fi. Use this one instead, in either of two ways:

* start this `sni.exe` **before** the Archipelago SNI Client, or
* replace the `sni.exe` in Archipelago's `SNI` folder (usually `C:\ProgramData\Archipelago\SNI`) with this one. Keep a copy
  of the original first.

Then, in the SNI Client, type `/snes` **once** and wait: it attaches to the cartridge and, with an Archipelago ROM running,
recognizes it. Connect to your server as usual.

Tried with one *A Link to the Past* game for one player: the ROM was sent over Wi-Fi with `send_file`, the checks were
read during play, and an item sent by the server arrived in the game. Right after connecting, the client may print
`Error reading … received 0`; it reconnects by itself.

### samus.link (multiworld)

[samus.link](https://samus.link/) combines *Super Metroid* and *A Link to the Past* in one game, where several players
find items for each other. Its page looks for SNI by itself:

1. Start `sni.exe`.
2. On [samus.link](https://samus.link/configure), create a game with **Game mode** set to **Multiworld**, or open the link
   you were given. Click **Register** under your name, choose your own two ROMs, then **Download ROM**.
3. Send that ROM with `send_file`, and go to the file select screen in the game.
4. Back on the page, click **Connect**. If your browser asks for permission, click **Allow**. The page then shows
   **Multiworld session running**: keep it open while you play.
5. **Close the page when you stop playing that game.** While it is open, it keeps writing the items it received into the
   save memory of the console, whatever is running there. Another game's save could be damaged.

Tried by one person in a two-player game: one item was sent to the other player, then 95 items arrived at once, and none
was lost. Two consoles playing together have not been tried.

### Emulators

SNI works with an emulator too, as the original SNI does. Tried with **snes9x-rr** and an *A Link to the Past* web
tracker:

1. Start `sni.exe`, then open your game in snes9x-rr.
2. In the **Emulation** menu, untick **Pause When Inactive**. Otherwise the game stops as soon as you click elsewhere,
   and the tracker drops.
3. Choose **File › Lua Scripting › New Lua Script Window**, then **Browse**: pick `Connector.lua` in SNI's `lua` folder.
4. Click **Run**. SNI's tray menu then says `Emulator: Snes9x - connected`.

A paused game (with one of the emulator's menus open, for instance) cuts the connection. It comes back about ten
seconds after the game runs again.

**Reset game** stays greyed out with snes9x: use **File › Reset Game** in the emulator. With RetroArch, BizHawk or an
NWA emulator it should work when no console is found, but that has not been tried.

### Managing files

The download includes the [Super Nintendo File Manager](https://github.com/zig-for/snfm) (version 1.0.11), as official
SNI releases do. Start `sni.exe` first, and leave the console **on the menu** during transfers.

* `manage_files.exe`: browse the SD card, upload, download, rename, delete.
* `send_file.exe`: drag a ROM onto it to send it and start it.

**Sent files are checked:** SNI reads each file back from the card and compares it. It takes about twice as long
(about 18 seconds for a 4 MiB ROM). If the file did not arrive intact, the transfer fails: send it again.

**Moving files:** the Link cannot move a file to another folder. Drag it to your computer, then from the computer into
the folder, and delete the old one.

See `snfm_user_manual.md` in the download.

## Troubleshooting

| Problem | What to check |
| --- | --- |
| The cartridge does not appear | Console on, Link powered, and on the same network as the PC |
| It worked before and is gone | Another SNI may have started instead: look for **wifi** at the top of the tray menu, quit it and start this one |
| Still nothing | On Windows, in PowerShell: `Test-NetConnection sd2snes.local -Port 23074` (with the name of your Link, if you changed it). If it fails, [set the IP address](#settings) shown on the console |
| `sni.exe` says it cannot start | Another SNI is already running |
| Writing to memory during a game fails | It needs a running game without an enhancement chip, or a DSP game |
| Sending a ROM fails, or SNI says "Turn off the Link's radio" | The Link refuses files while its radio plays. Turn the radio off. If it is still refused, switch the console off and on |
| SNI says the file on the card differs, or could not be checked | Send it again, with the Link's radio off. If it keeps happening, check the SD card |
| No notification appears | Windows "Do not disturb" hides them (a moon or "zz" icon near the clock) |

Logs are in `%LOCALAPPDATA%\sni` on Windows and `~/.config/sni` on Linux. Attach them when you [report a problem](https://github.com/JohnnyGretis/sni-wifi/issues).

### Settings

Optional. In `%LOCALAPPDATA%\sni\config.yaml` (Linux: `~/.config/sni/config.yaml`). Restart SNI after a change.

```yaml
# sd2snes.local:23074 (the default): SNI finds every Link by itself, whatever its name
# anything else: SNI uses only what is written here, names or IP addresses, separated by commas
fxpaklink_hosts: 192.168.1.50:23074
# turn the Wi-Fi driver off
fxpaklink_disable: false
# false: do not read sent files back to check them (faster transfers)
fxpaklink_verify_files: true
```

The environment variables `SNI_FXPAKLINK_HOSTS`, `SNI_FXPAKLINK_DISABLE` and `SNI_FXPAKLINK_VERIFY_FILES` do the
same.

## Safety

> [!WARNING]
> The Link has **no password**. Any device on your network can read and write your console's memory and SD card
> through it. Use it only on a network you trust and never forward its ports to the internet.

* Back up your SD card, especially your saves, before relying on file transfers.
* Do not transfer files while a game is running.
* The software is provided as is, without warranty (see the [license](LICENSE)).

## What was tested

Hardware used: sd2snes Mk.III, which is the FX Pak Pro (the same device under two names), firmware 3.0.1 to 3.1 and
the beta 3.2b6, Link 1.0.0 to 1.1.0 and the beta 1.2b6, Windows 11. The list below is for Windows; for Linux, see
[Linux](#linux-experimental). Not tried yet: the older sd2snes Mk.II. Reports from other setups are welcome in the
[issues](https://github.com/JohnnyGretis/sni-wifi/issues).

A whole two-hour game of *A Link to the Past* (a randomizer with MSU-1 music) was played over Wi-Fi with EmoTracker,
LiveSplit and an OBS overlay connected at the same time, through Link 1.1.0. A read usually took about 10 ms, the game
stayed at 60 frames per second, and LiveSplit stopped by itself at the end. Now and then there is a pause of about half
a second; once, everything waited 2 s, then went on by itself. A whole 4 MiB ROM read back from the cartridge was
identical to the file.

Reading all 128 KiB of work RAM took about 0.5 s. A 2 MiB file was sent at about 600 KiB/s and read back, identical,
at about 550 KiB/s; speed depends on your Wi-Fi.

<details>
<summary>Detailed list</summary>

| Function | Automated tests (simulated link) | Real hardware |
| --- | --- | --- |
| Detection, device information | yes | yes |
| Memory reads | yes | yes |
| Directory listing | yes | yes |
| File upload and download (with `manage_files`) | yes | yes |
| Create folders, rename, remove | yes | yes |
| Boot, reset, menu | yes | yes |
| Send and boot a ROM with `send_file` | not covered | yes |
| Memory writes during a game (WRAM) | yes | yes |
| Save RAM writes | yes | yes |
| SNI gRPC and usb2snes interfaces | usb2snes only: memory writes and uploads | yes |
| Several applications at the same time (tracker, autosplitter, overlay) | yes | yes |
| Archipelago SNI Client (*A Link to the Past*, one and two players): checks read, items sent and received | not covered | yes |
| samus.link multiworld (one person in a two-player game): items sent and received | not covered | yes |
| Link with another name, several Links at the same time | yes | one real Link: with another name, and next to two simulated ones |
| Reconnects after the console is switched off and on | dropped connection only | yes, after a short wait |
| Link unplugged during a game, then plugged back | silent link | yes: reads fail after 5 s, everything resumes about 13 s after the Link is back on Wi-Fi |
| Notifications (file refused, console lost and found) | yes | yes |
| The original USB connection (detection, memory, files) | not covered | yes |
| Move to another folder | refused | **not possible** |

</details>

## For developers

The driver lives in `devices/snes/drivers/fxpaklink`, with its
[documentation](https://github.com/JohnnyGretis/sni-wifi/blob/main/devices/snes/drivers/fxpaklink/README.md) and tests:

```
go test ./devices/snes/drivers/fxpaklink/
```

The original SNI manual, including the gRPC and usb2snes interfaces, is in [README.sni.md](README.sni.md).

## Credits

* [SNI](https://github.com/alttpo/sni) by jsd1982 and the ALttPO contributors, which does all the real work.
* [Super Nintendo File Manager](https://github.com/zig-for/snfm) by zig-for (MIT), included unmodified in the download.
* [sd2snes+ and the sd2snes+ Link](https://sd2snes.ludufre.com/?lang=en) by ludufre.
* [sd2snes](https://github.com/mrehkopf/sd2snes) by mrehkopf.

The Wi-Fi driver was written with the help of Claude (Anthropic).

## License

[MIT](LICENSE), as SNI.
