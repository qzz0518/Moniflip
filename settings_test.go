package main

import (
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 设置窗口在测试里的尺寸（点），与默认窗口一致。
const settingsW, settingsH = 760, 560

// 红绿灯占的地方（macOS）；Windows 的窗口按钮在右上角。
var (
	macBar = ui.TitleBar{Height: 28, Left: 78, Bottom: 33}
	winBar = ui.TitleBar{Height: 32, Right: 138, Bottom: 32}
)

// settingsTester 渲染 p 的设置窗口，先翻到 page（"" 留在当前页）。
func settingsTester(p *panel, page string, dark bool) *ui.Tester {
	if page != "" {
		goTo(p.settingsNav(), page)
	}
	tt := ui.NewTester(p.settingsWindow, settingsW, settingsH)
	tt.SetTitleBar(macBar)
	tt.SetDark(dark)
	tt.Frame()
	tt.Advance(400 * time.Millisecond) // 翻页的淡入
	tt.Frame()
	return tt
}

// open 点侧边栏里的一页，等翻页的淡入结束。
func open(t *testing.T, tt *ui.Tester, title string) {
	t.Helper()
	if err := tt.Click(title); err != nil {
		t.Fatalf("%v; on screen: %q", err, tt.Texts())
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
}

// shot 在 MONIFLIP_SHOTS=1 go test 时把设计稿写到 out/settings/。
func shot(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if os.Getenv("MONIFLIP_SHOTS") == "" {
		return
	}
	os.MkdirAll("out/settings", 0o755)
	f, err := os.Create("out/settings/" + name + ".png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	png.Encode(f, tt.Image())
}

// 每一页都出一张浅色、一张深色的设计稿；MONIFLIP_LANG=en 时出英文稿。
func TestSettingsShots(t *testing.T) {
	if l := os.Getenv("MONIFLIP_LANG"); l != "" {
		defer func(old string) { lang = old }(lang)
		lang = l
	}
	pages := map[string]string{pageGeneral: "general", pageComputers: "computers", pageInputs: "inputs", pageShortcuts: "shortcuts", pageHome: "home", pageAbout: "about"}
	for path, name := range pages {
		for _, dark := range []bool{false, true} {
			p := sample()
			p.HomeKit = true
			p.OpenAtLogin = true
			tt := settingsTester(p, path, dark)
			tt.SetScale(2)
			tt.Frame()
			suffix := "-light"
			if dark {
				suffix = "-dark"
			}
			shot(t, tt, name+suffix)
		}
	}

	// 已配对：配对码收起，开关下一行绿色状态。
	paired := sample()
	paired.HomeKit, paired.HomeKitPaired = true, true
	tt := settingsTester(paired, pageHome, false)
	tt.SetScale(2)
	tt.Frame()
	shot(t, tt, "home-paired-light")

	// 三台电脑、一台离线、一个口没设置。
	three := sample()
	three.Computers = append(three.Computers, "NAS")
	three.Hotkeys = append(three.Hotkeys, "")
	three.Rows[0].Ports = append(three.Rows[0].Ports, "HDMI 2")
	three.Rows[1].Ports = append(three.Rows[1].Ports, "")
	three.Rows[1].Online = false
	tt = settingsTester(three, pageInputs, true)
	tt.SetScale(2)
	tt.Frame()
	shot(t, tt, "inputs-three-dark")
	tt = settingsTester(three, pageComputers, false)
	tt.SetScale(2)
	tt.Frame()
	shot(t, tt, "computers-three-light")

	// 录制快捷键、出错提示，Windows 的窗口按钮在右上角。
	rec := sample()
	rec.Notice, rec.NoticeError = "⌃⌥⌘P 已被其他程序占用，换一个试试", true
	tt = settingsTester(rec, pageShortcuts, false)
	tt.SetTitleBar(winBar)
	tt.SetScale(2)
	tt.Click(tr("点击录制", "Record Shortcut"))
	tt.Frame()
	shot(t, tt, "shortcuts-recording-windows-light")

	// 最小的窗口。
	small := sample()
	small.HomeKit = true
	tt = settingsTester(small, pageHome, false)
	tt.SetSize(680, 440)
	tt.SetScale(2)
	tt.Frame()
	shot(t, tt, "home-small-light")
}

// 侧边栏翻页，前进后退跟着走；面板的“设置接口”直达接线页。
func TestSettingsNavigation(t *testing.T) {
	p := sample()
	opened := 0
	p.OpenSettings = func() { opened++ }
	tt := settingsTester(p, "", false)
	if p.settingsNav().Path() != pageGeneral {
		t.Fatalf("first page %q", p.settingsNav().Path())
	}
	for _, c := range []struct{ title, path, want string }{
		{"电脑", pageComputers, "添加电脑"},
		{"接线", pageInputs, "DELL G3223Q 上 Mac 的接口"},
		{"快捷键", pageShortcuts, "全部切到 Mac 的快捷键"},
		{"Apple 家庭", pageHome, "加入 Apple 家庭"},
		{"关于", pageAbout, "X @zerah_eth"},
		{"通用", pageGeneral, "检查更新"},
	} {
		open(t, tt, c.title)
		if got := p.settingsNav().Path(); got != c.path {
			t.Fatalf("%s: path %q", c.title, got)
		}
		if _, ok := tt.Find(c.want); !ok {
			t.Fatalf("%s: no %q on screen: %q", c.title, c.want, tt.Texts())
		}
	}
	open(t, tt, "后退")
	if got := p.settingsNav().Path(); got != pageAbout {
		t.Fatalf("back: path %q", got)
	}
	open(t, tt, "前进")
	if got := p.settingsNav().Path(); got != pageGeneral {
		t.Fatalf("forward: path %q", got)
	}
	// ⌘[ 和 ⌘] 走同一份历史。
	tt.Key(ui.Cmd, ui.KeyBracketLeft)
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if got := p.settingsNav().Path(); got != pageAbout {
		t.Fatalf("cmd-[: path %q", got)
	}
	tt.Key(ui.Cmd, ui.KeyBracketRight)
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if got := p.settingsNav().Path(); got != pageGeneral {
		t.Fatalf("cmd-]: path %q", got)
	}
	// 侧边栏顶上的显示器状态通向接线页。
	if !tt.HasText("2 台显示器在线") {
		t.Fatalf("no monitor status: %q", tt.Texts())
	}
	open(t, tt, "Moniflip · 2 台显示器在线")
	if got := p.settingsNav().Path(); got != pageInputs {
		t.Fatalf("identity: path %q", got)
	}

	// 面板：齿轮打开上次那页，“设置接口”翻到接线页。
	goTo(p.settingsNav(), pageAbout)
	home := ui.NewTester(p.view, width, height)
	home.Frame()
	if err := home.Click("设置"); err != nil {
		t.Fatal(err)
	}
	if opened != 1 || p.settingsNav().Path() != pageAbout {
		t.Fatalf("gear: opened %d, path %q", opened, p.settingsNav().Path())
	}
	p.Rows[0].Ports[1] = ""
	home.Frame()
	if err := home.Click("设置接口"); err != nil {
		t.Fatal(err)
	}
	if opened != 2 || p.settingsNav().Path() != pageInputs {
		t.Fatalf("set inputs: opened %d, path %q", opened, p.settingsNav().Path())
	}
}

func TestRecorder(t *testing.T) {
	p := sample()
	var set []string
	p.SetHotkey = func(i int, acc string) { set = append(set, acc) }
	tt := settingsTester(p, pageShortcuts, false)
	if err := tt.Click("点击录制"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("按下快捷键…") {
		t.Fatalf("not recording: %q", tt.Texts())
	}
	tt.Key(ui.Ctrl|ui.Alt|ui.Super, ui.KeyM)
	tt.Frame()
	if p.Hotkeys[0] != "Ctrl+Alt+Cmd+M" {
		t.Fatalf("hotkey %q (set %q)", p.Hotkeys[0], set)
	}
	// 同一组键给另一台：从 Mac 上拿掉。
	if err := tt.Click("全部切到 PC 的快捷键"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(ui.Ctrl|ui.Alt|ui.Super, ui.KeyM)
	tt.Frame()
	if p.Hotkeys[0] != "" || p.Hotkeys[1] != "Ctrl+Alt+Cmd+M" {
		t.Fatalf("hotkeys %q", p.Hotkeys)
	}
}

func TestRename(t *testing.T) {
	p := sample()
	var renamed string
	p.RenameComputer = func(i int, name string) { renamed = name }
	tt := settingsTester(p, pageComputers, false)
	r, ok := tt.Find("电脑名")
	if !ok {
		t.Fatal("no name input")
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2+45) // 第二行：PC（行高 44，加一条细线）
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Windows")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if renamed != "Windows" || p.Computers[1] != "Windows" {
		t.Fatalf("renamed %q, computers %q", renamed, p.Computers)
	}
}

// 语言分段：点哪段就把对应的取值交给 SetLanguage。
func TestLanguagePicker(t *testing.T) {
	p := sample()
	got := "unset"
	p.SetLanguage = func(l string) { got = l }
	tt := settingsTester(p, pageGeneral, false)
	for _, c := range []struct{ seg, want string }{{"English", "en"}, {"简体中文", "zh"}, {"跟随系统", ""}} {
		if err := tt.Click(c.seg); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if got != c.want || p.Language != c.want {
			t.Errorf("click %s: SetLanguage(%q), Language %q; want %q", c.seg, got, p.Language, c.want)
		}
	}
}

// Apple 家庭的样子：接了回调时只交给 SetHomeKitAs（已配对时要先确认），没接时视图自己改。
func TestHomeKitAsPicker(t *testing.T) {
	p := sample()
	p.HomeKit = true
	got := ""
	p.SetHomeKitAs = func(as string) { got = as }
	tt := settingsTester(p, pageHome, false)
	if !tt.HasText("每台电脑一个开关，可用于场景、自动化和配件按钮") {
		t.Fatalf("switch hint missing: %q", tt.Texts())
	}
	if err := tt.Click("电视"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got != "tv" || p.HomeKitAs != "" {
		t.Fatalf("SetHomeKitAs(%q), HomeKitAs %q", got, p.HomeKitAs)
	}
	p.SetHomeKitAs = nil
	for _, c := range []struct{ seg, want, hint string }{{"电视", "tv", "一台电视，输入源就是各台电脑，可以对 Siri 说“切换到 PC”"}, {"开关", "switch", "每台电脑一个开关，可用于场景、自动化和配件按钮"}} {
		if err := tt.Click(c.seg); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if p.HomeKitAs != c.want || !tt.HasText(c.hint) {
			t.Errorf("click %s: HomeKitAs %q, texts %q", c.seg, p.HomeKitAs, tt.Texts())
		}
	}
}

// 出错提示在顶栏下，可以关掉。
func TestNoticeBanner(t *testing.T) {
	p := sample()
	p.Notice, p.NoticeError = "⌃⌥⌘P 已被其他程序占用，换一个试试", true
	tt := settingsTester(p, pageShortcuts, false)
	if !tt.HasText(p.Notice) {
		t.Fatalf("no notice: %q", tt.Texts())
	}
	if err := tt.Click("关闭提示"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if p.Notice != "" || tt.HasText("⌃⌥⌘P 已被其他程序占用，换一个试试") {
		t.Fatalf("notice still shown: %q", tt.Texts())
	}
}
