package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
)

// hizliSurum artınca kurulu oyunların paketleri yeniden elden geçer.
const hizliSurum = 1

// hizlandir model ve hareket dosyalarını açılmış halleriyle değiştirir; içerikleri aynı kalır.
// Açılmış dosyayı atlar, bu yüzden yarıda kesilirse kaldığı paketten sürer.
func (k *kurulum) hizlandir() error {
	paketler, err := os.ReadDir(k.yol("pack"))
	if err != nil {
		return err
	}
	var (
		isler    sync.WaitGroup
		hatalar  = make([]error, len(paketler))
		sira     = make(chan int)
		biten    atomic.Int64
		ilerleme = make(chan struct{}, len(paketler))
	)
	for range min(runtime.NumCPU(), 8) {
		isler.Go(func() {
			for i := range sira {
				if ad := paketler[i].Name(); filepath.Ext(ad) == ".zip" {
					if err := packHizlandir(k.yol("pack", ad)); err != nil {
						hatalar[i] = fmt.Errorf("%s: %w", ad, err)
					}
				}
				biten.Add(1)
				ilerleme <- struct{}{}
			}
		})
	}
	go func() {
		for i := range paketler {
			sira <- i
		}
		close(sira)
	}()
	for range paketler {
		<-ilerleme
		k.e.yaz(99, fmt.Sprintf("Preparing models and animations: %d%%", 100*biten.Load()/int64(len(paketler))))
	}
	isler.Wait()
	return errors.Join(hatalar...)
}

func packHizlandir(yol string) error {
	z, err := zip.OpenReader(yol)
	if err != nil {
		return err
	}
	defer z.Close()
	acilan := 0
	err = dosyaYaz(yol, 0o644, func(w io.Writer) error {
		y := zip.NewWriter(w)
		for _, f := range z.File {
			acik, err := gr2Oku(f)
			if err != nil {
				return err
			}
			if acik == nil {
				err = y.Copy(f)
			} else {
				acilan++
				err = zipEkle(y, f.FileHeader, acik)
			}
			if err != nil {
				return err
			}
		}
		if acilan == 0 {
			return errDegismedi
		}
		z.Close() // Windows açık dosyanın yerine yenisini koydurmaz
		return y.Close()
	})
	if errors.Is(err, errDegismedi) {
		return nil
	}
	return err
}

var errDegismedi = errors.New("nothing to change")

// gr2Oku açılacak bir şey yoksa ya da dosya tanınmıyorsa nil döndürür; oyun o dosyayı eski haliyle okur.
func gr2Oku(f *zip.File) ([]byte, error) {
	if !strings.EqualFold(filepath.Ext(f.Name), ".gr2") {
		return nil, nil
	}
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	d, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	acik, err := gr2Ac(d)
	if err != nil {
		return nil, nil
	}
	return acik, nil
}
