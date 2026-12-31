package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Yamanan pack dosyalarının el değmemiş hali burada durur; yeni yama hep bunların üstüne uygulanır.
const orijinalKlasoru = ".orijinal"

var turkceAyar = regexp.MustCompile(`("language"\s*:\s*)"tr"`)

type kurulum struct {
	e                       *ekran
	y                       *Yama
	kaynak, sonYama, klasor string
}

func (k *kurulum) yol(parca ...string) string {
	return filepath.Join(append([]string{k.klasor}, parca...)...)
}

func (k *kurulum) tamamla() error {
	if err := os.MkdirAll(k.klasor, 0o755); err != nil {
		return fmt.Errorf("could not open the game folder: %w", err)
	}
	var d Durum
	if b, err := os.ReadFile(k.yol(".kurulum.json")); err == nil {
		json.Unmarshal(b, &d)
	}
	if err := k.adlandir(); err != nil {
		return err
	}
	gomulu := k.y // indirirken yerine GitHub'daki daha yeni yama geçebilir
	if d.Istenen == gomulu.Surum && d.Yama == gomulu.Kimlik && varMi(k.yol(clientAdi())) {
		return nil
	}
	if d.Istenen != gomulu.Surum || !varMi(k.yol(clientAdi())) {
		kurulan, err := k.dosyalariKur()
		if err != nil {
			return err
		}
		if err := k.adlandir(); err != nil {
			return err
		}
		d.Istenen, d.Kurulan = gomulu.Surum, kurulan
	}
	k.e.yaz(99, "Setting up Hesty MT2")
	if err := k.yamala(); err != nil {
		return err
	}
	if err := k.ilkAyar(); err != nil {
		return err
	}
	d.Yama = gomulu.Kimlik
	b, _ := json.Marshal(d)
	return os.WriteFile(k.yol(".kurulum.json"), b, 0o644)
}

func (k *kurulum) adlandir() error {
	if !varMi(k.yol(paketAdi())) {
		return nil
	}
	return os.Rename(k.yol(paketAdi()), k.yol(clientAdi()))
}

func (k *kurulum) dosyalariKur() (string, error) {
	const gereken = 2600 << 20 // zip ve açılmış hali bir süre yan yana durur
	if bos, err := bosAlan(k.klasor); err == nil && bos < gereken {
		return "", fmt.Errorf("not enough disk space: 2.6 GB needed, %.1f GB free", float64(bos)/(1<<30))
	}
	paket, dosya, err := clientPaketi()
	if err != nil {
		return "", err
	}
	if err := k.surumSec(paket, dosya); err != nil {
		return "", err
	}
	surum, ozet := k.y.Surum, k.y.Ozetler
	indirilen := k.yol(".indirilen")
	if err := os.MkdirAll(indirilen, 0o755); err != nil {
		return "", err
	}
	parcalar := []struct {
		paket, dosya, ad string
		bas, son         int
	}{
		{paket, dosya, "game program", 0, 3},
		{"client-data", "client-data.zip", "game files", 3, 90},
	}
	for _, p := range parcalar {
		hedef := filepath.Join(indirilen, surum+"-"+p.dosya)
		adres := fmt.Sprintf("%s/api/packages/metin2/generic/%s/%s/%s", k.kaynak, p.paket, surum, p.dosya)
		if err := k.indir(adres, hedef, ozet[p.paket], p.ad, p.bas, p.son); err != nil {
			return "", err
		}
	}
	for i, p := range parcalar {
		if err := k.cikar(filepath.Join(indirilen, surum+"-"+p.dosya), 90+i, 91+i*8); err != nil {
			return "", err
		}
	}
	return surum, os.RemoveAll(indirilen)
}

func (k *kurulum) cikar(zipYolu string, bas, son int) error {
	z, err := zip.OpenReader(zipYolu)
	if err != nil {
		return err
	}
	defer z.Close()
	for i, f := range z.File {
		k.e.yaz(bas+(son-bas)*i/len(z.File), "Unpacking files")
		ad := filepath.FromSlash(f.Name)
		if !filepath.IsLocal(ad) {
			return fmt.Errorf("unexpected file path in the archive: %q", f.Name)
		}
		if f.FileInfo().IsDir() {
			continue
		}
		hedef := k.yol(ad)
		if f.Name == "mouse.cfg" && varMi(hedef) {
			continue // oyuncunun ayarı
		}
		if pack, tamam := strings.CutPrefix(f.Name, "pack/"); tamam && k.y.Dosyalar[pack] != nil {
			hedef = k.yol(orijinalKlasoru, pack)
		}
		izin := os.FileMode(0o644)
		if filepath.Ext(ad) == ".exe" || !strings.Contains(ad, ".") {
			izin = 0o755
		}
		if err := dosyaYaz(hedef, izin, func(w io.Writer) error {
			r, err := f.Open()
			if err != nil {
				return err
			}
			defer r.Close()
			_, err = io.Copy(w, r) // CRC tutmazsa hata verir
			return err
		}); err != nil {
			return fmt.Errorf("could not unpack %s: %w", f.Name, err)
		}
	}
	return nil
}

// ilkAyar ilk kurulumda dili ve pencere modunu yazar; server İngilizce olduğundan eski kurulumun Türkçe ayarını da çevirir.
func (k *kurulum) ilkAyar() error {
	if err := os.MkdirAll(k.yol("mark"), 0o755); err != nil {
		return err
	}
	if eski, err := os.ReadFile(k.yol("config.json")); err == nil {
		yeni := turkceAyar.ReplaceAll(eski, []byte(`${1}"en"`))
		if bytes.Equal(eski, yeni) {
			return nil
		}
		return dosyaYaz(k.yol("config.json"), 0o644, func(w io.Writer) error {
			_, err := w.Write(yeni)
			return err
		})
	}
	ayar := `{
  "display": {"mode": "windowed", "width": 1280, "height": 720},
  "locale": {"language": "en"}
}
`
	return os.WriteFile(k.yol("config.json"), []byte(ayar), 0o644)
}

func varMi(yol string) bool {
	_, err := os.Stat(yol)
	return !errors.Is(err, os.ErrNotExist)
}

// dosyaYaz önce geçici dosyaya yazar; yarıda kesilirse eski dosya bozulmaz.
func dosyaYaz(hedef string, izin os.FileMode, yaz func(io.Writer) error) error {
	if err := os.MkdirAll(filepath.Dir(hedef), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(hedef+".yeni", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, izin)
	if err != nil {
		return err
	}
	err = yaz(f)
	if k := f.Close(); err == nil {
		err = k
	}
	if err == nil {
		err = os.Rename(hedef+".yeni", hedef)
	}
	if err != nil {
		os.Remove(hedef + ".yeni")
	}
	return err
}
