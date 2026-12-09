# SNI Wi-Fi: your FX Pak Pro / SD2SNES without the USB cable to the PC

**English** · [Français](README.fr.md)

This is an unofficial fork of [SNI (Super Nintendo Interface)](https://github.com/alttpo/sni) that adds one
thing: it can reach an **FX Pak Pro / SD2SNES over your local network**, through an ESP32-S3
[sd2snes+ Link](https://sd2snes.ludufre.com/link/).

Applications that already work with SNI keep working as they are.

**The USB cable still works.** This SNI keeps the original USB connection: plug in the cable instead of the Link
and the cartridge shows up as “FX Pak Pro USB (COM…)”. No setting to change.

```mermaid
flowchart LR
    A["Your applications<br/>(file manager, trackers, clients)"] --> B["SNI Wi-Fi<br/>on your PC"]
    B -- Wi-Fi --> C["sd2snes+ Link<br/>(ESP32-S3)"]
    C -- USB --> D["FX Pak Pro / SD2SNES<br/>in your console"]
```

> [!NOTE]
> This project is not affiliated with or endorsed by the SNI authors or by the sd2snes+ Link project.
> Please report problems with the Wi-Fi driver here, not to them.

## What you need

| | |
| --- | --- |
| Cartridge | FX Pak Pro or SD2SNES with the [sd2snes+ firmware](https://github.com/ludufre/sd2snes) 3.0 or newer |
| Wi-Fi link | ESP32-S3 N16R8 board flashed as a [sd2snes+ Link](https://sd2snes.ludufre.com/link/) |
| Computer | Windows (the provided download). Other systems: [build from source](BUILD.md), untested |

## Quick start

1. Set up the Link following [its own instructions](https://sd2snes.ludufre.com/link/), plug it into the
   cartridge's USB port and connect it to your Wi-Fi from the console menu.
2. Download the zip from the [Releases page](../../releases) and extract it.
3. Close any other SNI or QUsb2Snes that is running.
4. Run `sni.exe`. An icon appears near the clock, and the cartridge shows up as
   `FX Pak Pro Wi-Fi (sd2snes.local:23074)`.
5. Start your application.

There is nothing to configure: the Link is found by its name, `sd2snes.local`. The first detection can take a
few seconds.

### Managing files

As with official SNI releases, the download includes the [Super Nintendo File Manager](https://github.com/zig-for/snfm)
(version 1.0.11): `manage_files.exe` to browse the SD card and `send_file.exe` to send and start a ROM.
Start `sni.exe` first, then open them. Leave the console **on the menu** while transferring files.
See `snfm_user_manual.md` in the download.

### Using it with Archipelago

Archipelago ships its own `sni.exe`, without Wi-Fi support, and only one SNI can run at a time. Start this one
first, or close the other from its tray icon.

### Web trackers

A tracker that lets you set the host can also connect to the Link directly, without SNI. A page served over
`https://` can do that only in Chrome or Edge, after you allow access to the local network.

## What works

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
| Move to another folder | refused | **not possible**, see below |

**Moving files:** the Link does not allow moving a file to another folder, so dragging a file onto a folder in
`manage_files` fails. Drag it to your computer, then from the computer into the folder, and delete the old one.

Hardware used: sd2snes Mk.III, firmware 3.0.1, Link 1.0.0, Windows 11. Reading all 128 KiB of WRAM took about
0.5 s. A 2 MiB file was sent at about 600 KiB/s and read back, identical, at about 550 KiB/s; speed depends on
your Wi-Fi. Reports from other setups are welcome in the [issues](../../issues).

## Settings

Optional. In `%LOCALAPPDATA%\sni\config.yaml`:

```yaml
# use an IP address if your network does not resolve sd2snes.local; several entries can be comma separated
fxpaklink_hosts: 192.168.1.50:23074
# turn the Wi-Fi driver off
fxpaklink_disable: false
```

The environment variables `SNI_FXPAKLINK_HOSTS` and `SNI_FXPAKLINK_DISABLE` do the same.

## Troubleshooting

| Problem | What to check |
| --- | --- |
| The cartridge does not appear | Console on, Link powered and connected to the same network as the PC |
| Still nothing | In PowerShell: `Test-NetConnection sd2snes.local -Port 23074`. If it fails, set the IP address shown in the cartridge menu in `fxpaklink_hosts` |
| `sni.exe` says it cannot start | Another SNI is already running |
| Writing to WRAM fails | It needs a running game without an enhancement chip, or a DSP game |

Logs are in `%LOCALAPPDATA%\sni`.

## Safety

> [!WARNING]
> The Link has **no password**. Any device on your network can read and write your console's memory and SD card
> through it. Use it only on a network you trust and never forward its ports to the internet.

* Back up your SD card, especially your saves, before relying on file transfers.
* Do not transfer files while a game is running.
* The software is provided as is, without warranty (see the [license](LICENSE)).

## For developers

The driver lives in [`devices/snes/drivers/fxpaklink`](devices/snes/drivers/fxpaklink), with its
[documentation](devices/snes/drivers/fxpaklink/README.md) and tests:

```
go test ./devices/snes/drivers/fxpaklink/
```

The original SNI manual, including the gRPC and usb2snes interfaces, is in [README.sni.md](README.sni.md).

## Credits

* [SNI](https://github.com/alttpo/sni) by jsd1982 and the ALttPO contributors, which does all the real work.
* [Super Nintendo File Manager](https://github.com/zig-for/snfm) by zig-for (MIT), included unmodified in the download.
* [sd2snes+ and the sd2snes+ Link](https://sd2snes.ludufre.com/) by ludufre.
* [sd2snes](https://github.com/mrehkopf/sd2snes) by mrehkopf.

The Wi-Fi driver was written with the help of Claude (Anthropic).

## License

[MIT](LICENSE), as SNI.
