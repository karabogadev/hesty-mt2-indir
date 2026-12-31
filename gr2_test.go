package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

const gr2OrnekOzeti = "6d0c1c49ae3781068d230c7640d497d474badc37b405c55dcd8dd7e21cb9d48b"

// gr2Ornek oyun verisi içermeyen bir .gr2 kurar. Sıkışık bölüm sözde rastgele bir akıştır; açılmış halinin
// özeti oyunun kendi açma fonksiyonuyla aynıdır.
func gr2Ornek() []byte {
	sikisik := make([]byte, 6036)
	for i := range 3 {
		copy(sikisik[i*12:], []byte{0x00, 0xff, 0xff, 0x07, 0x40, 0, 0x40, 0x01, 40, 30, 20, 10})
	}
	for i, t := 36, uint32(2859); i < len(sikisik); i++ {
		t ^= t << 13
		t ^= t >> 17
		t ^= t << 5
		sikisik[i] = byte(t >> 11)
	}
	duz, isaret, karma := []byte("düz bölüm"), bytes.Repeat([]byte{1}, 24), bytes.Repeat([]byte{2}, 16)
	const baslik = 32 + 56 + 2*44
	yer := func(n int) uint32 { return uint32(baslik + n) }
	bolumler := []gr2Bolum{
		{0, yer(0), uint32(len(duz)), uint32(len(duz)), 4, uint32(len(duz)), uint32(len(duz)), yer(len(duz)), 2, yer(len(duz) + 24), 1},
		{2, yer(len(duz) + 40), uint32(len(sikisik)), 9000, 4, 2000, 5000, yer(0), 0, yer(0), 0},
	}
	d := make([]byte, 32+56)
	copy(d, gr2Imzalar[0])
	le := binary.LittleEndian
	le.PutUint32(d[16:], baslik)
	le.PutUint32(d[32:], 6)
	le.PutUint32(d[44:], 56)
	le.PutUint32(d[48:], 2)
	for _, b := range bolumler {
		d, _ = binary.Append(d, le, b)
	}
	d = append(append(append(append(d, duz...), isaret...), karma...), sikisik...)
	le.PutUint32(d[36:], uint32(len(d)))
	return d
}

func TestGr2Ac(t *testing.T) {
	d := gr2Ornek()
	y, err := gr2Ac(d)
	if err != nil {
		t.Fatal(err)
	}
	le := binary.LittleEndian
	if int(le.Uint32(y[36:])) != len(y) {
		t.Fatal("dosya boyu yanlış")
	}
	var b [2]gr2Bolum
	binary.Decode(y[88:], le, &b)
	if s := y[b[0].Yer:][:b[0].Boy]; string(s) != "düz bölüm" {
		t.Fatalf("düz bölüm değişmiş: %q", s)
	}
	if y[b[0].IsaretYeri] != 1 || y[b[0].KarmaYeri] != 2 || b[0].IsaretSayisi != 2 || b[0].KarmaSayisi != 1 {
		t.Fatalf("işaretler kaymış: %+v", b[0])
	}
	if s := y[b[1].Yer:][:b[1].Boy]; b[1].Bicim != gr2Sikismamis || ozetle(s) != gr2OrnekOzeti {
		t.Fatalf("bölüm yanlış açıldı: %+v %s", b[1], ozetle(s))
	}
	if tekrar, err := gr2Ac(y); tekrar != nil || err != nil {
		t.Fatalf("açılmış dosya yeniden açıldı: %v", err)
	}
}

func TestGr2BozukDosya(t *testing.T) {
	d := gr2Ornek()
	for _, n := range []int{0, 3, 40, 100, 200, len(d) - 1} {
		if y, err := gr2Ac(d[:n]); y != nil {
			t.Fatalf("%d bayta kesilmiş dosya açıldı: %v", n, err)
		}
	}
	for i := 16; i < 300; i++ { // hiçbir bozuk başlık çökertmemeli
		b := bytes.Clone(d)
		b[i] ^= 0xff
		gr2Ac(b)
	}
}

func TestPackHizlandir(t *testing.T) {
	yol := filepath.Join(t.TempDir(), "pc.zip")
	ornek := gr2Ornek()
	if err := os.WriteFile(yol, zipYap(t, map[string]string{"정면.GR2": string(ornek), "bozuk.gr2": string(ornek[:500]), "c.dds": "resim"}), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := packHizlandir(yol); err != nil {
		t.Fatal(err)
	}
	ilk, _ := os.ReadFile(yol)
	z, err := zip.OpenReader(yol)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	for _, f := range z.File {
		if f.Name == "정면.GR2" && f.Flags&0x800 == 0 {
			t.Fatal("adın UTF-8 işareti kaybolmuş")
		}
	}
	acik, _ := gr2Ac(ornek)
	for ad, beklenen := range map[string]string{"정면.GR2": string(acik), "bozuk.gr2": string(ornek[:500]), "c.dds": "resim"} {
		f, err := z.Open(ad)
		if err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		if _, err := b.ReadFrom(f); err != nil || b.String() != beklenen {
			t.Fatalf("%s beklenen halde değil: %v", ad, err)
		}
	}
	if err := packHizlandir(yol); err != nil {
		t.Fatal(err)
	}
	if ikinci, _ := os.ReadFile(yol); !bytes.Equal(ilk, ikinci) || varMi(yol+".yeni") {
		t.Fatal("hazır pack yeniden yazıldı")
	}
}

func TestEskiKurulumunPaketleriHizlanir(t *testing.T) {
	d, k := kur(t)
	durum := func() (s Durum) {
		b, _ := os.ReadFile(k.yol(".kurulum.json"))
		json.Unmarshal(b, &s)
		return s
	}
	if err := k.tamamla(); err != nil {
		t.Fatal(err)
	}
	if durum().Hizli != 0 { // sahte pc.zip okunamaz: oyun yine kurulur, iş bitmiş sayılmaz
		t.Fatal("okunamayan pack hazır sayıldı")
	}
	d.Close()
	os.WriteFile(k.yol("pack", "pc.zip"), zipYap(t, map[string]string{"a.gr2": string(gr2Ornek())}), 0o644)
	os.WriteFile(k.yol("config.json"), []byte(`{"locale": {"language": "tr"}}`), 0o644)
	if err := k.tamamla(); err != nil {
		t.Fatal(err)
	}
	dogrula(t, k)
	if s := durum(); s.Hizli != hizliSurum || s.Yama != "y1" {
		t.Fatalf("%+v", s)
	}
	z, err := zip.OpenReader(k.yol("pack", "pc.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	if acik, _ := gr2Ac(gr2Ornek()); z.File[0].UncompressedSize64 != uint64(len(acik)) {
		t.Fatal("pack elden geçmemiş")
	}
	if b, _ := os.ReadFile(k.yol("config.json")); string(b) != `{"locale": {"language": "tr"}}` {
		t.Fatal("yalnız paketler elden geçecekken ayar değişti")
	}
}
