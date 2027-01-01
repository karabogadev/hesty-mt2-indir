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
	Hizli   int    `json:"hizli"` // paketleri elden geçiren hizliSurum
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
	return "", "", errors.New("this computer is not supported: " + runtime.GOOS + "/" + runtime.GOARCH)
}

func programAdi(ad string) string {
	if runtime.GOOS == "windows" {
		return ad + ".exe"
	}
	return ad
}

// clientAdi oyun programının kurulu adıdır; Mac, Dock'ta dosyanın adını gösterir.
func clientAdi() string { return programAdi("Hesty MT2") }

// paketAdi oyun programının depodaki paketteki ve önceki başlatıcıların kurulumundaki adıdır.
func paketAdi() string { return programAdi("metin2client") }

func main() {
	klasor := flag.String("klasor", "", "folder to install the game in (default: next to the launcher)")
	kaynak := flag.String("kaynak", "https://mt2.karaboga.dev", "depot of the game files")
	sonYama := flag.String("yama", "https://github.com/karabogadev/hesty-mt2-indir/releases/latest/download/yama.json", "patch file of the latest release")
	durumDosyasi := flag.String("durum", "", "file to write the progress to (read by the Mac window)")
	acma := flag.Bool("acma", false, "only install, do not start the game")
	yalnizPaketler := flag.Bool("paketler", false, "only prepare the pack files and the frame rate of the game in -klasor")
	fps := flag.Int("fps", 0, "60 or 120 frames per second (default: what the display can show)")
	flag.Parse()

	e := yeniEkran(*durumDosyasi)
	if *yalnizPaketler {
		k := &kurulum{e: e, klasor: *klasor}
		if err := errors.Join(k.hizlandir(), k.kareAyarla(*fps)); err != nil {
			e.hata(err)
			os.Exit(1)
		}
		e.bitti()
		return
	}
	if err := calis(e, *klasor, strings.TrimRight(*kaynak, "/"), *sonYama, *fps, !*acma); err != nil {
		e.hata(err)
		os.Exit(1)
	}
	e.bitti()
}

func calis(e *ekran, klasor, kaynak, sonYama string, fps int, ac bool) error {
	// Aynı anda iki başlatıcı aynı klasöre yazmasın
	kilit, err := net.Listen("tcp", "127.0.0.1:47391")
	if err != nil {
		return errors.New("the launcher is already open")
	}
	defer kilit.Close()

	if klasor == "" {
		if klasor, err = oyunKlasoru(); err != nil {
			return err
		}
	}
	y, err := yamaOku(gomuluYama)
	if err != nil {
		return fmt.Errorf("the launcher is damaged, download it again: %w", err)
	}
	k := &kurulum{e: e, y: y, kaynak: kaynak, sonYama: sonYama, klasor: klasor}
	if err := k.tamamla(); err != nil {
		return err
	}
	k.kareAyarla(fps) // olmazsa oyun 60 kareyle açılır
	if !ac {
		return nil
	}
	e.yaz(100, "Starting the game")
	return oyunuAc(klasor)
}

func oyunuAc(klasor string) error {
	kayit, err := os.Create(filepath.Join(klasor, "client.log"))
	if err != nil {
		return err
	}
	defer kayit.Close()
	program, err := filepath.Abs(filepath.Join(klasor, clientAdi()))
	if err != nil {
		return err
	}
	hizliEkranKarti(program)
	c := exec.Command(program)
	c.Dir = klasor
	c.Stdout, c.Stderr = kayit, kayit
	ayir(c)
	if err := c.Start(); err != nil {
		return fmt.Errorf("the game could not be started: %w", err)
	}
	return c.Process.Release()
}
