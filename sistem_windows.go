package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func ayir(c *exec.Cmd) {
	const ayrikSurec = 0x00000008 // DETACHED_PROCESS
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: ayrikSurec | syscall.CREATE_NEW_PROCESS_GROUP}
}

func bosAlan(klasor string) (uint64, error) {
	p, err := syscall.UTF16PtrFromString(klasor)
	if err != nil {
		return 0, err
	}
	var bos uint64
	r, _, err := syscall.NewLazyDLL("kernel32.dll").NewProc("GetDiskFreeSpaceExW").
		Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&bos)), 0, 0)
	if r == 0 {
		return 0, err
	}
	return bos, nil
}

// hizliEkranKarti iki ekran kartlı dizüstünde oyunu güçlü karta verir. Windows ayarlarında oyun için
// daha önce bir seçim yapıldıysa ona dokunmaz.
func hizliEkranKarti(program string) {
	const anahtar = `HKCU\Software\Microsoft\DirectX\UserGpuPreferences`
	if exec.Command("reg", "query", anahtar, "/v", program).Run() != nil {
		exec.Command("reg", "add", anahtar, "/v", program, "/t", "REG_SZ", "/d", "GpuPreference=2;", "/f").Run()
	}
}

// oyunKlasoru başlatıcının yanındaki "oyun" klasörüdür; klasör bütün halinde taşınabilir.
func oyunKlasoru() (string, error) {
	yol, err := os.Executable()
	if err != nil {
		return "", err
	}
	// Zip'in içinden çift tıklanınca Windows başlatıcıyı geçici klasöre açar
	if gecici := strings.ToLower(filepath.Clean(os.TempDir())); strings.HasPrefix(strings.ToLower(yol), gecici+`\`) {
		return "", errors.New("extract the zip file to a folder first, then open Hesty MT2 from there")
	}
	return filepath.Join(filepath.Dir(yol), "oyun"), nil
}

// ekranHizi ana ekranın saniyedeki yenileme sayısıdır; okunamazsa 0.
func ekranHizi() int {
	const (
		suankiAyar = 0xFFFFFFFF // ENUM_CURRENT_SETTINGS
		boyut      = 220        // sizeof(DEVMODEW)
	)
	var ayar [boyut]byte
	*(*uint16)(unsafe.Pointer(&ayar[68])) = boyut // dmSize
	r, _, _ := syscall.NewLazyDLL("user32.dll").NewProc("EnumDisplaySettingsW").
		Call(0, suankiAyar, uintptr(unsafe.Pointer(&ayar)))
	if r == 0 {
		return 0
	}
	return int(*(*uint32)(unsafe.Pointer(&ayar[184]))) // dmDisplayFrequency
}
