# SNI Wi-Fi: your FX Pak Pro / SD2SNES without the USB cable to the PC

**English** · [Français](README.fr.md)

### ⬇️ [Download SNI Wi-Fi for Windows](https://github.com/JohnnyGretis/sni-wifi/releases/latest)

This is an unofficial fork of [SNI (Super Nintendo Interface)](https://github.com/alttpo/sni) that adds one
thing: it can reach an **FX Pak Pro / SD2SNES over your home network**, through an ESP32-S3
[sd2snes+ Link](https://sd2snes.ludufre.com/link/?lang=en). Your trackers and tools keep working with SNI as before.

**In short**

1. [Set up the cartridge and the Link](#setting-up-the-cartridge-and-the-link-once), including your Wi-Fi (only once).
2. [Run `sni.exe`](#running-sni-wi-fi) on your PC.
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
| Computer | Windows 64-bit. Other systems: [build from source](https://github.com/JohnnyGretis/sni-wifi/blob/main/BUILD.md), untested |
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

## Running SNI Wi-Fi

1. [Download the zip](https://github.com/JohnnyGretis/sni-wifi/releases/latest) and extract it. Nothing to install.
2. Close any other SNI or QUsb2Snes.
3. Run `sni.exe`. Windows may warn you because the program is not signed.
4. An icon appears near the clock. In its **Devices** menu, the cartridge shows up as
   `FX Pak Pro Wi-Fi (sd2snes.local:23074)`. Use **Refresh** if needed.

There is nothing to configure in SNI: the Link is found by its name. The first detection can take a few seconds, and
after the console is switched off and on it comes back on its own after a short wait.

> [!IMPORTANT]
> **Only one SNI can run at a time, and other programs ship their own, without Wi-Fi** (Archipelago, for example, can
> start it by itself). Start this one **first**. To check which one is running, right-click the tray icon: the top line
> of this one says **wifi**.

## Applications

### Two ways: with SNI or without

| | **With SNI Wi-Fi** | **Without SNI** |
| --- | --- | --- |
| How | The application talks to `sni.exe` on your PC, which talks to the Link | The application talks straight to the Link |
| Start `sni.exe`? | **Yes**, first | No |
| Works with | PopTracker, EmoTracker, `manage_files`, `send_file`, Muffins | Web trackers that let you set the host, such as Muffins |
| Host to enter, if asked | `localhost` | The IP address shown on the console |

Without SNI, a web page served over `https://` can reach the Link only in Chrome or Edge, after you allow access to
the local network.

### Without SNI, step by step

Nothing to download on the PC. Example with the Muffins web tracker:

1. Set up the Link and its Wi-Fi ([once](#setting-up-the-cartridge-and-the-link-once)), then turn the console on.
2. Note the Link's **IP address**: in the sd2snes+ menu, press **X** and open **Main menu › Link › Wi-Fi**.
3. Start your game.
4. In **Chrome**, open the [Muffins tracker](https://alttprtracker.mfns.dev/).
5. Set **Autotracking** to **Yes**, **Host** to the IP address from step 2 (instead of `localhost`), and **Port** to
   `23074`.
6. Click **Launch Tracker**. If Chrome asks for access to your local network, click **Allow**.

The tracker then says it is connected to the SD2SNES, and should check your items as you find them.

* **Error status?** Check the IP address, and that the PC is on the same network as the Link. Firefox blocks this kind
  of connection: use Chrome.
* The IP address can change. In your router, you can reserve it for the Link so that it stays the same.

### Applications tried

| Application | Connects | Setup |
| --- | --- | --- |
| [PopTracker](https://github.com/black-sliver/PopTracker) (auto-tracking) | through SNI Wi-Fi | Start `sni.exe` first |
| [EmoTracker](https://github.com/EmoTracker-Community/EmoTracker) (auto-tracking) | through SNI Wi-Fi | Provider **SNI**, Address Space **SnesABus**, Memory Mapping **Auto** ([details](#emotracker-settings)) |
| [Muffins ALttPR tracker](https://alttprtracker.mfns.dev/) (web, in Chrome) | either way | **Host matters**, [see below](#muffins-tracker-settings) |
| `manage_files` and `send_file` (included) | through SNI Wi-Fi | Start `sni.exe` first |

These were tried on real hardware. Other applications that work with SNI should work too.

### EmoTracker settings

Start `sni.exe` first, then in EmoTracker's auto-tracking menu choose:

| Setting | Value |
| --- | --- |
| Provider | **SNI** |
| Device | **FX Pak Pro Wi-Fi** (`sd2snes.local:23074`); use **Refresh** if it is not listed |
| Address Space | **SnesABus** |
| Memory Mapping | **Auto** |

Then click **Start**. **Reset System** and **Reset to Menu** (back to the sd2snes menu) work from the same menu.

### Muffins tracker settings

Use **Chrome**, set **Autotracking** to **Yes** and **Port** to `23074`. The **Host** depends on how you connect:

| You want | Host | SNI |
| --- | --- | --- |
| Through SNI Wi-Fi | `localhost` (the default) | `sni.exe` must be **running** |
| Straight to the Link | the **IP address** shown on the console (`sd2snes.local` may work too) | not needed |

An **error** status with `localhost` usually means `sni.exe` is not running. If the browser asks for access to your
local network, allow it.

### Managing files

The download includes the [Super Nintendo File Manager](https://github.com/zig-for/snfm) (version 1.0.11), as official
SNI releases do. Start `sni.exe` first, and leave the console **on the menu** during transfers.

* `manage_files.exe`: browse the SD card, upload, download, rename, delete.
* `send_file.exe`: drag a ROM onto it to send it and start it.

**Moving files:** the Link cannot move a file to another folder. Drag it to your computer, then from the computer into
the folder, and delete the old one.

See `snfm_user_manual.md` in the download.

## Troubleshooting

| Problem | What to check |
| --- | --- |
| The cartridge does not appear | Console on, Link powered, and on the same network as the PC |
| It worked before and is gone | Another SNI may have started instead: look for **wifi** at the top of the tray menu, quit it and start this one |
| Still nothing | In PowerShell: `Test-NetConnection sd2snes.local -Port 23074`. If it fails, [set the IP address](#settings) shown on the console |
| `sni.exe` says it cannot start | Another SNI is already running |
| Writing to memory during a game fails | It needs a running game without an enhancement chip, or a DSP game |

Logs are in `%LOCALAPPDATA%\sni`. Attach them when you [report a problem](https://github.com/JohnnyGretis/sni-wifi/issues).

### Settings

Optional. In `%LOCALAPPDATA%\sni\config.yaml`:

```yaml
# use an IP address if your network does not resolve sd2snes.local; several entries can be comma separated
fxpaklink_hosts: 192.168.1.50:23074
# turn the Wi-Fi driver off
fxpaklink_disable: false
```

The environment variables `SNI_FXPAKLINK_HOSTS` and `SNI_FXPAKLINK_DISABLE` do the same.

## Safety

> [!WARNING]
> The Link has **no password**. Any device on your network can read and write your console's memory and SD card
> through it. Use it only on a network you trust and never forward its ports to the internet.

* Back up your SD card, especially your saves, before relying on file transfers.
* Do not transfer files while a game is running.
* The software is provided as is, without warranty (see the [license](LICENSE)).

## What was tested

Hardware used: sd2snes Mk.III, firmware 3.0.1, Link 1.0.0, Windows 11. Not tried yet: FX Pak Pro hardware, long play
sessions, Archipelago. Reports from other setups are welcome in the
[issues](https://github.com/JohnnyGretis/sni-wifi/issues).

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
| SNI gRPC and usb2snes interfaces | not covered | yes |
| Reconnects after the console is switched off and on | dropped connection only | yes, after a short wait |
| The original USB connection (detection, file listing) | not covered | yes |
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
