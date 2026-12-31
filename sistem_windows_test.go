package main

import (
	"os/exec"
	"strings"
	"testing"
)

func TestHizliEkranKarti(t *testing.T) {
	const anahtar, program = `HKCU\Software\Microsoft\DirectX\UserGpuPreferences`, `C:\hesty test\şöyle\Hesty MT2.exe`
	oku := func() string {
		b, _ := exec.Command("reg", "query", anahtar, "/v", program).Output()
		return string(b)
	}
	t.Cleanup(func() { exec.Command("reg", "delete", anahtar, "/v", program, "/f").Run() })
	hizliEkranKarti(program)
	if s := oku(); !strings.Contains(s, "GpuPreference=2;") {
		t.Fatalf("seçim yazılmadı: %q", s)
	}
	exec.Command("reg", "add", anahtar, "/v", program, "/t", "REG_SZ", "/d", "GpuPreference=1;", "/f").Run()
	hizliEkranKarti(program)
	if s := oku(); !strings.Contains(s, "GpuPreference=1;") {
		t.Fatalf("oyuncunun seçimi ezildi: %q", s)
	}
}
