<div align="center">
  <img src="docs/screenshots/icon.png" width="128" alt="Moniflip icon" />
  <h1>Moniflip</h1>
  <p><strong>Flip your monitors to another computer in one click.</strong></p>
  <p>A menu-bar utility that switches monitor inputs over DDC/CI — no KVM, no cable swapping, no on-screen menus.</p>
  <p><a href="README.md">简体中文</a> · English</p>
</div>

<p align="center"><img src="docs/screenshots/panel-en.png" width="720" alt="The Moniflip panel in light and dark mode" /></p>

## Features

- **One-click switching**: the panel shows which computer each monitor is on; click a computer name to flip one monitor, or the main button to flip them all. Global shortcuts too.
- **Install on one side**: most monitors take commands from a computer they aren't showing; if yours don't, install Moniflip on both.
- **Verified**: Moniflip reads the input back and tells you why when a monitor jumps back to its previous input.
- **Apple Home**: scan a code to add it to the Home app, then switch with Siri, scenes, automations and accessory buttons.
- **Knows your monitors**: the input choices come from the monitor itself, and Moniflip can read one that isn't listed. Recognizes brands such as Dell, LG, Samsung, ASUS, Lenovo, HP, Xiaomi and Huawei.
- **Command line and links**: `moniflip switch PC`, `moniflip://switch?to=PC` — for Stream Deck, Shortcuts and scripts.
- English and Chinese, automatic updates. No account, no data collection.

## Requirements

- A Mac with Apple silicon (macOS 13 or later), or Windows 10/11 (x64).
- DDC/CI turned on in the monitor's menu (usually on by default). On a Mac, use USB-C, Thunderbolt or DisplayPort; the built-in HDMI port of M1/M2 Macs isn't supported yet.

## Install

Download from [Releases](https://github.com/qzz0518/Moniflip/releases/latest): on macOS, open the `.dmg` and drag Moniflip to Applications (notarized by Apple); on Windows, run the `.exe` with `Setup` in its name. The installer isn't code-signed yet; if SmartScreen stops it, choose **More info → Run anyway**.

## Getting started

<p align="center"><img src="docs/screenshots/settings-en.png" width="720" alt="The Inputs page of Moniflip Settings" /></p>

1. Click Moniflip in the menu bar (or notification area) to open the panel, then the gear to open Settings.
2. Under **Computers**, name your computers and check that **This Computer** is the one you're on.
3. Under **Inputs**, choose the input each computer uses on every monitor.
4. Back in the panel, click a computer name on a card to flip that monitor, or the main button to flip them all.

Record shortcuts under **Shortcuts**. Turn on Apple Home under **Apple Home** and scan the code with the Home app on your iPhone; the computer running Moniflip must stay awake and on the same network as the iPhone.

## Command line and links

```sh
moniflip list [--json]                # list monitors and their current input
moniflip switch <computer> [monitor]  # flip to that computer
moniflip diagnose                     # print diagnostics
```

On macOS the program is `/Applications/Moniflip.app/Contents/MacOS/Moniflip`. Links work too: `moniflip://switch?to=PC`, plus `&monitor=<name>` to flip only the matching monitors.

## Troubleshooting

- **Nothing happens**: turn on DDC/CI in the monitor's menu.
- **The monitor flips back**: the target computer is asleep or that input has no signal. Wake it first, or turn off automatic input selection in the monitor's menu.
- **No monitors found**: DisplayLink docks, most KVMs and some adapters don't pass DDC/CI; try a direct cable.
- **Can't switch back**: some monitors only listen to the computer they're showing; install Moniflip on both.
- **Windows**: use the "Extend" display mode.

Still stuck? Please [file a monitor report](https://github.com/qzz0518/Moniflip/issues/new?template=monitor-report.yml) with Settings → General → Diagnostics (monitor serial numbers are masked).

## Contributing

- Building from source: see [CONTRIBUTING.md](CONTRIBUTING.md)
- [Follow @zerah_eth on X](https://x.com/zerah_eth)

The DDC/CI code follows [m1ddc](https://github.com/waydabber/m1ddc) and [MonitorControl](https://github.com/MonitorControl/MonitorControl); the interface is built with [MyGo](https://github.com/egoist/mygo), and Apple Home support comes from [hap](https://github.com/brutella/hap). See [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md).

## License

[MIT](LICENSE)
