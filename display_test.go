package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
)

func TestParseInputs(t *testing.T) {
	for _, tc := range []struct {
		caps string
		want []code
	}{
		{"vcp(02 04 10 12 60(0F 11 12 ) 62)", []code{0x0F, 0x11, 0x12}},      // Dell G3223Q
		{"vcp(10 12 60( 1B 0F 11) AA(01 02 04))", []code{0x1B, 0x0F, 0x11}},  // Dell U2723QX
		{"vcp(16181A5260(3033 04))", nil},                                    // 没有分隔的 vcp 码：60 前不是空白或括号，不误判
		{"vcp(10 60 ( 0f 11 ) 62)", []code{0x0F, 0x11}},                      // 括号前有空格、小写
		{"vcp(60(11 12 0F FF 11 12 0F 31))", []code{0x11, 0x12, 0x0F, 0x31}}, // Lenovo：重复值和 0xFF
		{"vcp(60(0f1112))", []code{0x0F, 0x11, 0x12}},                        // 值之间没有分隔
		{"(prot(monitor)type(lcd)model(X)cmds(01 02)vcp(10 12))", nil},       // 没有 0x60
	} {
		if got := parseInputs(tc.caps); !slices.Equal(got, tc.want) {
			t.Errorf("parseInputs(%q) = %v, want %v", tc.caps, got, tc.want)
		}
	}
}

func TestCodeNamesRoundTrip(t *testing.T) {
	for _, c := range []code{0x0F, 0x11, 0x1B, 0x31} {
		if got := parseCode(c.String()); got != c {
			t.Errorf("parseCode(%q) = %v, want %v", c.String(), got, c)
		}
	}
	if code(0).String() != "" || parseCode("") != 0 || parseCode("49") != 0x31 {
		t.Error("zero/decimal handling")
	}
	b, _ := json.Marshal(map[string]code{"PC": 0x11})
	if string(b) != `{"PC":"0x11"}` {
		t.Errorf("marshal = %s", b)
	}
	var m map[string]code
	if err := json.Unmarshal([]byte(`{"Mac":"0x1B"}`), &m); err != nil || m["Mac"] != 0x1B {
		t.Errorf("unmarshal = %v %v", m, err)
	}
}

func TestUniqueIDs(t *testing.T) {
	ds := []display{{ID: "DELL U2723QX"}, {ID: "DELL U2723QX"}, {ID: "LG#1"}}
	uniqueIDs(ds)
	if ds[0].ID != "DELL U2723QX" || ds[1].ID != "DELL U2723QX#2" || ds[2].ID != "LG#1" {
		t.Errorf("uniqueIDs = %v", ds)
	}
}

func TestMaskID(t *testing.T) {
	for _, id := range []string{"DELL G3223Q#2", "DELL G3223Q"} { // 没有序列号的照原样
		if got := maskID(id); got != id {
			t.Errorf("maskID(%q) = %q", id, got)
		}
	}
	// 序列号（macOS）和路径哈希（Windows）都看不到，末两位相同的两台也分得开，同型号编号保留
	a, b := maskID("DELL G3223Q#AB12CN3"), maskID("DELL G3223Q#XY98ZN3")
	if strings.Contains(a+b, "AB12") || strings.Contains(a+b, "XY98") || a == b || !strings.HasPrefix(a, "DELL G3223Q#•") {
		t.Errorf("maskID: %q, %q", a, b)
	}
	if got := maskID("DELL G3223Q#AB12CN3#2"); got != a+"#2" {
		t.Errorf("maskID with duplicate suffix = %q, want %q", got, a+"#2")
	}
	if got := maskID("DELL G3223Q#1a2b3c4d"); strings.Contains(got, "1a2b") {
		t.Errorf("maskID(windows) = %q", got)
	}
	if got := joinCodes([]code{0x0F, 0x11, 0x31}); got != "DP, HDMI 1, 0x31" {
		t.Errorf("joinCodes = %q", got)
	}
}

func TestPnpFromPath(t *testing.T) {
	for _, c := range []struct {
		path    string
		vendor  string
		product uint16
	}{
		{`\\?\DISPLAY#DEL4106#5&2f4a3c1&0&UID4353#{e6f07b5f-ee97-4a90-b076-33f57bf4eaa7}`, "DEL", 0x4106},
		{`\\?\display#gsm5b7f#4&1b2c&0&uid256#{e6f07b5f}`, "GSM", 0x5B7F},
		{`\\?\DISPLAY#Default_Monitor#4&1b2c`, "", 0},
		{"", "", 0},
	} {
		v, p := pnpFromPath(c.path)
		if v != c.vendor || p != c.product {
			t.Errorf("pnpFromPath(%q) = %q, 0x%04X", c.path, v, p)
		}
	}
	if m := (display{Vendor: "DEL", Product: 0x428B}).model(); m != "DEL 0x428B" {
		t.Errorf("model %q", m)
	}
}

// 品牌：先认厂商代码，再认型号名的第一个词。
func TestBrand(t *testing.T) {
	for _, c := range []struct {
		vendor, name string
		brand        *brand
	}{
		{"DEL", "DELL G3223Q", brandDell},
		{"DEL", "AW3423DWF", brandAlienware},
		{"GSM", "LG ULTRAGEAR", brandLG},
		{"SAM", "Odyssey G95NC", brandSamsung},
		{"ACI", "ROG PG278Q", brandAsus}, // 华硕的另一个厂商代码
		{"LEN", "LEN P27h-30", brandLenovo},
		{"PHL", "PHL 27E1N5900", brandPhilips},
		{"", "BenQ EW3280U", brandBenQ},
		{"", "DELL U2723QX", brandDell},
		{"", "len P27", brandLenovo},
		{"ZZZ", "Some Monitor", nil},
		{"", "", nil},
	} {
		if b := brandOf(c.vendor, c.name); b != c.brand {
			t.Errorf("brandOf(%q, %q) = %v", c.vendor, c.name, b)
		}
	}
}

// 屏幕的方向和宽高比：Windows 按设备名对上；macOS 按名字，重名的系统会加 " (1)"，几台一致才算数。
func TestShapeOf(t *testing.T) {
	screen := func(label string, w, h int) mygo.Display {
		return mygo.Display{Label: label, Bounds: mygo.Rectangle{Width: w, Height: h}}
	}
	screens := []mygo.Display{
		screen("Built-in Retina Display", 1512, 982),
		screen("DELL U2723QX", 1080, 1920),
		screen("LG ULTRAGEAR (1)", 3440, 1440),
		screen("LG ULTRAGEAR (2)", 3440, 1440),
		screen("DELL P2422H (1)", 1920, 1080),
		screen("DELL P2422H (2)", 1080, 1920),
		screen(`\\.\DISPLAY2`, 5120, 1440),
	}
	for _, c := range []struct {
		key      string
		portrait bool
		aspect   float32
		ok       bool
	}{
		{"DELL U2723QX", true, 1.78, true},
		{"LG ULTRAGEAR", false, 2.39, true},
		{"DELL P2422H", false, 0, false}, // 两台方向不一样：认不准
		{`\\.\DISPLAY2`, false, 3.56, true},
		{"Missing", false, 0, false},
		{"", false, 0, false},
	} {
		p, a, ok := shapeOf(c.key, screens)
		if p != c.portrait || a != c.aspect || ok != c.ok {
			t.Errorf("shapeOf(%q) = %v, %v, %v", c.key, p, a, ok)
		}
	}
}
