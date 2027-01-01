//go:build !windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func ayir(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

func hizliEkranKarti(string) {}

// ekranHizi en hızlı ekranın saniyedeki yenileme sayısıdır; okunamazsa 0.
func ekranHizi() int {
	b, _ := exec.Command("/usr/bin/osascript", "-l", "JavaScript", "-e",
		`ObjC.import("AppKit"); Math.max(...$.NSScreen.screens.js.map(e => e.maximumFramesPerSecond))`).Output()
	hiz, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	return hiz
}

func bosAlan(klasor string) (uint64, error) {
	var s syscall.Statfs_t
	if err := syscall.Statfs(klasor, &s); err != nil {
		return 0, err
	}
	return s.Bavail * uint64(s.Bsize), nil
}

// oyunKlasoru uygulamanın yanındaki "oyun" klasörüdür; klasör bütün halinde taşınabilir.
// macOS, internetten inen uygulamayı salt okunur geçici bir yerden açabilir. O durumda (ya da uygulama
// Uygulamalar'daysa) uygulama kendini ~/Hesty MT2 içine kopyalar ve oyunu oraya kurar.
func oyunKlasoru() (string, error) {
	yol, err := os.Executable()
	if err != nil {
		return "", err
	}
	i := strings.Index(yol, ".app/Contents/")
	if i < 0 {
		return filepath.Join(filepath.Dir(yol), "oyun"), nil
	}
	app := yol[:i+len(".app")]
	yan := filepath.Dir(app)
	if !strings.Contains(app, "/AppTranslocation/") && yan != "/Applications" && yazilabilir(yan) {
		return filepath.Join(yan, "oyun"), nil
	}
	ev, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	hedef := filepath.Join(ev, "Hesty MT2")
	if err := os.MkdirAll(hedef, 0o755); err != nil {
		return "", err
	}
	if kopya := filepath.Join(hedef, filepath.Base(app)); kopya != app {
		if err := exec.Command("/usr/bin/ditto", "--noqtn", app, kopya).Run(); err != nil {
			return "", err
		}
	}
	return filepath.Join(hedef, "oyun"), nil
}

func yazilabilir(klasor string) bool {
	f, err := os.CreateTemp(klasor, ".hesty-*")
	if err != nil {
		return false
	}
	f.Close()
	return os.Remove(f.Name()) == nil
}
