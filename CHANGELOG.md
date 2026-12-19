# Changelog

## 0.1.6

### 中文

- 修复：在 macOS 上，界面语言选“跟随系统”时，中文系统也显示英文（0.1.4 起）（感谢 @viewhang）。

### English

- Fixed: on macOS, with App Language set to System, Moniflip showed English on a Chinese system (since 0.1.4) (thanks @viewhang).

## 0.1.5

### 中文

- 设置窗口重新设计：左边侧边栏分页（通用、电脑、接线、快捷键、Apple 家庭、关于），可以前进后退（⌘[ / ⌘]），窗口可以随意调整大小。
- 认得出显示器的品牌：接线页里，每台显示器的图上亮着 Dell、LG、三星、华硕、联想、惠普、小米、华为等品牌的标志；按屏幕比例画出带鱼屏，竖着放的显示器自动识别。
- 接线页每一行新增读取按钮：列表里没有对的口时，在显示器上按键切到那台电脑，再点读取，Moniflip 会记下显示器此刻的输入。
- 面板上的“设置接口”直接打开接线页。
- 诊断信息里加上显示器的厂商代码和型号代码。

### English

- Redesigned Settings: a sidebar of pages (General, Computers, Inputs, Shortcuts, Apple Home, About), back and forward (⌘[ / ⌘]), and a resizable window.
- Recognizes monitor brands: on the Inputs page, each monitor's picture shows its brand's logo, such as Dell, LG, Samsung, ASUS, Lenovo, HP, Xiaomi or Huawei; ultrawide monitors are drawn to scale, and rotated monitors are detected as portrait.
- A Read button on each row of Inputs: if the right input isn't listed, switch the monitor to that computer with its buttons, then click Read, and Moniflip remembers the monitor's current input.
- Set Inputs in the panel opens the Inputs page directly.
- Diagnostics include each monitor's vendor and product codes.

## 0.1.4

### 中文

- 将 MyGo 升级至 v0.11.1（Go 工具链要求同步至 1.27.3），获取最新的跨平台与原生界面修复。
- 发布脚本与贡献文档适配 MyGo v0.11 的安装包命名（`moniflip-<version>-arm64.dmg` 与 `moniflip-setup-<version>-amd64.exe`）。

### English

- Upgraded MyGo to v0.11.1 (Go 1.27.3 toolchain), picking up the latest cross-platform and native UI fixes.
- Updated the release script and contributing guide to match MyGo v0.11's installer filenames (`moniflip-<version>-arm64.dmg` and `moniflip-setup-<version>-amd64.exe`).

## 0.1.3

### 中文

- 修复：在 Windows 上，部分显示器无法切换输入、也读不到当前输入（感谢 @viewhang）。

### English

- Fixed: on Windows, some monitors could not be switched and their current input could not be read (thanks @viewhang).

## 0.1.2

### 中文

- 设置 → 通用 里加上作者的 X（@zerah_eth）和项目的 GitHub 链接。

### English

- Settings → General now links to the author on X (@zerah_eth) and to the project on GitHub.

## 0.1.1

### 中文

- Apple 家庭可以选择显示为 **开关**（新的默认）或 **电视**：在 设置 → Apple 家庭 → 在“家庭”中显示为 里选择。开关是每台电脑一个，打开哪个就切到哪台，场景、自动化和配件按钮都能用；只有两台电脑时，关掉一个也会切到另一台。
- 在 0.1.0 里已经打开 Apple 家庭的，升级后仍是电视。改成开关后，要在“家庭” App 里删掉原来的 Moniflip 再重新添加。
- “家庭”里的状态每 30 秒与显示器同步一次：用显示器按键或另一台电脑切换后，“家庭”最多 30 秒就会跟上，按钮和自动化不会一直按不动。
- 修复：改了电脑列表、关掉再打开 Apple 家庭后，“家庭”有时很久都找不到 Moniflip。

### English

- Apple Home: choose to show Moniflip as **Switches** (the new default) or a **TV**, in Settings → Apple Home → Show in Home as. Switches give each computer its own switch — turn one on to flip the monitors to that computer — and work in scenes, automations and with accessory buttons. With exactly two computers, turning a switch off also flips to the other one.
- If Apple Home was on in 0.1.0, Moniflip stays a TV after the update. To use switches, change it in Settings, then remove the old Moniflip in the Home app and add it again.
- Apple Home re-reads the monitors every 30 seconds: after a switch made with the monitor's buttons or from the other computer, Home catches up within 30 seconds, so buttons and automations don't stay stuck.
- Fixed: after changing the computers or turning Apple Home off and on, the Home app could take a long time to find Moniflip.

## 0.1.0

### 中文

- 首个公开版本。
- 给电脑命名（如“Mac”“PC”），为每台显示器记录各台电脑接在哪个接口；面板显示每台显示器当前在显示哪台电脑，可以把任意显示器切到任意电脑。
- 切换后回读当前输入源，识别切换失败和被显示器弹回原输入的情况。
- 全局快捷键：在任何地方一键把显示器切到指定电脑。
- 支持 Apple 家庭（HomeKit），扫描二维码即可添加，可在“家庭” App 中切换显示器。
- 命令行（`list`、`switch`、`diagnose`、`version`）和 `moniflip://switch?to=…` 链接，方便接 Stream Deck、快捷指令和脚本。
- 应用内自动更新。
- 中文与英文界面：默认跟随系统，可在 设置 → 通用 → 语言 中切换。

### English

- First public release.
- Name your computers (for example "Mac" and "PC") and set, for each monitor, which port each computer is plugged into. The panel shows which computer each monitor is showing and switches any monitor to any computer.
- Reads the input source back after switching, so failed switches and monitors that bounce back to the previous input are detected.
- Global shortcuts: flip the monitors to a computer from anywhere.
- Apple Home (HomeKit) support: add Moniflip by scanning a QR code and switch monitors from the Home app.
- Command line (`list`, `switch`, `diagnose`, `version`) and `moniflip://switch?to=…` links, for Stream Deck, Shortcuts and scripts.
- In-app automatic updates.
- Chinese and English interface: follows the system language, or choose one in Settings → General → Language.
