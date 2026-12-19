package main

import (
	"fmt"
	"image/png"
	"os"
	"testing"
	"unicode"

	"github.com/egoist/mygo/ui"
)

// 额外状态的设计稿（out/extra/），go test 时顺带出图。
func extra(t *testing.T, name string, p *panel, dark bool, h int, act func(tt *ui.Tester)) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(p.view, width, h)
	tt.SetScale(2)
	tt.SetDark(dark)
	tt.Frame()
	if act != nil {
		act(tt)
	}
	tt.Frame()
	tt.Frame()
	if os.Getenv("MONIFLIP_SHOTS") == "" {
		return tt // 只在 MONIFLIP_SHOTS=1 go test 时出图到 out/extra/
	}
	os.MkdirAll("out/extra", 0o755)
	f, err := os.Create("out/extra/" + name + ".png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	png.Encode(f, tt.Image())
	return tt
}

func TestExtraStates(t *testing.T) {
	// MONIFLIP_LANG=en 时出英文稿。
	if l := os.Getenv("MONIFLIP_LANG"); l != "" {
		defer func(old string) { lang = old }(lang)
		lang = l
	}
	three := sample()
	three.Computers = append(three.Computers, "NAS")
	three.Hotkeys = append(three.Hotkeys, "")
	three.Rows[0].Ports = append(three.Rows[0].Ports, "HDMI 2")
	three.Rows[1].Ports = append(three.Rows[1].Ports, "")
	three.Rows = append(three.Rows, monitorRow{ID: "x", Name: "LG 27UK850-W", Online: true, Enabled: false, Current: -1,
		Ports: []string{"HDMI 1", "DP", "USB-C"}, Options: []string{"HDMI 1", "HDMI 2", "DP", "USB-C"}})
	extra(t, "three-light", three, false, height, nil)

	empty := sample()
	empty.Rows = nil
	extra(t, "empty-light", empty, false, height, nil)

	all := sample()
	all.SwitchAll = func(to int) {
		all.Switching = true
		for i := range all.Rows {
			all.Rows[i].Busy = all.Rows[i].Enabled && all.Rows[i].Online
		}
	}
	extra(t, "switch-all-light", all, false, height, func(tt *ui.Tester) { tt.Click(tr("全部切到 PC", "Switch to PC")) })

	done := sample()
	done.Rows[1].Current = 0
	done.Notice = "已全部切到 Mac"
	extra(t, "done-dark", done, true, height, nil)

	none := sample()
	none.Rows[0].Enabled, none.Rows[1].Enabled = false, false
	none.Rows[1].Current = -1
	none.Rows[0].Ports[1] = ""
	extra(t, "unchecked-light", none, false, height, nil)

	// 名字很长、三台电脑：分段和底部按钮都要收得住，不能挤出卡片。
	long := sample()
	long.Computers = []string{"MacBook Pro", "Gaming PC", "Mac mini"}
	long.Hotkeys = append(long.Hotkeys, "")
	long.Rows[0].Name = "DELL U3224KB UltraSharp 6K"
	long.Rows[0].Ports = append(long.Rows[0].Ports, "HDMI 2")
	long.Rows[1].Ports = append(long.Rows[1].Ports, "")
	extra(t, "long-names-light", long, false, height, nil)

	// 主按钮那台没设快捷键：状态行改提示卡片上的电脑名也能点。
	nokey := sample()
	nokey.Hotkeys = nil
	extra(t, "no-hotkey-light", nokey, false, height, nil)
}

// 英文界面：主页、设置页按真实尺寸渲染，文案都换成英文，不漏中文。
func TestEnglish(t *testing.T) {
	defer func(old string) { lang = old }(lang)
	lang = "en"
	expect := func(tt *ui.Tester, want ...string) {
		t.Helper()
		for _, s := range want {
			if !tt.HasText(s) {
				t.Errorf("no %q on screen: %q", s, tt.Texts())
			}
		}
		for _, s := range tt.Texts() {
			if s == "简体中文" { // 语言名用它自己的文字写
				continue
			}
			for _, r := range s {
				if unicode.Is(unicode.Han, r) {
					t.Errorf("untranslated %q", s)
					break
				}
			}
		}
	}

	home := sample()
	home.Rows[1].Online = false
	expect(extra(t, "en-home-light", home, false, height, nil), "Switch to PC", "Offline", "Remove DELL U2723QX", "Refresh", "Settings")

	// 设置窗口：逐页检查。
	set := sample()
	set.HomeKit = true
	for _, c := range []struct {
		page string
		want []string
	}{
		{pageGeneral, []string{"General", "Moniflip Settings", "Back", "Forward", "Check for Updates", "Open at Login", "App Language", "System", "English", "Diagnostics", "Copy Diagnostics", "Quit Moniflip"}},
		{pageComputers, []string{"Computers", "Add Computer", "This Computer", "Computer name"}},
		{pageInputs, []string{"Inputs", "Showing Mac", "DELL G3223Q input for Mac", "Use the current input of DELL G3223Q for PC", "2 monitors online"}},
		{pageShortcuts, []string{"Shortcuts", "Switch All", "Record Shortcut", "Shortcut for Switch to Mac"}},
		{pageHome, []string{"Apple Home", "Add to Apple Home", "Show in Home as", "Switches", "TV", "Waiting to pair", "Add to Home"}},
		{pageAbout, []string{"About", "X @zerah_eth", "GitHub", "Open source under the MIT License."}},
	} {
		expect(settingsTester(set, c.page, false), c.want...)
	}
}

func TestSwitchOne(t *testing.T) {
	p := sample()
	got := [2]int{-1, -1}
	p.SwitchOne = func(row, to int) { got = [2]int{row, to} }
	tt := ui.NewTester(p.view, width, height)
	tt.Frame()
	// 第一台显示的是 Mac，点它那一行的 PC。
	if err := tt.Click("PC"); err != nil { // 第一个 "PC" 是第一台的分段
		t.Fatal(err)
	}
	if got != [2]int{0, 1} {
		t.Fatalf("SwitchOne got %v", got)
	}
	if p.Rows[0].Current != 0 {
		t.Fatal("view must not change Current itself")
	}
}

func TestPrimaryTarget(t *testing.T) {
	p := sample()
	if to := p.target(); to != 1 { // 平手：送去另一台
		t.Fatalf("tie target %d", to)
	}
	p.Rows[0].Current, p.Rows[1].Current = 1, 1
	if to := p.target(); to != 0 { // 都在 PC：叫回本机
		t.Fatalf("all on PC target %d", to)
	}
	p.Computers = append(p.Computers, "NAS")
	p.Rows[0].Current, p.Rows[1].Current = 0, 0
	if to := p.target(); to != 1 { // 都在本机：下一台
		t.Fatalf("three, all here target %d", to)
	}
}

func TestAccelerator(t *testing.T) {
	cases := []struct {
		ev   ui.InputEvent
		want string
	}{
		{ui.InputEvent{Key: ui.KeyP, PhysicalKey: ui.KeyP, Mods: ui.Ctrl | ui.Alt | ui.Super}, "Ctrl+Alt+Cmd+P"},
		{ui.InputEvent{Key: ui.Key1, Mods: ui.Shift | ui.Alt}, "Alt+Shift+1"},
		{ui.InputEvent{Key: ui.KeyF5}, "F5"},
		{ui.InputEvent{Key: ui.KeyP}, ""},                 // 不带修饰键会吞掉打字
		{ui.InputEvent{Key: ui.KeyP, Mods: ui.Shift}, ""}, // 只有 Shift 也不行
		{ui.InputEvent{Key: ui.KeyUnknown, Mods: ui.Ctrl}, ""},
		{ui.InputEvent{Key: ui.KeyUnknown, PhysicalKey: ui.KeyS, Mods: ui.Ctrl}, "Ctrl+S"},
	}
	for _, c := range cases {
		if got := accelerator(c.ev); got != c.want {
			t.Errorf("accelerator(%+v) = %q, want %q", c.ev, got, c.want)
		}
	}
	if got := hotkeyLabel("Ctrl+Alt+Cmd+P"); got != "⌃⌥⌘P" && got != "Ctrl+Alt+Win+P" {
		t.Errorf("label %q", got)
	}
}

// brandRows 是各家显示器：有标志的、只有品牌名的、带鱼屏和 32:9、竖屏，看品牌和图形是否画得对。
func brandRows() []monitorRow {
	row := func(vendor, name string, aspect float32, portrait bool, current int) monitorRow {
		return monitorRow{ID: name, Name: name, Vendor: vendor, Aspect: aspect, Portrait: portrait, Online: true, Enabled: true,
			Current: current, Ports: []string{"DP", "HDMI 1"}, Options: []string{"DP", "HDMI 1", "HDMI 2"}}
	}
	return []monitorRow{
		row("GSM", "LG ULTRAGEAR", 2.39, false, 0),
		row("SAM", "Odyssey G95NC", 3.56, false, 1),
		row("DEL", "AW3423DWF", 2.39, false, 0),
		row("AUS", "ROG PG27UCDM", 1.78, false, 0),
		row("XMI", "Mi Monitor", 2.33, false, 1),
		row("HWV", "MateView", 1.5, false, 0),
		row("HWP", "HP Z27k G3", 1.78, false, 0),
		row("LEN", "LEN P27h-30", 1.78, true, 1),
		row("ACR", "Acer XV275K P3", 1.78, false, 0),
		row("BNQ", "BenQ EW3280U", 1.78, false, 0),
		row("AOC", "U27G3X", 1.78, false, 1),
		row("MSI", "MAG 274UPF", 1.78, false, 0),
		row("PHL", "PHL 27E1N5900", 1.78, false, 0),
		row("", "DELL U2723QX", 1.78, true, 1),
	}
}

func TestBrandShots(t *testing.T) {
	rows := brandRows()
	for i := 0; i < len(rows); i += 4 {
		p := sample()
		p.Rows = rows[i:min(i+4, len(rows))]
		extra(t, fmt.Sprintf("brands-%d-light", i/4+1), p, false, panelHeight(len(p.Rows)), nil)
	}
	p := sample()
	p.Rows = rows[:4]
	extra(t, "brands-1-dark", p, true, panelHeight(4), nil)
	p = sample()
	p.Rows = rows
	tt := settingsTester(p, pageInputs, false)
	tt.SetSize(settingsW, 2600)
	tt.SetScale(2)
	tt.Frame()
	shot(t, tt, "inputs-brands-light")
}
