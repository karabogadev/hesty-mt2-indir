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
	"time"
)

// Fark bir dosyanın yeni halini, orijinalden kopyalanan aralıklar ve eklenen metinle anlatır.
// Orijinal dosyanın içeriği farkta yer almaz.
type Fark struct {
	Orijinal string `json:"orijinal,omitempty"` // orijinalin sha256'sı; boşsa dosya pack'te yoktur
	Sonuc    string `json:"sonuc"`              // yeni halin sha256'sı
	Icerik   string `json:"icerik,omitempty"`   // dosyanın tamamı yama/icerik altındaki bu dosyadır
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

var errFarkli = errors.New("oyunun yeni sürümü bu başlatıcıyla uyuşmuyor; siteden yeni başlatıcıyı indir")

func (f Fark) uygula(eski []byte) ([]byte, error) {
	var yeni []byte
	if f.Icerik != "" {
		b, err := gomulu.ReadFile("yama/icerik/" + f.Icerik)
		if err != nil {
			return nil, err
		}
		yeni = b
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
	// Boyutlar baştan yazılır: oyunun zip okuyucusu sonradan gelen boyut bilgisini beklemiyor olabilir
	var sikisik bytes.Buffer
	s, _ := flate.NewWriter(&sikisik, flate.DefaultCompression)
	s.Write(yeni)
	s.Close()
	w, err := y.CreateRaw(&zip.FileHeader{
		Name: ad, Method: zip.Deflate, Modified: zaman, CRC32: crc32.ChecksumIEEE(yeni),
		CompressedSize64: uint64(sikisik.Len()), UncompressedSize64: uint64(len(yeni)),
	})
	if err != nil {
		return err
	}
	_, err = w.Write(sikisik.Bytes())
	return err
}
