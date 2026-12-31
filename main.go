// Hesty MT2 başlatıcısı. İlk açılışta oyunu Old Metin2 projesinin kendi deposundan indirir,
// doğrular, Hesty MT2 yamasını uygular ve açar. Oyun dosyaları bu repoda ya da sürümlerde yoktur.
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed yama/yama.json
var gomuluYama []byte

// Yama, yama/hazirla.py tarafından üretilen yama.json dosyasıdır.
type Yama struct {
	Surum    string                     `json:"surum"`    // Old Metin2 client sürümü
	Ozetler  map[string]string          `json:"ozetler"`  // paket adı -> zip dosyasının sha256'sı
	Dosyalar map[string]map[string]Fark `json:"dosyalar"` // pack zip'i -> içindeki dosya -> fark
	Kimlik   string                     `json:"kimlik"`   // yama değişince değişir
}

// Durum, kurulu olanı anlatır; oyun klasöründe saklanır.
type Durum struct {
	Istenen string `json:"istenen"` // başlatıcının istediği sürüm
	Kurulan string `json:"kurulan"` // gerçekten kurulan sürüm (istenen depodan kalkmışsa daha yenisi)
	Yama    string `json:"yama"`
}

func yamaOku(b []byte) (*Yama, error) {
	y := new(Yama)
	return y, json.Unmarshal(b, y)
}

func clientPaketi() (paket, dosya string, err error) {
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "windows/amd64":
		return "client-windows-amd64", "windows-amd64.zip", nil
	case "darwin/arm64":
		return "client-macos-arm64", "macos-arm64.zip", nil
	case "darwin/amd64":
		return "client-macos-amd64", "macos-amd64.zip", nil
	}
	return "", "", errors.New("bu bilgisayar desteklenmiyor: " + runtime.GOOS + "/" + runtime.GOARCH)
}

func clientAdi() string {
	if runtime.GOOS == "windows" {
		return "metin2client.exe"
	}
	return "metin2client"
}

func main() {
	klasor := flag.String("klasor", "", "oyunun kurulacağı klasör (boşsa başlatıcının yanı)")
	kaynak := flag.String("kaynak", "https://git.old-metin2.com", "oyun dosyalarının deposu")
	sonYama := flag.String("yama", "https://github.com/karabogadev/hesty-mt2-indir/releases/latest/download/yama.json", "son sürümün yama dosyası")
	durumDosyasi := flag.String("durum", "", "ilerlemenin yazılacağı dosya (Mac penceresi bunu okur)")
	acma := flag.Bool("acma", false, "yalnızca kur, oyunu açma")
	flag.Parse()

	e := yeniEkran(*durumDosyasi)
	if err := calis(e, *klasor, strings.TrimRight(*kaynak, "/"), *sonYama, !*acma); err != nil {
		e.hata(err)
		os.Exit(1)
	}
	e.bitti()
}

func calis(e *ekran, klasor, kaynak, sonYama string, ac bool) error {
	// Aynı anda iki başlatıcı aynı klasöre yazmasın
	kilit, err := net.Listen("tcp", "127.0.0.1:47391")
	if err != nil {
		return errors.New("başlatıcı zaten açık")
	}
	defer kilit.Close()

	if klasor == "" {
		if klasor, err = oyunKlasoru(); err != nil {
			return err
		}
	}
	y, err := yamaOku(gomuluYama)
	if err != nil {
		return fmt.Errorf("başlatıcı bozuk, yeniden indir: %w", err)
	}
	k := &kurulum{e: e, y: y, kaynak: kaynak, sonYama: sonYama, klasor: klasor}
	if err := k.tamamla(); err != nil {
		return err
	}
	if !ac {
		return nil
	}
	e.yaz(100, "Oyun açılıyor")
	return oyunuAc(klasor)
}

func oyunuAc(klasor string) error {
	kayit, err := os.Create(filepath.Join(klasor, "client.log"))
	if err != nil {
		return err
	}
	defer kayit.Close()
	c := exec.Command(filepath.Join(klasor, clientAdi()))
	c.Dir = klasor
	c.Stdout, c.Stderr = kayit, kayit
	ayir(c)
	if err := c.Start(); err != nil {
		return fmt.Errorf("oyun açılamadı: %w", err)
	}
	return c.Process.Release()
}
