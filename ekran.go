package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// ekran ilerlemeyi terminale ya da Mac penceresinin okuduğu dosyaya yazar.
type ekran struct {
	dosya string
	son   string
	zaman time.Time
}

func yeniEkran(dosya string) *ekran {
	e := &ekran{dosya: dosya}
	if dosya == "" {
		fmt.Print("\n  HESTY MT2\n\n")
	}
	return e
}

func (e *ekran) dosyayaYaz(s string) {
	// Okuyan yarım satır görmesin
	if os.WriteFile(e.dosya+".yeni", []byte(s), 0o600) == nil {
		os.Rename(e.dosya+".yeni", e.dosya)
	}
}

func (e *ekran) yaz(yuzde int, metin string) {
	satir := fmt.Sprintf("%d|%s", yuzde, metin)
	ayniIs := strings.SplitN(metin, ":", 2)[0] == strings.SplitN(e.son, ":", 2)[0]
	if ayniIs && time.Since(e.zaman) < 250*time.Millisecond && yuzde < 100 {
		return
	}
	e.zaman = time.Now()
	if e.dosya != "" {
		e.dosyayaYaz(satir)
	} else {
		if !ayniIs && e.son != "" {
			fmt.Println()
		}
		dolu := yuzde * 30 / 100
		fmt.Printf("\r  [%s%s] %3d%%  %-52s", strings.Repeat("#", dolu), strings.Repeat("-", 30-dolu), yuzde, metin)
	}
	e.son = metin
}

func (e *ekran) hata(err error) {
	if e.dosya != "" {
		e.dosyayaYaz("HATA|" + err.Error())
		return
	}
	fmt.Printf("\n\n  Something went wrong: %s\n  Open the launcher again to continue where it stopped.\n\n  Press Enter to close.", err)
	fmt.Scanln()
}

func (e *ekran) bitti() {
	if e.dosya != "" {
		e.dosyayaYaz("TAMAM|")
		return
	}
	fmt.Println()
}
