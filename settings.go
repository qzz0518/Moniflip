package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/skip2/go-qrcode"
)

// ── 窗口骨架 ──
//
// 设置窗口左边是侧边栏：显示器状态，下面按组排着各页，每页一枚彩色小方块图标；
// 右边顶栏有前进后退和页名，下面是这一页的设置。窗口可以随意拉大拉小，内容超出时这一页自己滚。

// 设置窗口的各页（Router 的路径）。
const (
	pageGeneral   = "/general"
	pageComputers = "/computers"
	pageInputs    = "/inputs"
	pageShortcuts = "/shortcuts"
	pageHome      = "/home"
	pageAbout     = "/about"
)

// pageGroups 是侧边栏的分组，组与组之间多留一点空。
var pageGroups = [][]string{{pageGeneral}, {pageComputers, pageInputs, pageShortcuts}, {pageHome}, {pageAbout}}

const (
	sidebarW = 212 // 侧边栏宽度
	toolbarH = 52  // 顶栏高度：macOS 的红绿灯在这一条里垂直居中
	contentW = 680 // 窗口拉得很宽时，设置内容最多这么宽
)

func pageTitle(path string) string {
	switch path {
	case pageComputers:
		return tr("电脑", "Computers")
	case pageInputs:
		return tr("接线", "Inputs")
	case pageShortcuts:
		return tr("快捷键", "Shortcuts")
	case pageHome:
		return tr("Apple 家庭", "Apple Home")
	case pageAbout:
		return tr("关于", "About")
	}
	return tr("通用", "General")
}

// pageIcon 是侧边栏里这一页的图标和它底下小方块的渐变（上、下）。
func pageIcon(path string) (*ui.SVG, ui.Color, ui.Color) {
	switch path {
	case pageComputers:
		return glyphLaptop, ui.Hex("#4da3ff"), ui.Hex("#1e6fe0")
	case pageInputs:
		return glyphPlug, ui.Hex("#8c87ff"), ui.Hex("#4b44d6")
	case pageShortcuts:
		return glyphCommand, ui.Hex("#ff8a65"), ui.Hex("#e5483a")
	case pageHome:
		return glyphHome, ui.Hex("#ffc24a"), ui.Hex("#f58700")
	case pageAbout:
		return glyphInfo, ui.Hex("#b4b8bf"), ui.Hex("#7c818a")
	}
	return glyphGear, ui.Hex("#9aa0aa"), ui.Hex("#5e636d")
}

// settingsNav 是设置窗口的分页和前进后退的历史（⌘[ 和 ⌘] 也走它），第一次用到时建。
func (p *panel) settingsNav() *ui.Router {
	if p.nav == nil {
		p.nav = ui.NewRouter(pageGeneral)
	}
	return p.nav
}

// openSettings 打开设置窗口并翻到 page；page 为 "" 时停在上次看的那页。
func (p *panel) openSettings(page string) {
	if nav := p.settingsNav(); page != "" && nav.Path() != page {
		nav.Push(page)
	}
	if p.OpenSettings != nil {
		p.OpenSettings()
	}
}

// settingsWindow 是独立的设置窗口。隐藏了标题栏：macOS 的红绿灯落在侧边栏左上角，
// Windows 的窗口按钮在顶栏右端（c.TitleBar 给出它们占的地方）。
func (p *panel) settingsWindow(c *ui.Context) {
	k := colors(c.Theme())
	nav := p.settingsNav()
	bar := c.TitleBar()
	ui.Row(c).Fill().AlignItems(ui.Stretch).Background(k.bg).TextColor(k.text).FontSize(13).Children(func() {
		p.sidebar(c.Key("side"), k, nav)
		ui.Box(c).Width(1).Background(k.line)
		ui.Column(c.Key("main")).Grow(1).MinWidth(0).Children(func() {
			p.toolbar(c, k, nav, bar)
			p.banner(c, k)
			nav.View(c, func(r *ui.Route) {
				path := pageGeneral
				for _, g := range pageGroups {
					for _, pg := range g {
						if r.Match(pg) {
							path = pg
						}
					}
				}
				r.Title(pageTitle(path))
				p.page(c, k, path)
			})
		})
	})
}

func (p *panel) sidebar(c *ui.Context, k palette, nav *ui.Router) {
	ui.Column(c).Width(sidebarW).Padding(toolbarH, 10, 12, 10).DragWindow().Children(func() {
		p.identity(c.Key("me"), k, nav)
		for i, g := range pageGroups {
			ui.Column(c.Key(i)).Gap(2).Margin(14, 0, 0, 0).Children(func() {
				for _, path := range g {
					sideRow(c.Key(path), k, nav, path)
				}
			})
		}
	})
}

// identity 在侧边栏顶上：App 图标和显示器此刻的状态，点一下去接线页。
func (p *panel) identity(c *ui.Context, k palette, nav *ui.Router) {
	online, offline := 0, 0
	for _, r := range p.Rows {
		if r.Online {
			online++
		} else {
			offline++
		}
	}
	dot, status := k.faint, tr("没有检测到显示器", "No monitors found")
	switch {
	case p.Loading && online == 0:
		status = tr("正在检测显示器…", "Detecting monitors…")
	case online > 0 && offline > 0:
		dot, status = k.ok, fmt.Sprintf(tr("%d 台在线 · %d 台离线", "%d online · %d offline"), online, offline)
	case online == 1:
		dot, status = k.ok, tr("1 台显示器在线", "1 monitor online")
	case online > 0:
		dot, status = k.ok, fmt.Sprintf(tr("%d 台显示器在线", "%d monitors online"), online)
	}
	b := ui.ButtonBase(c).Padding(6).Gap(10).Radius(9).Justify(ui.Start).Label("Moniflip · " + status).
		Tooltip(tr("查看接线", "Show Inputs"))
	if b.Hovered() {
		b.Background(k.text.Alpha(0.04))
	}
	b.Children(func() {
		appIcon(c, 34)
		ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
			ui.Text(c, "Moniflip").FontWeight(600).SingleLine()
			ui.Row(c).Gap(5).FontSize(11.5).TextColor(k.muted).Children(func() {
				ui.Box(c).Size(6, 6).Radius(3).Background(dot)
				ui.Text(c, status).SingleLine().MinWidth(0)
			})
		})
	})
	b.OnClick(func() { goTo(nav, pageInputs) })
}

func sideRow(c *ui.Context, k palette, nav *ui.Router, path string) {
	on := nav.Path() == path
	title := pageTitle(path)
	b := ui.ButtonBase(c).Height(32).Padding(0, 7).Gap(10).Radius(8).Justify(ui.Start).Label(title)
	weight := 500
	switch {
	case on:
		b.Background(k.text.Alpha(0.07)).Current(ui.CurrentPage)
		weight = 600
	case b.Hovered():
		b.Background(k.text.Alpha(0.035))
	}
	b.Children(func() {
		squircle(c, path, 20)
		ui.Text(c, title).FontWeight(weight).SingleLine().MinWidth(0)
	})
	b.OnClick(func() { goTo(nav, path) })
}

func goTo(nav *ui.Router, path string) {
	if nav.Path() != path {
		nav.Push(path)
	}
}

// squircle 是侧边栏的图标：带上下渐变的圆角小方块，白色线条图标，顶边一道亮光。
func squircle(c *ui.Context, path string, size float32) {
	ic, from, to := pageIcon(path)
	white := ui.RGB(255, 255, 255)
	ui.Row(c).Size(size, size).Radius(size*0.28).Justify(ui.Center).
		LinearGradient(ui.LinearGradient{From: from, To: to, Angle: 180}).
		InsetShadow(0, 0.5, 0, 0, white.Alpha(0.35)).TextColor(white).Children(func() {
		ui.Icon(c, ic).FontSize(size * 0.62)
	})
}

// toolbar 是右边的顶栏：前进后退、页名和“Moniflip 设置”，空白处可以拖动窗口。
func (p *panel) toolbar(c *ui.Context, k palette, nav *ui.Router, bar ui.TitleBar) {
	ui.Row(c).Height(toolbarH).Padding(0, 20+bar.Right, 0, 16).Gap(12).DragWindow().Children(func() {
		ui.Row(c).Height(28).Padding(0, 2).Radius(14).Background(k.text.Alpha(0.05)).Children(func() {
			historyButton(c.Key("back"), k, iconBack, tr("后退", "Back"), nav.CanGoBack(), nav.Back)
			historyButton(c.Key("forward"), k, iconForward, tr("前进", "Forward"), nav.CanGoForward(), nav.Forward)
		})
		ui.Row(c).Gap(8).MinWidth(0).FontSize(15).Children(func() {
			ui.Text(c, pageTitle(nav.Path())).FontWeight(700).SingleLine()
			ui.Text(c, tr("Moniflip 设置", "Moniflip Settings")).FontWeight(600).TextColor(k.faint).SingleLine().MinWidth(0)
		})
	})
}

func historyButton(c *ui.Context, k palette, ic *ui.SVG, label string, can bool, fn func()) {
	b := ui.ButtonBase(c).Size(28, 24).Radius(12).Justify(ui.Center).TextColor(k.muted).Label(label).Tooltip(label).Disabled(!can)
	if can && b.Hovered() {
		b.Background(k.hover).TextColor(k.text)
	}
	b.Children(func() { ui.Icon(c, ic).FontSize(15) })
	b.OnClick(fn)
}

// banner 是出错时顶栏下的一条提示（比如快捷键被占用），可以关掉。
func (p *panel) banner(c *ui.Context, k palette) {
	if !p.NoticeError || p.Notice == "" {
		return
	}
	ui.Row(c.Key("notice")).Margin(0, 28, 8, 28).MaxWidth(contentW).Padding(7, 6, 7, 12).Gap(7).Radius(10).
		Background(k.bad.Alpha(0.1)).TextColor(k.bad).FontSize(12).Children(func() {
		ui.Icon(c, iconAlert).FontSize(14)
		ui.Text(c, p.Notice).Grow(1).MinWidth(0)
		x := iconButton(c.Key("close"), k).Size(22, 22).Radius(11).TextColor(k.bad).Label(tr("关闭提示", "Dismiss")).Tooltip(tr("关闭", "Dismiss"))
		x.Children(func() { ui.Icon(c, iconClose).FontSize(12) })
		x.OnClick(func() { p.Notice, p.NoticeError = "", false })
	})
}

// page 是一页设置：自己滚动，滚到顶栏下面时上沿淡出并画一条细线。
func (p *panel) page(c *ui.Context, k palette, path string) {
	sc := ui.Scroll(c.Key(path)).Grow(1).Padding(6, 28, 32, 28)
	st := ui.Local(sc, "scroll", func() ui.ScrollState { return ui.ScrollState{} })
	sc.TrackScroll(st).DrawOver(func(pt *ui.Painter, r ui.Rect) {
		if st.Y > 0.5 {
			pt.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 14}, ui.LinearGradient{From: k.bg, To: k.bg.Alpha(0), Angle: 180}, 0)
			pt.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, k.line, 0)
		}
	})
	sc.Children(func() {
		ui.Column(c).MaxWidth(contentW).Gap(24).Children(func() {
			switch path {
			case pageComputers:
				p.computersPage(c, k)
			case pageInputs:
				p.inputsPage(c, k)
			case pageShortcuts:
				p.shortcutsPage(c, k)
			case pageHome:
				p.homePage(c, k)
			case pageAbout:
				p.aboutPage(c, k)
			default:
				p.generalPage(c, k)
			}
		})
	})
}

// ── 积木：分组、卡片、行和行尾的控件 ──

// section 是一组设置：粗体小标题（可带一行说明），下面是它的卡片和脚注。
func section(c *ui.Context, k palette, title, sub string, body func()) {
	ui.Column(c).Gap(10).Children(func() {
		heading(c, k, title, sub)
		body()
	})
}

func heading(c *ui.Context, k palette, title, sub string) {
	ui.Column(c).Gap(2).Padding(0, 2).Children(func() {
		ui.Text(c, title).FontSize(13.5).FontWeight(700)
		if sub != "" {
			ui.Text(c, sub).FontSize(11.5).TextColor(k.muted)
		}
	})
}

// group 是一张圆角卡片，行与行之间一条左边缩进的细线；nil 的行跳过。
func group(c *ui.Context, k palette, rows ...func()) {
	e := ui.Column(c).Radius(12).Background(k.card)
	if k.dark {
		e.InsetShadow(0, 0, 0, 1, k.line)
	} else {
		e.Border(1, k.line)
	}
	e.Children(func() {
		n := 0
		for i, row := range rows {
			if row == nil {
				continue
			}
			if n > 0 {
				ui.Box(c.Key(fmt.Sprint("line", i))).Height(1).Margin(0, 0, 0, 14).Background(k.line)
			}
			n++
			row()
		}
	})
}

// row 是卡片里的一行：左边名字（可带一行说明），右边控件。
func row(c *ui.Context, k palette, title, sub string, control func()) ui.Element {
	r := ui.Row(c).MinHeight(44).Padding(9, 14).Gap(16)
	r.Children(func() {
		label(c, k, title, sub)
		if control != nil {
			control()
		}
	})
	return r
}

func label(c *ui.Context, k palette, title, sub string) {
	ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
		ui.Text(c, title)
		if sub != "" {
			ui.Text(c, sub).FontSize(11.5).TextColor(k.muted)
		}
	})
}

// toggleRow 是带开关的一行，整行都能点。
func toggleRow(c *ui.Context, k palette, on *bool, title, sub string) ui.Element {
	sw := ui.SwitchBase(c, on).MinHeight(44).Padding(9, 14).Gap(16).Label(title)
	sw.Children(func() {
		label(c, k, title, sub)
		toggle(c, k, *on, sw.Pressed())
	})
	return sw
}

// toggle 是开关的样子：胶囊形的轨道，药丸形的滑块，按下时滑块变宽。
func toggle(c *ui.Context, k palette, on, pressed bool) {
	w, x, bg := float32(24), float32(0), k.track
	if pressed {
		w = 27
	}
	if on {
		x, bg = 34-w, k.accent
	}
	track := ui.Box(c).Size(38, 20).Radius(10).Background(bg)
	x = track.Animate("x", x, 180*time.Millisecond)
	w = track.Animate("w", w, 120*time.Millisecond)
	track.Children(func() {
		ui.Box(c).Size(w, 16).Radius(8).Background(ui.RGB(255, 255, 255)).
			Shadow(0, 0.5, 1.5, 0, ui.RGBA(0, 0, 0, 0.2)).Absolute().Top(2).Left(2 + x)
	})
}

// pill 是行尾的胶囊按钮。
func pill(c *ui.Context, k palette) ui.Element {
	a := float32(0.07)
	if k.dark {
		a = 0.1
	}
	b := ui.ButtonBase(c).Height(28).Padding(0, 14).Gap(6).Radius(14).Justify(ui.Center).FontSize(12.5).FontWeight(500)
	switch {
	case b.Pressed():
		a *= 2.2
	case b.Hovered():
		a *= 1.6
	}
	return b.Background(k.text.Alpha(a))
}

// segments 是行尾的一组胶囊分段，选中的那段浮起来；各段至少一样宽，两种界面下都写得全。
// 返回这一帧是否点了某一段（点到的下标写回 *sel）。
func segments(c *ui.Context, k palette, sel *int, names []string, label string) bool {
	seg := ui.SegmentedBase(c, sel, len(names))
	track := seg.Track.Height(28).Padding(2).Radius(14).Background(k.text.Alpha(0.06)).Label(label)
	track.Children(func() {
		for j, name := range names {
			s := seg.Segment(j).Height(24).MinWidth(64).Padding(0, 12).Radius(12).Justify(ui.Center)
			ink, weight := k.muted, 500
			switch {
			case j == *sel:
				s.Background(k.knob)
				if !k.dark {
					s.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.12)).Shadow(0, 0, 0, 0.5, ui.RGBA(0, 0, 0, 0.06))
				}
				ink, weight = k.text, 600
			case s.Hovered():
				ink = k.text
			}
			s.Children(func() {
				ui.Text(c, name).FontSize(12).FontWeight(weight).TextColor(ink).SingleLine()
			})
		}
	})
	return track.Changed()
}

// footnote 是卡片下的一段说明，前面一个小圆圈 i。
func footnote(c *ui.Context, k palette, s string) {
	ui.Row(c).Gap(6).Padding(0, 2).AlignItems(ui.Start).FontSize(11.5).TextColor(k.muted).Children(func() {
		ui.Icon(c, iconInfo).FontSize(13).Margin(1, 0, 0, 0)
		ui.Text(c, s).Grow(1).MinWidth(0)
	})
}

// ── 通用 ──

func (p *panel) generalPage(c *ui.Context, k palette) {
	group(c, k, func() {
		ui.Row(c).Padding(14).Gap(12).Children(func() {
			appIcon(c, 40)
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, "Moniflip").FontSize(13.5).FontWeight(600)
				ui.Text(c, fmt.Sprintf(tr("版本 %s", "Version %s"), p.Version)).FontSize(11.5).TextColor(k.muted).FontFeatures("tnum")
			})
			b := pill(c.Key("update"), k)
			b.Children(func() { ui.Text(c, tr("检查更新", "Check for Updates")) })
			b.OnClick(func() {
				if p.CheckUpdate != nil {
					p.CheckUpdate()
				}
			})
		})
	})
	section(c, k, tr("启动", "Startup"), "", func() {
		group(c, k, func() {
			login := toggleRow(c.Key("login"), k, &p.OpenAtLogin, tr("开机时启动", "Open at Login"), "")
			if login.Changed() && p.SetLogin != nil {
				p.SetLogin(p.OpenAtLogin)
			}
		})
	})
	section(c, k, tr("语言", "Language"), "", func() {
		group(c, k, func() {
			row(c.Key("lang"), k, tr("界面语言", "App Language"), tr("立即生效，更新窗口下次启动时跟上。", "Applies at once; the update window follows at next launch."), func() {
				p.languagePicker(c.Key("pick"), k)
			})
		})
	})
	section(c, k, tr("反馈", "Feedback"), "", func() {
		group(c, k, func() {
			diag := ui.Row(c.Key("diag")).MinHeight(44).Padding(9, 14).Gap(16)
			copied := ui.Local(diag, "copied", func() bool { return false })
			diag.Children(func() {
				label(c, k, tr("诊断信息", "Diagnostics"), tr("反馈问题时附上，便于定位。显示器序列号会遮住大半。", "Attach it when reporting an issue. Monitor serial numbers are masked."))
				b := pill(c.Key("copy"), k).Label(tr("复制诊断信息", "Copy Diagnostics"))
				b.Children(func() {
					if *copied {
						ui.Icon(c, iconCheck).FontSize(13).TextColor(k.ok)
						ui.Text(c, tr("已复制", "Copied"))
						return
					}
					ui.Text(c, tr("复制", "Copy"))
				})
				b.OnClick(func() {
					if p.CopyDiagnostics != nil {
						p.CopyDiagnostics(func() { *copied = true })
					}
				})
			})
		})
	})
	group(c, k, func() {
		row(c.Key("quit"), k, tr("退出 Moniflip", "Quit Moniflip"), tr("快捷键、Apple 家庭和链接都会停用。", "Shortcuts, Apple Home and links stop working."), func() {
			b := pill(c.Key("quit"), k).Label(tr("退出", "Quit"))
			b.Children(func() { ui.Text(c, tr("退出", "Quit")) })
			b.OnClick(func() {
				if p.Quit != nil {
					p.Quit()
				}
			})
		})
	})
}

// languagePicker 是界面语言的分段。语言名用它自己的文字写，看不懂当前界面的人也认得出。
func (p *panel) languagePicker(c *ui.Context, k palette) {
	langs := []string{"", "zh", "en"} // 与 Language 的取值对应
	sel := max(slices.Index(langs, p.Language), 0)
	if segments(c, k, &sel, []string{tr("跟随系统", "System"), "简体中文", "English"}, tr("界面语言", "App Language")) && langs[sel] != p.Language {
		p.Language = langs[sel]
		if p.SetLanguage != nil {
			p.SetLanguage(p.Language)
		}
	}
}

// ── 电脑 ──

func (p *panel) computersPage(c *ui.Context, k palette) {
	section(c, k, tr("电脑", "Computers"),
		tr("标着“本机”的是运行这个 Moniflip 的电脑，主按钮据此决定把显示器切走还是切回来。", "This Computer is the one running this Moniflip; the main button uses it to decide whether to send monitors away or bring them back."),
		func() {
			var rows []func()
			for i := range p.Computers {
				rows = append(rows, func() { p.computerRow(c.Key(i), k, i) })
			}
			rows = append(rows, func() {
				add := ui.ButtonBase(c.Key("add")).MinHeight(44).Padding(0, 14).Gap(8).Justify(ui.Start).TextColor(k.accent).
					Radius(0, 0, 12, 12).Label(tr("添加电脑", "Add Computer"))
				if add.Hovered() {
					add.Background(k.hover)
				}
				add.Children(func() {
					ui.Icon(c, iconPlus).FontSize(15)
					ui.Text(c, tr("添加电脑", "Add Computer")).FontWeight(500)
				})
				add.OnClick(func() {
					if p.AddComputer != nil {
						p.AddComputer()
					}
				})
			})
			group(c, k, rows...)
			footnote(c, k, tr("点名字就能改。电脑名会出现在面板、快捷菜单和“家庭”里，也是命令行和 moniflip:// 链接里用的名字。",
				"Click a name to rename it. Names show in the panel, the menu and Home, and are what the command line and moniflip:// links use."))
		})
}

// computerRow 就地改名：输入框看着像一行字，回车或离开时才提交。
func (p *panel) computerRow(c *ui.Context, k palette, i int) {
	r := ui.Row(c).MinHeight(44).Padding(0, 14).Gap(10)
	hovered := r.Hovered()
	draft := ui.Local(r, "draft", func() string { return p.Computers[i] })
	was := ui.Local(r, "focused", func() bool { return false })
	r.Children(func() {
		ui.Icon(c, iconLaptop).FontSize(16).TextColor(k.muted)
		in := ui.TextInputBase(c.Key("name"), draft).Grow(1).MinWidth(0).Height(28).Padding(0, 6).
			Margin(0, 0, 0, -6).Radius(6).Placeholder(tr("电脑名", "Computer name")).Label(tr("电脑名", "Computer name")).Tooltip(tr("点击改名", "Click to rename"))
		focused := in.Focused()
		switch {
		case focused:
			in.Background(k.bg).InsetShadow(0, 0, 0, 1.5, k.accent)
		case in.Hovered():
			in.Background(k.hover)
		}
		if in.Submitted() || (*was && !focused) {
			p.rename(i, *draft)
		}
		*was = focused
		if !focused {
			*draft = p.Computers[i]
		}
		if i == p.Self {
			ui.Text(c, tr("本机", "This Computer")).FontSize(11).FontWeight(600).TextColor(k.accent).
				Padding(2, 8).Radius(9).Background(k.accent.Alpha(0.12)).Tooltip(tr("Moniflip 正运行在这台电脑上", "Moniflip is running on this computer"))
		} else if hovered {
			b := ui.ButtonBase(c.Key("self")).Height(22).Padding(0, 8).Radius(11).TextColor(k.muted).Label(tr("设为本机", "Set as This Computer"))
			if b.Hovered() {
				b.Background(k.hover).TextColor(k.text)
			}
			b.Children(func() { ui.Text(c, tr("设为本机", "Set as This Computer")).FontSize(11.5) })
			b.OnClick(func() {
				p.Self = i
				if p.Changed != nil {
					p.Changed()
				}
			})
		}
		if len(p.Computers) > 2 && i != p.Self {
			b := iconButton(c.Key("remove"), k).Size(24, 24).Radius(12).Margin(0, -5, 0, 0).Label(fmt.Sprintf(tr("移除 %s", "Remove %s"), p.Computers[i])).Tooltip(tr("移除", "Remove"))
			if b.Hovered() {
				b.TextColor(k.bad)
			}
			b.Children(func() { ui.Icon(c, iconMinus).FontSize(16) })
			b.OnClick(func() {
				if p.RemoveComputer != nil {
					p.RemoveComputer(i)
				}
			})
		}
	})
}

func (p *panel) rename(i int, name string) {
	name = strings.TrimSpace(name)
	if name == "" || name == p.Computers[i] {
		return
	}
	p.Computers[i] = name
	if p.RenameComputer != nil {
		p.RenameComputer(i, name)
	}
}

// ── 接线 ──

// inputsPage 每台显示器一组：组头是显示器和它此刻显示的电脑，下面每台电脑一行，选它接的口。
func (p *panel) inputsPage(c *ui.Context, k palette) {
	if len(p.Rows) == 0 {
		section(c, k, tr("接线", "Inputs"), "", func() {
			group(c, k, func() {
				row(c.Key("none"), k, tr("没有检测到显示器", "No monitors found"), tr("确认显示器已开启 DDC/CI，再重新检测。", "Make sure DDC/CI is turned on, then try again."), func() {
					b := pill(c.Key("retry"), k)
					b.Children(func() { ui.Text(c, tr("重新检测", "Try Again")) })
					b.OnClick(func() {
						if p.Refresh != nil {
							p.Refresh()
						}
					})
				})
			})
		})
		return
	}
	for i := range p.Rows {
		p.monitorWiring(c.Key(i), k, i)
	}
	footnote(c, k, tr("按显示器背面接口旁的标识选，可选的口读自显示器本身。列表里没有对的口时，在显示器上按键切到那台电脑，再点那一行的读取按钮，Moniflip 会记下显示器此刻的输入。",
		"Match the labels next to the monitor’s ports; the choices come from the monitor itself. If the right one isn’t listed, switch the monitor to that computer with its buttons, then click Read on that row: Moniflip remembers the monitor’s current input."))
}

func (p *panel) monitorWiring(c *ui.Context, k palette, i int) {
	row := &p.Rows[i]
	n := len(p.Computers)
	for len(row.Ports) < n {
		row.Ports = append(row.Ports, "")
	}
	status := tr("当前输入认不出来", "Current input not recognized")
	switch {
	case !row.Online:
		status = tr("离线，检测不到这台显示器", "Offline: this monitor isn’t detected")
	case row.Current >= 0 && row.Current < n:
		status = fmt.Sprintf(tr("正在显示 %s", "Showing %s"), p.Computers[row.Current])
	}
	// 卡片顶上是这台显示器的大图（屏幕上亮着品牌标志）和名字、状态，下面每台电脑一行选它接的口。
	rows := []func(){func() {
		ui.Row(c).Padding(12, 14).Gap(14).Children(func() {
			const scale = 1.9
			_, h := monitorSize(row.Portrait, row.Aspect)
			// 图的宽度按最宽的带鱼屏留，各台显示器的名字才对得齐
			ui.Box(c).Size(44*scale+8, (h+standH)*scale+6).Draw(func(pt *ui.Painter, r ui.Rect) {
				drawMonitor(pt, r, k, row.Portrait, row.Aspect, scale, brandOf(row.Vendor, row.Name), p.glyph(row))
			})
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, row.Name).FontSize(13.5).FontWeight(600).SingleLine()
				ui.Text(c, status).FontSize(11.5).TextColor(k.muted).SingleLine()
			})
		})
	}}
	for j, comp := range p.Computers {
		rows = append(rows, func() {
			ui.Row(c.Key(j)).MinHeight(44).Padding(0, 8, 0, 14).Gap(8).Children(func() {
				ui.Text(c, comp).Grow(1).MinWidth(0).SingleLine()
				if row.Online {
					p.readButton(c.Key("read"), k, i, j)
				}
				label := fmt.Sprintf(tr("%s 上 %s 的接口", "%s input for %s"), row.Name, comp)
				if portSelect(c.Key("port"), k, &row.Ports[j], row.Options, label) && p.Changed != nil {
					p.Changed()
				}
			})
		})
	}
	group(c, k, rows...)
}

// readButton 读显示器此刻的输入，记作这台电脑的口：选项里没有对的口时，在显示器上按键切到那台电脑再点它。
// 读的时候点的那个按钮转圈。
func (p *panel) readButton(c *ui.Context, k palette, i, j int) {
	row := &p.Rows[i]
	b := iconButton(c, k).Label(fmt.Sprintf(tr("把 %s 此刻的输入记作 %s 的接口", "Use the current input of %s for %s"), row.Name, p.Computers[j])).
		Tooltip(tr("读取显示器此刻的输入", "Read the monitor’s current input")).Disabled(row.Reading)
	mine := ui.Local(b, "mine", func() bool { return false })
	if !row.Reading {
		*mine = false
	}
	if !b.Hovered() {
		b.TextColor(k.faint)
	}
	b.Children(func() {
		if *mine {
			spinner(c, 13, k.muted)
			return
		}
		ui.Icon(c, iconMonitorDown).FontSize(15)
	})
	b.OnClick(func() {
		if p.ReadInput != nil && !row.Reading {
			*mine = true
			p.ReadInput(i, j)
		}
	})
}

// portSelect 是行尾的接口选择：当前的口加一枚圆形的上下箭头，点开是可选的口；没设置时是橙色的“未设置”。
func portSelect(c *ui.Context, k palette, value *string, options []string, label string) bool {
	sel := ui.SelectBase(c, value)
	// 至少一样宽、靠右排，各行左边的读取按钮才对得齐
	trig := sel.Trigger.Height(30).MinWidth(108).Padding(0, 4, 0, 12).Gap(8).Radius(15).Justify(ui.End).Disabled(len(options) == 0).Label(label)
	if trig.Hovered() {
		trig.Background(k.hover)
	}
	text, ink := *value, k.text
	if text == "" {
		text, ink = tr("未设置", "Not Set"), k.warn
	}
	trig.Children(func() {
		ui.Text(c, text).FontWeight(500).TextColor(ink).SingleLine()
		ui.Row(c).Size(22, 22).Radius(11).Justify(ui.Center).Background(k.text.Alpha(0.08)).Children(func() {
			ui.Icon(c, iconUpDown).FontSize(12).TextColor(k.muted)
		})
	})
	sel.Popup(func(panel ui.Element) {
		panel.Margin(4, 0, 0, 0).Padding(4).MinWidth(120).Radius(9).Background(k.menu).
			Border(1, k.line).Shadow(0, 6, 20, 0, ui.RGBA(0, 0, 0, 0.16))
		for _, o := range options {
			it := sel.Item(o).Gap(6).Padding(4, 10, 4, 6).Radius(5)
			if it.Highlighted() {
				it.Background(k.accent).TextColor(k.onAccent)
			}
			it.Children(func() {
				mark := ui.Icon(c, iconCheck).FontSize(12)
				if o != *value {
					mark.Opacity(0)
				}
				ui.Text(c, o)
			})
		}
	})
	return trig.Changed()
}

// ── 快捷键 ──

func (p *panel) shortcutsPage(c *ui.Context, k palette) {
	section(c, k, tr("全部切换", "Switch All"), tr("在任何地方按下，就把勾选的显示器一起切过去。", "Press from any app to switch the checked monitors together."), func() {
		var rows []func()
		for i, name := range p.Computers {
			rows = append(rows, func() {
				row(c.Key(i), k, fmt.Sprintf(tr("全部切到 %s", "Switch to %s"), name), "", func() { p.recorder(c.Key("rec"), k, i) })
			})
		}
		group(c, k, rows...)
		mods, del := tr("⌃、⌥、⌘", "⌃, ⌥ or ⌘"), "⌫"
		if !onMac {
			mods, del = tr("Ctrl、Alt、Win", "Ctrl, Alt or Win"), "Backspace"
		}
		footnote(c, k, fmt.Sprintf(tr("组合键要带 %[1]s 之一，或者用 F1–F12。录制时按 Esc 取消，按 %[2]s 清除。设置窗口开着时快捷键暂停。",
			"Include %[1]s, or use F1–F12. While recording, Esc cancels and %[2]s clears. Shortcuts pause while Settings is open."), mods, del))
	})
}

// recorder 是快捷键录制框：点一下进入录制，接住下一组按键；Esc 取消，⌫（Windows 上叫 Backspace）清除。
func (p *panel) recorder(c *ui.Context, k palette, i int) {
	acc := ""
	if i < len(p.Hotkeys) {
		acc = p.Hotkeys[i]
	}
	name := p.Computers[i]
	f := ui.Row(c).Width(176).Height(30).Padding(0, 4, 0, 12).Gap(4).Radius(15).Focusable().
		Role(ui.RoleButton).Label(fmt.Sprintf(tr("全部切到 %s 的快捷键", "Shortcut for Switch to %s"), name)).Value(hotkeyLabel(acc))
	rec := ui.Local(f, "rec", func() bool { return false })
	had := ui.Local(f, "focused", func() bool { return false })
	if f.Clicked() {
		*rec = !*rec
	} else if *rec && *had && !f.Focused() {
		*rec = false // 点到别处就算了
	}
	*had = f.Focused()
	f.HandleInput(func(ev ui.InputEvent) bool {
		if !*rec {
			if ev.Kind == ui.InputKeyDown && ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
				*rec = true
				return true
			}
			return false
		}
		switch ev.Kind {
		case ui.InputKeyDown:
		case ui.InputKeyUp, ui.InputText, ui.InputCompose:
			return true // 录制时按键不打字、不触发别的
		default:
			return false
		}
		switch {
		case ev.Repeat:
		case ev.Mods == 0 && ev.Key == ui.KeyEscape:
			*rec = false
		case ev.Mods == 0 && (ev.Key == ui.KeyBackspace || ev.Key == ui.KeyDelete):
			p.setHotkey(i, "")
			*rec = false
		case ev.Mods&^ui.Shift == 0 && ev.Key == ui.KeyTab:
			*rec = false
			return false // Tab 照常移走焦点
		default:
			if a := accelerator(ev); a != "" {
				p.setHotkey(i, a)
				*rec = false
			}
		}
		return true
	})
	switch {
	case *rec:
		del := "⌫"
		if !onMac {
			del = "Backspace"
		}
		f.Background(k.accent.Alpha(0.1)).InsetShadow(0, 0, 0, 1.5, k.accent).Tooltip(fmt.Sprintf(tr("Esc 取消，%s 清除", "Esc to cancel, %s to clear"), del))
	case f.Hovered():
		f.Background(k.text.Alpha(0.1))
	default:
		f.Background(k.text.Alpha(0.06))
	}
	f.Children(func() {
		switch {
		case *rec:
			held := heldLabel(c.Modifiers())
			if held == "" {
				held = tr("按下快捷键", "Type Shortcut")
			}
			ui.Text(c, held+"…").FontSize(12).FontWeight(500).TextColor(k.accent).SingleLine().Grow(1)
		case acc != "":
			ui.Text(c, hotkeyLabel(acc)).FontWeight(500).LetterSpacing(1).SingleLine().Grow(1)
			x := iconButton(c.Key("clear"), k).Size(22, 22).Radius(11).TextColor(k.faint).Label(tr("清除快捷键", "Clear Shortcut")).Tooltip(tr("清除", "Clear"))
			x.Children(func() { ui.Icon(c, iconClose).FontSize(12) })
			x.OnClick(func() { p.setHotkey(i, "") })
		default:
			ui.Text(c, tr("点击录制", "Record Shortcut")).FontSize(12).TextColor(k.muted).Grow(1)
		}
	})
}

// setHotkey 记下快捷键；同一组键原先给了别的电脑的，从那台上拿掉。
func (p *panel) setHotkey(i int, acc string) {
	for len(p.Hotkeys) < len(p.Computers) {
		p.Hotkeys = append(p.Hotkeys, "")
	}
	for j, a := range p.Hotkeys {
		if j != i && acc != "" && strings.EqualFold(a, acc) {
			p.Hotkeys[j] = ""
			if p.SetHotkey != nil {
				p.SetHotkey(j, "")
			}
		}
	}
	p.Hotkeys[i] = acc
	if p.SetHotkey != nil {
		p.SetHotkey(i, acc)
	}
}

// ── Apple 家庭 ──

func (p *panel) homePage(c *ui.Context, k palette) {
	group(c, k, func() {
		sw := ui.SwitchBase(c.Key("on"), &p.HomeKit).MinHeight(52).Padding(9, 14).Gap(16).Label(tr("加入 Apple 家庭", "Add to Apple Home"))
		sw.Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, tr("加入 Apple 家庭", "Add to Apple Home"))
				if p.HomeKit && p.HomeKitPaired {
					ui.Row(c).Gap(4).Children(func() {
						ui.Icon(c, iconDone).FontSize(12).TextColor(k.ok)
						ui.Text(c, tr("已添加到“家庭”", "Added to Home")).FontSize(11.5).TextColor(k.ok).NoWrap()
					})
					return
				}
				ui.Text(c, tr("用“家庭”App、Siri、场景和配件按钮切换显示器", "Switch monitors with the Home app, Siri, scenes and buttons")).FontSize(11.5).TextColor(k.muted)
			})
			toggle(c, k, p.HomeKit, sw.Pressed())
		})
		if sw.Changed() && p.SetHomeKit != nil {
			p.SetHomeKit(p.HomeKit)
		}
	}, p.homeKitAs(c, k))
	if !p.HomeKit {
		return
	}
	// 配对码只在等待配对时有用；配好以后收成开关下的一行状态。
	if !p.HomeKitPaired {
		section(c, k, tr("添加到“家庭”", "Add to Home"), tr("在 iPhone 的“家庭”App 里点“添加配件”，扫描二维码。", "In the Home app on iPhone, tap Add Accessory and scan the code."), func() {
			group(c, k, func() { p.pairing(c.Key("code"), k) })
		})
	}
	footnote(c, k, tr("换样子后 Moniflip 是一台新配件：要在“家庭”App 里删掉原来的 Moniflip 再重新添加，原来的场景和自动化也要重新设置。",
		"Changing how it shows makes Moniflip a new accessory: remove the old one in the Home app and add it again, then set up its scenes and automations again."))
}

// homeKitAs 是选在“家庭”里的样子的那一行（没打开 Apple 家庭时没有），说明随所选的样子变。
func (p *panel) homeKitAs(c *ui.Context, k palette) func() {
	if !p.HomeKit {
		return nil
	}
	return func() {
		kinds := []string{"switch", "tv"} // 与 HomeKitAs 的取值对应
		sel := max(slices.Index(kinds, p.HomeKitAs), 0)
		hint := tr("每台电脑一个开关，可用于场景、自动化和配件按钮", "One switch per computer, for scenes, automations and buttons")
		if sel == 1 {
			hint = tr("一台电视，输入源就是各台电脑，可以对 Siri 说“切换到 PC”", "A TV whose inputs are your computers; ask Siri to switch it")
		}
		row(c.Key("as"), k, tr("在“家庭”中显示为", "Show in Home as"), hint, func() {
			was := sel
			if segments(c.Key("pick"), k, &sel, []string{tr("开关", "Switches"), tr("电视", "TV")}, tr("显示为", "Show as")) && sel != was {
				if p.SetHomeKitAs != nil {
					p.SetHomeKitAs(kinds[sel])
				} else {
					p.HomeKitAs = kinds[sel]
				}
			}
		})
	}
}

// pairing 照 HomeKit 配对标签的样子：左边二维码，右边房子图标加八位配对码。
func (p *panel) pairing(c *ui.Context, k palette) {
	ui.Row(c).Padding(18, 14).Gap(24).Justify(ui.Center).Children(func() {
		if p.HomeKitCode == "" {
			ui.Row(c).Gap(6).Children(func() {
				spinner(c, 12, k.muted)
				ui.Text(c, tr("正在准备配对码…", "Preparing setup code…")).FontSize(12).TextColor(k.muted)
			})
			return
		}
		if qr := qrSVG(p.HomeKitSetup); qr != nil {
			// 白底留出静区，深色模式下也扫得出
			ui.Box(c).Padding(8).Radius(10).Background(ui.RGB(255, 255, 255)).Border(1, k.line).Children(func() {
				ui.Image(c, qr).Size(112, 112).Label(tr("配对二维码", "Setup QR code"))
			})
		}
		ui.Column(c).Gap(10).Children(func() {
			ui.Row(c).Gap(8).Padding(6, 14, 6, 10).Radius(9).Border(1.5, k.text).AlignSelf(ui.Start).Children(func() {
				ui.Icon(c, iconHome).FontSize(20)
				ui.Text(c, p.HomeKitCode).FontSize(20).FontWeight(600).FontFeatures("tnum").LetterSpacing(1.2).
					Label(fmt.Sprintf(tr("配对码 %s", "Setup code %s"), p.HomeKitCode))
			})
			ui.Text(c, tr("扫不了时点“更多选项…”，输入配对码", "Or tap More options… and enter the code")).FontSize(11.5).TextColor(k.muted).NoWrap()
			ui.Row(c).Gap(6).FontSize(12).Children(func() {
				dot := ui.Box(c).Size(7, 7).Radius(3.5).Background(k.warn)
				dot.Opacity(0.4 + 0.6*dot.Loop("wait", 1600*time.Millisecond, ui.Bounce(ui.EaseInOut)))
				ui.Text(c, tr("等待配对", "Waiting to pair")).TextColor(k.muted).NoWrap()
			})
		})
	})
}

// qrSVG 把文字画成二维码（不带白边，每个模块一个单位方块，同一行相连的并成一段），按文字缓存。
var qrCache struct {
	text string
	svg  *ui.SVG
}

func qrSVG(text string) *ui.SVG {
	if text == "" || text == qrCache.text {
		return qrCache.svg
	}
	q, err := qrcode.New(text, qrcode.Medium)
	if err != nil {
		return nil
	}
	q.DisableBorder = true
	bm := q.Bitmap()
	var d strings.Builder
	for y, row := range bm {
		for x := 0; x < len(row); x++ {
			if row[x] {
				x0 := x
				for x < len(row) && row[x] {
					x++
				}
				fmt.Fprintf(&d, "M%d %dh%dv1h-%dz", x0, y, x-x0, x-x0)
			}
		}
	}
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d"><path fill="#000" d="%s"/></svg>`, len(bm), len(bm), d.String())
	qrCache.text, qrCache.svg = text, ui.MustParseSVG([]byte(svg))
	return qrCache.svg
}

// ── 关于 ──

func (p *panel) aboutPage(c *ui.Context, k palette) {
	ui.Column(c).AlignItems(ui.Center).Gap(8).Padding(28, 0, 0, 0).Children(func() {
		appIcon(c, 112).Margin(0, 0, 4, 0)
		ui.Text(c, "Moniflip").FontSize(26).FontWeight(700)
		ui.Text(c, fmt.Sprintf(tr("版本 %s", "Version %s"), p.Version)).FontSize(12).TextColor(k.muted).FontFeatures("tnum")
		ui.Text(c, tr("一键把显示器切到另一台电脑。", "Switch your monitors to another computer in one click.")).Margin(6, 0, 0, 0)
		ui.Row(c).Gap(10).Margin(10, 0, 0, 0).Children(func() {
			p.link(c.Key("github"), k, glyphGitHub, "GitHub", "GitHub", "https://github.com/qzz0518/Moniflip")
			p.link(c.Key("x"), k, glyphX, "zerah_eth", "X @zerah_eth", "https://x.com/zerah_eth")
		})
		ui.Text(c, tr("以 MIT 许可证开源。", "Open source under the MIT License.")).FontSize(11.5).TextColor(k.faint).Margin(14, 0, 0, 0)
	})
}

// link 是关于页的外链按钮，点了用浏览器打开 url。
func (p *panel) link(c *ui.Context, k palette, ic *ui.SVG, text, label, url string) {
	b := pill(c, k).Label(label).Tooltip(url)
	b.Children(func() {
		ui.Icon(c, ic).FontSize(13)
		ui.Text(c, text)
	})
	b.OnClick(func() {
		if p.Open != nil {
			p.Open(url)
		}
	})
}

//go:embed assets/icon.png
var iconPNG []byte

// appIconBitmap 是 App 图标，缩到 256 像素，第一次用到时解码。
var appIconBitmap = sync.OnceValue(func() *ui.Bitmap {
	b, err := ui.DecodeBitmapScaled(iconPNG, 256)
	if err != nil {
		return nil
	}
	return b
})

func appIcon(c *ui.Context, size float32) ui.Element {
	if b := appIconBitmap(); b != nil {
		return ui.Image(c, b).Size(size, size)
	}
	return ui.Box(c).Size(size, size)
}
