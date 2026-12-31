package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

var errYok = errors.New("dosya depoda yok")

// surumSec istenen sürümü, depodan kaldırıldıysa oradaki en yeni sürümü seçer.
// Depo eski sürümleri kısa sürede siliyor.
func (k *kurulum) surumSec(paket, dosya string) (string, map[string]string, error) {
	k.e.yaz(0, "Oyun deposuna bağlanılıyor")
	kok := k.kaynak + "/api/packages/metin2/generic/"
	var tamam bool
	var err error
	for _, p := range [][2]string{{paket, dosya}, {"client-data", "client-data.zip"}} {
		if tamam, err = depodaVar(kok + p[0] + "/" + k.y.Surum + "/" + p[1]); err != nil {
			return "", nil, fmt.Errorf("oyun deposuna ulaşılamadı, internetini kontrol et (%w)", err)
		}
		if !tamam {
			break
		}
	}
	if tamam {
		return k.y.Surum, k.y.Ozetler, nil
	}
	b, err := kucukIndir(k.kaynak + "/api/v1/packages/metin2?type=generic&q=client-data&limit=20")
	if err != nil {
		return "", nil, err
	}
	var liste []struct{ Name, Version string }
	if err := json.Unmarshal(b, &liste); err != nil {
		return "", nil, err
	}
	for _, l := range liste {
		if l.Name != "client-data" {
			continue
		}
		o1, err1 := ozetIndir(kok + paket + "/" + l.Version + "/" + dosya + ".sha256")
		o2, err2 := ozetIndir(kok + "client-data/" + l.Version + "/client-data.zip.sha256")
		if err1 == nil && err2 == nil {
			return l.Version, map[string]string{paket: o1, "client-data": o2}, nil
		}
	}
	return "", nil, errors.New("oyun deposunda uygun sürüm kalmamış; siteden yeni başlatıcıyı indir")
}

func depodaVar(adres string) (bool, error) {
	c := http.Client{Timeout: 30 * time.Second}
	r, err := c.Head(adres)
	if err != nil {
		return false, err
	}
	r.Body.Close()
	switch r.StatusCode {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	}
	return false, errors.New(r.Status)
}

func kucukIndir(adres string) ([]byte, error) {
	c := http.Client{Timeout: 30 * time.Second}
	r, err := c.Get(adres)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return nil, errors.New(r.Status)
	}
	return io.ReadAll(io.LimitReader(r.Body, 4<<20))
}

func ozetIndir(adres string) (string, error) {
	b, err := kucukIndir(adres)
	if err != nil {
		return "", err
	}
	alan := strings.Fields(string(b))
	if len(alan) == 0 || len(alan[0]) != 64 {
		return "", errors.New("özet dosyası beklenen gibi değil")
	}
	return strings.ToLower(alan[0]), nil
}

// indir kopan bağlantıda kaldığı yerden sürer ve sonunda sha256'yı doğrular.
func (k *kurulum) indir(adres, hedef, ozet, ad string, bas, son int) error {
	if ozet == "" {
		return errors.New("başlatıcıda bu paketin özeti yok")
	}
	bozuk := false
	for deneme := 0; ; {
		once := boyut(hedef)
		err := k.parcaIndir(adres, hedef, ad, bas, son)
		if err == nil {
			k.e.yaz(son, ad+" doğrulanıyor")
			bulunan, err := dosyaOzeti(hedef)
			if err != nil {
				return err
			}
			if bulunan == ozet {
				return nil
			}
			os.Remove(hedef)
			if bozuk {
				return errors.New(ad + " iki kez bozuk indi")
			}
			bozuk = true
			continue
		}
		if errors.Is(err, errYok) {
			return fmt.Errorf("%s: %w", ad, err)
		}
		if boyut(hedef) > once {
			deneme = 0
		}
		if deneme++; deneme >= 6 {
			return fmt.Errorf("%s indirilemedi: %w", ad, err)
		}
		k.e.yaz(bas, fmt.Sprintf("Bağlantı koptu, yeniden deneniyor (%d)", deneme))
		time.Sleep(time.Duration(deneme) * 2 * time.Second)
	}
}

func (k *kurulum) parcaIndir(adres, hedef, ad string, bas, son int) error {
	f, err := os.OpenFile(hedef, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	alinan, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}

	ctx, iptal := context.WithCancel(context.Background())
	defer iptal()
	bekci := time.AfterFunc(45*time.Second, iptal) // veri gelmeyen bağlantıyı bırak
	defer bekci.Stop()
	istek, err := http.NewRequestWithContext(ctx, http.MethodGet, adres, nil)
	if err != nil {
		return err
	}
	if alinan > 0 {
		istek.Header.Set("Range", fmt.Sprintf("bytes=%d-", alinan))
	}
	r, err := http.DefaultClient.Do(istek)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	switch r.StatusCode {
	case http.StatusPartialContent:
	case http.StatusRequestedRangeNotSatisfiable:
		return nil // dosya zaten tam; doğrulama karar verir
	case http.StatusOK:
		if alinan, err = 0, f.Truncate(0); err != nil {
			return err
		}
		if _, err = f.Seek(0, io.SeekStart); err != nil {
			return err
		}
	case http.StatusNotFound:
		return errYok
	default:
		return errors.New(r.Status)
	}
	toplam := alinan + r.ContentLength
	tampon := make([]byte, 1<<20)
	for {
		n, okuma := r.Body.Read(tampon)
		if n > 0 {
			bekci.Reset(45 * time.Second)
			if _, err := f.Write(tampon[:n]); err != nil {
				return err
			}
			alinan += int64(n)
			if r.ContentLength > 0 {
				k.e.yaz(bas+int(int64(son-bas)*alinan/toplam),
					fmt.Sprintf("%s indiriliyor: %d / %d MB", ad, alinan>>20, toplam>>20))
			}
		}
		if okuma == io.EOF {
			return nil
		}
		if okuma != nil {
			return okuma
		}
	}
}

func boyut(yol string) int64 {
	if s, err := os.Stat(yol); err == nil {
		return s.Size()
	}
	return 0
}

func dosyaOzeti(yol string) (string, error) {
	f, err := os.Open(yol)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
