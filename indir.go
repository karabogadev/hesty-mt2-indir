package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

var errYok = errors.New("the file is not in the depot")

const supheliSon = 64 << 10

// surumSec, istenen sürüm depodan kaldırıldıysa yamayı son GitHub sürümündekiyle değiştirir; depo eski
// sürümleri kısa sürede siliyor. İndirilenin özeti hep yamadan gelir, depodaki özet dosyasına güvenilmez.
func (k *kurulum) surumSec(paket, dosya string) error {
	k.e.yaz(0, "Connecting to the game depot")
	if tamam, err := k.surumDepoda(paket, dosya); tamam || err != nil {
		return err
	}
	if b, err := kucukIndir(k.sonYama); err == nil {
		if y, err := yamaOku(b); err == nil && y.Surum != k.y.Surum {
			k.y = y
			if tamam, err := k.surumDepoda(paket, dosya); tamam || err != nil {
				return err
			}
		}
	}
	return errors.New("this game version was removed from the depot; try again when a new launcher is out")
}

func (k *kurulum) surumDepoda(paket, dosya string) (bool, error) {
	for _, p := range [][2]string{{paket, dosya}, {"client-data", "client-data.zip"}} {
		tamam, err := depodaVar(k.kaynak + "/api/packages/metin2/generic/" + p[0] + "/" + k.y.Surum + "/" + p[1])
		if err != nil {
			return false, fmt.Errorf("could not reach the game depot, check your internet connection (%w)", err)
		}
		if !tamam {
			return false, nil
		}
	}
	return true, nil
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

// indir kopan bağlantıda kaldığı yerden sürer ve sonunda sha256'yı doğrular.
func (k *kurulum) indir(adres, hedef, ozet, ad string, bas, son int) error {
	if ozet == "" {
		return errors.New("the launcher has no checksum for this package")
	}
	bozuk := false
	for deneme := 0; ; {
		once := boyut(hedef)
		err := k.parcaIndir(adres, hedef, ad, bas, son)
		if err == nil {
			k.e.yaz(son, "Checking the "+ad)
			bulunan, err := dosyaOzeti(hedef)
			if err != nil {
				return err
			}
			if bulunan == ozet {
				return nil
			}
			os.Remove(hedef)
			if bozuk {
				return errors.New("the " + ad + " arrived damaged twice")
			}
			bozuk = true
			continue
		}
		if errors.Is(err, errYok) {
			return fmt.Errorf("the %s: %w", ad, err)
		}
		// Yarıda kesilen cevabın sonu dosyadan olmayabilir: sunucu araya kendi hata sayfasını yazmış olabilir
		if b := boyut(hedef); b > once {
			os.Truncate(hedef, max(once, b-supheliSon))
		}
		if boyut(hedef) > once {
			deneme = 0
		}
		if deneme++; deneme >= 6 {
			return fmt.Errorf("could not download the %s: %w", ad, err)
		}
		k.e.yaz(bas, fmt.Sprintf("Connection lost, trying again (%d)", deneme))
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
					fmt.Sprintf("Downloading the %s: %d / %d MB", ad, alinan>>20, toplam>>20))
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
