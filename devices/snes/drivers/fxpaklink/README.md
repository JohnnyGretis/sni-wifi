# FX Pak Pro / SD2SNES over Wi-Fi (`fxpaklink`)

An SNI driver that reaches the cartridge over the local network instead of a USB cable to the computer.
Applications that already talk to SNI (gRPC or usb2snes) need no change.

```
application -> SNI on your computer -> Wi-Fi -> link -> FX Pak Pro / SD2SNES
```

## What you need

* An FX Pak Pro or SD2SNES running a firmware that supports the link.
* A Wi-Fi link that serves the usb2snes WebSocket protocol. This driver was written for the
  [sd2snes+ Link](https://sd2snes.ludufre.com/link/) (ESP32-S3), an independent project not affiliated
  with SNI.

## Use

1. Plug the link into the cartridge's USB port, power it, and connect it to your Wi-Fi from the console.
2. Start SNI. The cartridge appears as `FX Pak Pro Wi-Fi (sd2snes.local:23074)`.

The driver asks the network itself for the `sd2snes.local` name (multicast DNS), which takes a fraction of a second. When nothing
answers, because of a firewall for instance, it asks the system too: the first detection can then take a few seconds.

## Configuration

In `config.yaml` (`%LOCALAPPDATA%\sni\` on Windows, `~/.config/sni/` on Linux), or as environment variables:

| Key | Environment variable | Default | Meaning |
| --- | --- | --- | --- |
| `fxpaklink_hosts` | `SNI_FXPAKLINK_HOSTS` | `sd2snes.local:23074` | Comma separated `host` or `host:port` list |
| `fxpaklink_disable` | `SNI_FXPAKLINK_DISABLE` | `false` | Turn the driver off |
| `fxpaklink_verify_files` | `SNI_FXPAKLINK_VERIFY_FILES` | `true` | Read each file sent to the card back and compare it (about twice as long) |

If your network does not resolve `.local` names, give the link's IP address:

```yaml
fxpaklink_hosts: 192.168.1.50:23074
```

## Supported

Memory read and write, device information, directory listing, creating folders, uploading, downloading,
renaming and removing files, booting a ROM, reset and reset to menu. Pause is not supported.

WRAM writes (`$F50000`-`$F6FFFF`) are done as the USB driver does them, by having the console run a copy
routine. They need a running game without an enhancement chip, or a DSP game.

## Tested

| Function | Fake link (unit tests) | Real hardware (sd2snes Mk.III, firmware 3.0.1, link 1.0.0) |
| --- | --- | --- |
| Detection, device information | yes | yes |
| Memory reads | yes | yes |
| Directory listing | yes | yes |
| File upload and download | yes | yes |
| Create folders, rename, remove | yes | yes |
| Boot, reset, menu | yes | yes |
| WRAM writes during a game | yes | yes |
| Save RAM writes | yes | yes |
| Reconnect after switching the console off and on | dropped connection only | yes |

On that hardware, reading all 128 KiB of WRAM took about 0.5 s, and a 2 MiB file was sent at about 600 KiB/s
and read back, identical, at about 550 KiB/s.

## Limits and safety

* Files cannot be moved to another folder: the link refuses it. Renaming within a folder works.
* **The link has no password.** Anyone on your network can read and write the console's memory and SD card
  through it. Use a network you trust and never forward its ports to the internet.
* Avoid file transfers while a game is running: the link's documentation warns that they interrupt MSU-1
  audio and that a save written under a running game gets overwritten.
* Transfers over Wi-Fi are slower than over USB.
* The link accepts only a few connections at once; the driver uses one.

## Français

Ce pilote permet à SNI de rejoindre une FX Pak Pro / SD2SNES par Wi-Fi, au moyen d'un
[sd2snes+ Link](https://sd2snes.ludufre.com/link/), au lieu d'un câble USB jusqu'à l'ordinateur.

1. Branchez le Link dans le port USB de la cartouche, alimentez-le et connectez-le au Wi-Fi depuis la console.
2. Lancez SNI : la cartouche apparaît sous `FX Pak Pro Wi-Fi`.

Si `sd2snes.local` n'est pas trouvé sur votre réseau, indiquez l'adresse IP du Link avec
`fxpaklink_hosts` dans `config.yaml`. Le Link n'a pas de mot de passe : utilisez-le seulement sur un réseau
de confiance.
