package main

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Yamanan pack dosyalarının el değmemiş hali burada durur; yeni yama hep bunların üstüne uygulanır.
const orijinalKlasoru = ".orijinal"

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
		return fmt.Errorf("oyun klasörü açılamadı: %w", err)
	}
	var d Durum
	if b, err := os.ReadFile(k.yol(".kurulum.json")); err == nil {
		json.Unmarshal(b, &d)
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
		d.Istenen, d.Kurulan = gomulu.Surum, kurulan
	}
	k.e.yaz(99, "Hesty MT2 ayarları yapılıyor")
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

func (k *kurulum) dosyalariKur() (string, error) {
	const gereken = 2600 << 20 // zip ve açılmış hali bir süre yan yana durur
	if bos, err := bosAlan(k.klasor); err == nil && bos < gereken {
		return "", fmt.Errorf("diskte yer yok: 2,6 GB gerekiyor, %.1f GB boş", float64(bos)/(1<<30))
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
		{paket, dosya, "Oyun programı", 0, 3},
		{"client-data", "client-data.zip", "Oyun dosyaları", 3, 90},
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
		k.e.yaz(bas+(son-bas)*i/len(z.File), "Dosyalar açılıyor")
		ad := filepath.FromSlash(f.Name)
		if !filepath.IsLocal(ad) {
			return fmt.Errorf("arşivde beklenmeyen dosya yolu: %q", f.Name)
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
			return fmt.Errorf("%s açılamadı: %w", f.Name, err)
		}
	}
	return nil
}

// ilkAyar yalnızca ilk kurulumda Türkçe ve pencere modunu yazar.
func (k *kurulum) ilkAyar() error {
	if err := os.MkdirAll(k.yol("mark"), 0o755); err != nil {
		return err
	}
	if varMi(k.yol("config.json")) {
		return nil
	}
	ayar := `{
  "display": {"mode": "windowed", "width": 1280, "height": 720},
  "locale": {"language": "tr"}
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
