package service

import (
	"fmt"
	"strings"
	"testing"
)

const bin = "/usr/local/bin/smuggle"

func TestLaunchdPlistRender(t *testing.T) {
	p := fmt.Sprintf(plistTemplate, macLabel, bin, "/log", "/log")
	for _, want := range []string{macLabel, bin, "<string>daemon</string>", "<string>--all</string>", "<key>RunAtLoad</key>", "<key>KeepAlive</key>"} {
		if !strings.Contains(p, want) {
			t.Errorf("plist missing %q", want)
		}
	}
}

func TestSystemdUnitRender(t *testing.T) {
	u := fmt.Sprintf(unitTemplate, bin)
	for _, want := range []string{"ExecStart=" + bin + " daemon --all", "Restart=always", "WantedBy=default.target"} {
		if !strings.Contains(u, want) {
			t.Errorf("unit missing %q", want)
		}
	}
}

func TestWindowsTaskRender(t *testing.T) {
	x := fmt.Sprintf(taskXMLTemplate, xmlEscape(bin))
	for _, want := range []string{"<LogonTrigger>", "<Hidden>true</Hidden>", "<RestartOnFailure>", "<Command>" + bin + "</Command>", "<Arguments>daemon --all</Arguments>"} {
		if !strings.Contains(x, want) {
			t.Errorf("task xml missing %q", want)
		}
	}
}

func TestUTF16LEHasBOM(t *testing.T) {
	b := toUTF16LE("AB")
	// BOM 0xFF 0xFE, then 'A' 0x41 0x00, 'B' 0x42 0x00
	want := []byte{0xFF, 0xFE, 0x41, 0x00, 0x42, 0x00}
	if len(b) != len(want) {
		t.Fatalf("len: got %d want %d", len(b), len(want))
	}
	for i := range want {
		if b[i] != want[i] {
			t.Fatalf("byte %d: got %#x want %#x", i, b[i], want[i])
		}
	}
}

func TestXMLEscape(t *testing.T) {
	if got := xmlEscape(`C:\a & b<>`); got != `C:\a &amp; b&lt;&gt;` {
		t.Fatalf("got %q", got)
	}
}
