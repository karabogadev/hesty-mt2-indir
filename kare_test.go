package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestKareHizi(t *testing.T) {
	program := filepath.Join(t.TempDir(), "oyun")
	degisimler := []degisim{{2, "0102", "0304"}, {6, "ff", "ee"}}
	altmis, yuzYirmi := []byte{9, 9, 1, 2, 9, 9, 0xff, 9}, []byte{9, 9, 3, 4, 9, 9, 0xee, 9}
	os.WriteFile(program, altmis, 0o755)
	for _, adim := range []struct {
		hizli bool
		sonuc []byte
	}{{false, altmis}, {true, yuzYirmi}, {true, yuzYirmi}, {false, altmis}} {
		if err := kareHizi(program, degisimler, adim.hizli); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(program); !bytes.Equal(b, adim.sonuc) {
			t.Fatalf("hızlı %v: %v", adim.hizli, b)
		}
	}
	if b, _ := os.Stat(program); runtime.GOOS != "windows" && b.Mode().Perm()&0o100 == 0 {
		t.Fatal("program çalıştırılabilir değil")
	}
}

func TestBilinmeyenProgramaDokunmaz(t *testing.T) {
	program := filepath.Join(t.TempDir(), "oyun")
	for _, b := range [][]byte{{1, 2, 7}, {1}} { // ikinci değişikliğin yeri farklı, dosya kısa
		os.WriteFile(program, b, 0o755)
		if err := kareHizi(program, []degisim{{0, "01", "05"}, {2, "08", "09"}}, true); !errors.Is(err, errBilinmeyenProgram) {
			t.Fatal(err)
		}
		if s, _ := os.ReadFile(program); !bytes.Equal(s, b) {
			t.Fatalf("dosya değişti: %v", s)
		}
	}
}

func TestKareDegisimleri(t *testing.T) {
	for sistem, degisimler := range kareDegisimleri {
		son := int64(0)
		for _, d := range degisimler {
			if len(coz(d.eski)) != len(coz(d.yeni)) || d.eski == d.yeni || d.yer < son {
				t.Errorf("%s: %x", sistem, d.yer)
			}
			son = d.yer + int64(len(d.eski)/2)
		}
	}
}

// Testin kendi programı da oyun gibi geçici imzalıdır.
func TestImzaYenile(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("yalnız Mac")
	}
	kendim, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(kendim)
	if err != nil {
		t.Fatal(err)
	}
	program := filepath.Join(t.TempDir(), "program")
	os.WriteFile(program, b, 0o755)
	if exec.Command("/usr/bin/codesign", "--verify", program).Run() != nil {
		t.Skip("testin programı imzasız")
	}
	yer := int64(bytes.Index(b, []byte("this game version only runs")))
	if err := kareHizi(program, []degisim{{yer, "74686973", "54484953"}}, true); err != nil {
		t.Fatal(err)
	}
	if s, err := exec.Command("/usr/bin/codesign", "--verify", program).CombinedOutput(); err != nil {
		t.Fatalf("imza tutmuyor: %s", s)
	}
}
