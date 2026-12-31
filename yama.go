package main

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"time"
)

// Fark bir dosyanın yeni halini, orijinalden kopyalanan aralıklar ve eklenen metinle anlatır.
// Orijinal dosyanın içeriği farkta yer almaz.
type Fark struct {
	Orijinal string `json:"orijinal,omitempty"` // orijinalin sha256'sı; boşsa dosya pack'te yoktur
	Sonuc    string `json:"sonuc"`              // yeni halin sha256'sı
	Icerik   []byte `json:"icerik,omitempty"`   // dosyanın tamamı (JSON'da base64)
	Adimlar  []Adim `json:"adimlar,omitempty"`
}

type Adim struct {
	Kopya *[2]int `json:"kopya,omitempty"` // başlangıç, uzunluk (bayt)
	Ekle  string  `json:"ekle,omitempty"`
}

func ozetle(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

var errFarkli = errors.New("the game files do not match this launcher; download the new launcher from the site")

func (f Fark) uygula(eski []byte) ([]byte, error) {
	var yeni []byte
	if f.Icerik != nil {
		yeni = f.Icerik
	} else {
		if ozetle(eski) != f.Orijinal {
			return nil, errFarkli
		}
		for _, a := range f.Adimlar {
			if a.Kopya == nil {
				yeni = append(yeni, a.Ekle...)
				continue
			}
			bas, uzunluk := a.Kopya[0], a.Kopya[1]
			if bas < 0 || uzunluk < 0 || bas+uzunluk > len(eski) {
				return nil, errFarkli
			}
			yeni = append(yeni, eski[bas:bas+uzunluk]...)
		}
	}
	if ozetle(yeni) != f.Sonuc {
		return nil, errFarkli
	}
	return yeni, nil
}

func (k *kurulum) yamala() error {
	for pack, farklar := range k.y.Dosyalar {
		// Önceki başlatıcının yamalamadığı pack henüz yerinde ve el değmemiş durumdadır
		if !varMi(k.yol(orijinalKlasoru, pack)) {
			if err := os.MkdirAll(k.yol(orijinalKlasoru), 0o755); err != nil {
				return err
			}
			if err := os.Rename(k.yol("pack", pack), k.yol(orijinalKlasoru, pack)); err != nil {
				return err
			}
		}
		if err := packYamala(k.yol(orijinalKlasoru, pack), k.yol("pack", pack), farklar); err != nil {
			return fmt.Errorf("%s: %w", pack, err)
		}
	}
	return nil
}

func packYamala(kaynak, hedef string, farklar map[string]Fark) error {
	z, err := zip.OpenReader(kaynak)
	if err != nil {
		return err
	}
	defer z.Close()
	return dosyaYaz(hedef, 0o644, func(w io.Writer) error {
		y := zip.NewWriter(w)
		gorulen := map[string]bool{}
		for _, f := range z.File {
			fark, degisecek := farklar[f.Name]
			if !degisecek {
				if err := y.Copy(f); err != nil {
					return err
				}
				continue
			}
			gorulen[f.Name] = true
			r, err := f.Open()
			if err != nil {
				return err
			}
			eski, err := io.ReadAll(r)
			r.Close()
			if err != nil {
				return err
			}
			if err := farkEkle(y, f.Name, f.Modified, fark, eski); err != nil {
				return err
			}
		}
		for ad, fark := range farklar {
			if gorulen[ad] {
				continue
			}
			if fark.Orijinal != "" {
				return errFarkli
			}
			if err := farkEkle(y, ad, time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC), fark, nil); err != nil {
				return err
			}
		}
		return y.Close()
	})
}

func farkEkle(y *zip.Writer, ad string, zaman time.Time, fark Fark, eski []byte) error {
	yeni, err := fark.uygula(eski)
	if err != nil {
		return fmt.Errorf("%s: %w", ad, err)
	}
	return zipEkle(y, zip.FileHeader{Name: ad, Modified: zaman}, yeni)
}

func zipEkle(y *zip.Writer, b zip.FileHeader, yeni []byte) error {
	// Boyutlar baştan yazılır: oyunun zip okuyucusu sonradan gelen boyut bilgisini beklemiyor olabilir
	var sikisik bytes.Buffer
	s, _ := flate.NewWriter(&sikisik, flate.DefaultCompression)
	s.Write(yeni)
	s.Close()
	b.Flags &^= 0x8
	b.Method, b.CRC32 = zip.Deflate, crc32.ChecksumIEEE(yeni)
	b.CompressedSize64, b.UncompressedSize64 = uint64(sikisik.Len()), uint64(len(yeni))
	w, err := y.CreateRaw(&b)
	if err != nil {
		return err
	}
	_, err = w.Write(sikisik.Bytes())
	return err
}
