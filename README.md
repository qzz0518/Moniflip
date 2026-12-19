<div align="center">
  <img src="docs/screenshots/icon.png" width="128" alt="Moniflip 图标" />
  <h1>Moniflip</h1>
  <p><strong>一键把显示器切到另一台电脑。</strong></p>
  <p>状态栏小工具，经 DDC/CI 切换显示器输入源：不用 KVM，不用拔线，也不用翻显示器菜单。</p>
  <p>简体中文 · <a href="README_EN.md">English</a></p>
</div>

<p align="center"><img src="docs/screenshots/panel-zh.png" width="720" alt="Moniflip 面板（浅色与深色）" /></p>

## 功能

- **一键切换**：面板显示每台显示器此刻在哪台电脑上，点电脑名切单台，点主按钮一起切；也能设全局快捷键。
- **装一边就能来回切**：多数显示器在显示别的电脑时仍接受指令；不行的话两台电脑各装一个。
- **切完会确认**：回读当前输入，显示器自己跳回原来的口时会说明原因。
- **Apple 家庭**：扫码加入“家庭” App，用 Siri、场景、自动化和配件按钮切换。
- **认得出你的显示器**：接口选项读自显示器本身，列表里没有的口可以让 Moniflip 读出来；认得出 Dell、LG、三星、华硕、联想、惠普、小米、华为等品牌。
- **命令行与链接**：`moniflip switch PC`、`moniflip://switch?to=PC`，可接 Stream Deck、快捷指令和脚本。
- 中英文界面，自动更新。不用注册，不收集任何数据。

## 系统要求

- Apple 芯片的 Mac（macOS 13 及以上），或 Windows 10/11（x64）。
- 显示器菜单里开启 DDC/CI（通常默认开启）。Mac 上请接 USB-C、雷电或 DisplayPort，M1/M2 自带的 HDMI 口暂不支持。

## 安装

在 [Releases](https://github.com/qzz0518/Moniflip/releases/latest) 下载：macOS 打开 `.dmg`，把 Moniflip 拖进“应用程序”（已经 Apple 公证）；Windows 运行名字带 `Setup` 的 `.exe`，安装包暂未签名，SmartScreen 拦截时点“更多信息 → 仍要运行”。

## 上手

<p align="center"><img src="docs/screenshots/settings-zh.png" width="720" alt="Moniflip 设置窗口的接线页" /></p>

1. 点状态栏（或托盘）里的 Moniflip 图标打开面板，点齿轮打开设置。
2. 在 **电脑** 里给电脑起名，确认标着“本机”的就是这台。
3. 在 **接线** 里为每台显示器选好各台电脑接的口。
4. 回到面板，点卡片上的电脑名切单台，或点主按钮一起切。

快捷键在 **快捷键** 里录制。Apple 家庭在 **Apple 家庭** 里打开，用 iPhone 的“家庭” App 扫码添加；运行 Moniflip 的电脑要保持唤醒，并和 iPhone 在同一网络。

## 命令行与链接

```sh
moniflip list [--json]             # 列出显示器和当前输入
moniflip switch <电脑> [显示器]    # 切到这台电脑
moniflip diagnose                  # 输出诊断信息
```

macOS 上的程序是 `/Applications/Moniflip.app/Contents/MacOS/Moniflip`。也可以打开链接 `moniflip://switch?to=PC`，加 `&monitor=<名称>` 只切匹配的显示器。

## 排障

- **没反应**：在显示器菜单里开启 DDC/CI。
- **切过去又跳回来**：目标电脑在睡眠，或那个口没有信号。先唤醒它，或在显示器菜单里关掉自动选择输入。
- **检测不到显示器**：DisplayLink 扩展坞、多数 KVM 和部分转接头不传 DDC/CI，换直连线试试。
- **切不回来**：有的显示器只听正在显示的那台电脑，两台各装一个 Moniflip。
- **Windows**：请用“扩展”显示模式。

还是不行，欢迎[提交显示器报告](https://github.com/qzz0518/Moniflip/issues/new?template=monitor-report.yml)，附上 设置 → 通用 → 诊断信息（显示器序列号已打码）。

## 参与项目

- 从源码构建见 [CONTRIBUTING.md](CONTRIBUTING.md)
- [在 X 关注 @zerah_eth](https://x.com/zerah_eth)

DDC/CI 的实现参考了 [m1ddc](https://github.com/waydabber/m1ddc) 和 [MonitorControl](https://github.com/MonitorControl/MonitorControl)，界面基于 [MyGo](https://github.com/egoist/mygo)，Apple 家庭来自 [hap](https://github.com/brutella/hap)，详见 [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md)。

## 许可证

[MIT](LICENSE)
