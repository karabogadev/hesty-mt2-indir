package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
)

// Oyun saniyede 60 kare çizer; bu hız programın içinde yazılıdır, ayarı yoktur. Aşağıdaki değişiklikler
// bekleme süresini 16,5 ms'den 8,25 ms'ye, oyun saatinin bir karedeki adımını (16 ve 17 ms, sırayla)
// 8, 8, 8 ve 9 ms'ye indirir: oyun 120 kare çizer, hızı aynı kalır.
type degisim struct {
	yer        int64
	eski, yeni string
}

// Client sürümü değişince baytlar tutmaz ve oyun 60 karede kalır; yerleri yeniden bulmak gerekir.
var kareDegisimleri = map[string][]degisim{
	"windows/amd64": {
		{0x22ebeb, "4531c083fa014519c0ffc24109d04589461c4183e0014401c083c010", "ffc283e2034189561c83c221c1ea0201d09090909090909090909090"},
		{0x22ed73, "83e00183c810", "83c021c1e802"},
		{0x32e5ac, "83e10183c910", "83c121c1e902"},
		{0x4100cc, "83e10183c910", "83c121c1e902"},
		{0x58f274, "83e10183c910", "83c121c1e902"},
		{0x59bc5c, "83e10183c910", "83c121c1e902"},
		{0x5cd714, "83e00183c810", "83c021c1e802"},
		{0xb65d80, "83e10183c910", "83c121c1e902"},
		{0xc4524b, "83e10183c910", "83c121c1e902"},
		{0xd3125b, "83e20183ca10", "83c221c1ea02"},
		{0xd3324b, "83e10183c910", "83c121c1e902"},
		{0xd332a5, "83e10183c910", "83c121c1e902"},
		{0xd332d4, "83e10183c910", "83c121c1e902"},
		{0x163d990, "0000000000803040", "0000000000802040"},
	},
	"darwin/arm64": {
		{0xfe694, "0806e8f2", "0804e8f2"},
		{0x200cf4, "1f010071090080122805881a081c00b908010012", "0805001108050012081c00b908850011087d0253"},
		{0x200d10, "08410011", "08010011"},
		{0x200ee0, "0b0280524b010033", "4b8500116b7d0253"},
		{0x200f0c, "0b0280524b010033", "4b8500116b7d0253"},
		{0x200fa8, "0906e8f2", "0904e8f2"},
		{0x200fe0, "0906e8f2", "0904e8f2"},
		{0x201000, "0a06e8f2", "0a04e8f2"},
	},
	"darwin/amd64": {
		{0x2323b6, "31d283f90119d2ffc109ca89571c83e20101d083c010", "ffc183e103894f1c83c121c1e90201c8909090909090"},
		{0x232537, "83e00183c810", "83c021c1e802"},
		{0x232572, "83e00183c810", "83c021c1e802"},
		{0x1246190, "0000000000803040", "0000000000802040"},
	},
}

var errBilinmeyenProgram = errors.New("this game version only runs at 60 FPS")

// kareAyarla istenen hız 0 ise ekrana uyar: 100 Hz ve üstünde 120, yoksa 60 kare.
func (k *kurulum) kareAyarla(istenen int) error {
	if istenen == 0 {
		istenen = ekranHizi()
	}
	return kareHizi(k.yol(clientAdi()), kareDegisimleri[runtime.GOOS+"/"+runtime.GOARCH], istenen >= 100)
}

// kareHizi programı tanımazsa ya da program zaten istenen haldeyse dosyaya dokunmaz.
func kareHizi(program string, degisimler []degisim, hizli bool) error {
	f, err := os.Open(program)
	if err != nil {
		return err
	}
	defer f.Close()
	yazilacak := map[int64][]byte{}
	for _, d := range degisimler {
		olmasi, oteki := coz(d.eski), coz(d.yeni)
		if hizli {
			olmasi, oteki = oteki, olmasi
		}
		var simdi = make([]byte, len(olmasi))
		if _, err := f.ReadAt(simdi, d.yer); err != nil {
			return errBilinmeyenProgram
		}
		if bytes.Equal(simdi, olmasi) {
			continue
		}
		if !bytes.Equal(simdi, oteki) {
			return errBilinmeyenProgram
		}
		yazilacak[d.yer] = olmasi
	}
	if len(yazilacak) == 0 {
		return nil
	}
	b, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	f.Close() // Windows açık dosyanın yerine yenisini koydurmaz
	for yer, yeni := range yazilacak {
		copy(b[yer:], yeni)
	}
	if err := imzaYenile(b); err != nil {
		return err
	}
	return dosyaYaz(program, 0o755, func(w io.Writer) error {
		_, err := w.Write(b)
		return err
	})
}

func coz(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return b
}

// imzaYenile imzalı bir Mac programında sayfa özetlerini yeniden hesaplar; Apple işlemcili Mac'ler özeti
// tutmayan programı açmaz. İmzası olmayan programda yapacak bir şey yoktur.
func imzaYenile(b []byte) (err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("the signature of the game could not be read")
		}
	}()
	if len(b) < 32 || binary.LittleEndian.Uint32(b) != 0xfeedfacf {
		return nil
	}
	imza := 0
	for komut, kalan := 32, binary.LittleEndian.Uint32(b[16:]); kalan > 0; kalan-- {
		if binary.LittleEndian.Uint32(b[komut:]) == 0x1d { // LC_CODE_SIGNATURE
			imza = int(binary.LittleEndian.Uint32(b[komut+8:]))
		}
		komut += int(binary.LittleEndian.Uint32(b[komut+4:]))
	}
	if imza == 0 {
		return nil
	}
	sayi := func(yer int) int { return int(binary.BigEndian.Uint32(b[yer:])) }
	for i := range sayi(imza + 8) {
		dizin := imza + sayi(imza+16+8*i)
		if sayi(dizin) != 0xfade0c02 { // CodeDirectory
			continue
		}
		if b[dizin+36] != sha256.Size || b[dizin+37] != 2 || b[dizin+39] != 12 {
			return fmt.Errorf("unexpected signature type %d", b[dizin+37])
		}
		ozetler, sayfalar, son := dizin+sayi(dizin+16), sayi(dizin+28), sayi(dizin+32)
		for s := range sayfalar {
			ozet := sha256.Sum256(b[s<<12 : min((s+1)<<12, son)])
			copy(b[ozetler+s*sha256.Size:], ozet[:])
		}
	}
	return nil
}
