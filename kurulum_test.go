package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func zipYap(t *testing.T, dosyalar map[string]string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for ad, icerik := range dosyalar {
		w, err := z.Create(ad)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(icerik))
	}
	z.Close()
	return b.Bytes()
}

// depo sahte Old Metin2 deposudur.
type depo struct {
	*httptest.Server
	dosyalar map[string][]byte // paket/sürüm/dosya
	kes      atomic.Int32      // bu kadar istekte bağlantıyı ortada, bir hata sayfasıyla kes
	boz      atomic.Int32      // bu kadar istekte içeriği boz
	aralik   atomic.Int32      // Range ile gelen istek sayısı
	bastan   atomic.Int32      // dosyayı baştan isteyen istek sayısı
	yeniYama *Yama             // GitHub'daki son sürüm
}

const surum = "1.0"

func kur(t *testing.T) (*depo, *kurulum) {
	t.Helper()
	paket, dosya, err := clientPaketi()
	if err != nil {
		t.Skip(err)
	}
	eski := "bir\niki\nuc\n"
	yeni := "bir\nHESTY\nuc\n"
	sikismaz := make([]byte, 600<<10)
	rand.NewChaCha8([32]byte{}).Read(sikismaz)
	veri := zipYap(t, map[string]string{
		"pack/root.zip": string(zipYap(t, map[string]string{"serverinfo.py": eski, "diger.py": "aynen kalsin"})),
		"pack/pc.zip":   string(sikismaz),
		"BGM/a.mp3":     "muzik", "mouse.cfg": "0 0",
	})
	d := &depo{dosyalar: map[string][]byte{
		paket + "/1.0/" + dosya:           zipYap(t, map[string]string{paketAdi(): "program"}),
		"client-data/1.0/client-data.zip": veri,
	}}
	d.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/yama.json" {
			if d.yeniYama == nil {
				http.NotFound(w, r)
				return
			}
			json.NewEncoder(w).Encode(d.yeniYama)
			return
		}
		ad := strings.TrimPrefix(r.URL.Path, "/api/packages/metin2/generic/")
		b, var_ := d.dosyalar[ad]
		if !var_ {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Range") != "" {
			d.aralik.Add(1)
		} else if r.Method == http.MethodGet {
			d.bastan.Add(1)
		}
		if r.Method == http.MethodGet && len(b) > 1000 && d.boz.Add(-1) >= 0 {
			b = append([]byte("bozuk"), b[5:]...)
		}
		if r.Method == http.MethodGet && len(b) > 1000 && d.kes.Add(-1) >= 0 {
			w.Header().Set("Content-Length", fmt.Sprint(len(b)))
			w.Write(b[:len(b)/2])
			w.Write([]byte("<title>Server Error</title>"))
			w.(http.Flusher).Flush()
			panic(http.ErrAbortHandler)
		}
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(b))
	}))
	t.Cleanup(d.Close)
	y := &Yama{Surum: surum, Kimlik: "y1", Ozetler: map[string]string{
		paket: ozetle(d.dosyalar[paket+"/1.0/"+dosya]), "client-data": ozetle(veri),
	}, Dosyalar: map[string]map[string]Fark{"root.zip": {
		"serverinfo.py": {Orijinal: ozetle([]byte(eski)), Sonuc: ozetle([]byte(yeni)),
			Adimlar: []Adim{{Kopya: &[2]int{0, 4}}, {Ekle: "HESTY\n"}, {Kopya: &[2]int{8, 3}}}},
	}}}
	return d, &kurulum{e: yeniEkran(filepath.Join(t.TempDir(), "durum")), y: y, kaynak: d.URL, sonYama: d.URL + "/yama.json", klasor: filepath.Join(t.TempDir(), "şöyle bir klasör", "oyun")}
}

func packOku(t *testing.T, k *kurulum, ad string) string {
	t.Helper()
	z, err := zip.OpenReader(k.yol("pack", "root.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	f, err := z.Open(ad)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var b bytes.Buffer
	b.ReadFrom(f)
	return b.String()
}

func dogrula(t *testing.T, k *kurulum) {
	t.Helper()
	if s := packOku(t, k, "serverinfo.py"); s != "bir\nHESTY\nuc\n" {
		t.Fatalf("yama uygulanmamış: %q", s)
	}
	if s := packOku(t, k, "diger.py"); s != "aynen kalsin" {
		t.Fatalf("diğer dosya değişmiş: %q", s)
	}
	for _, ad := range []string{clientAdi(), "config.json", "pack/pc.zip", "BGM/a.mp3", "mark"} {
		if !varMi(k.yol(ad)) {
			t.Fatalf("%s yok", ad)
		}
	}
	if varMi(k.yol(paketAdi())) {
		t.Fatal("oyun programı eski adıyla duruyor")
	}
	if varMi(k.yol(".indirilen")) {
		t.Fatal("indirilen arşivler silinmemiş")
	}
}

func TestIlkKurulumVeTekrar(t *testing.T) {
	d, k := kur(t)
	if err := k.tamamla(); err != nil {
		t.Fatal(err)
	}
	dogrula(t, k)
	d.Close() // ikinci açılış internet istememeli
	if err := k.tamamla(); err != nil {
		t.Fatal(err)
	}
}

func TestKopanBaglantiKaldigiYerdenSurer(t *testing.T) {
	d, k := kur(t)
	d.kes.Store(1)
	if err := k.tamamla(); err != nil {
		t.Fatal(err)
	}
	dogrula(t, k)
	if d.aralik.Load() != 1 || d.bastan.Load() != 2 {
		t.Fatalf("baştan indirdi: %d kez baştan, %d kez kaldığı yerden", d.bastan.Load(), d.aralik.Load())
	}
}

func TestBozukInenDosyaYenidenIner(t *testing.T) {
	d, k := kur(t)
	d.boz.Store(1)
	if err := k.tamamla(); err != nil {
		t.Fatal(err)
	}
	dogrula(t, k)
}

func TestSurekliBozukDosyaKurulmaz(t *testing.T) {
	d, k := kur(t)
	d.boz.Store(100)
	if err := k.tamamla(); err == nil || varMi(k.yol("pack", "pc.zip")) {
		t.Fatalf("bozuk dosya kuruldu: %v", err)
	}
}

func kaldir(d *depo) {
	for ad, b := range d.dosyalar {
		if strings.Contains(ad, "/1.0/") {
			d.dosyalar[strings.Replace(ad, "/1.0/", "/2.0/", 1)] = b
			delete(d.dosyalar, ad)
		}
	}
}

func TestDepodanKalkanSurumYerineGitHubdakiYama(t *testing.T) {
	d, k := kur(t)
	kaldir(d)
	yeni := *k.y
	yeni.Surum, yeni.Kimlik = "2.0", "y2"
	d.yeniYama = &yeni
	eski := k.y
	if err := k.tamamla(); err != nil {
		t.Fatal(err)
	}
	dogrula(t, k)
	var s Durum
	b, _ := os.ReadFile(k.yol(".kurulum.json"))
	json.Unmarshal(b, &s)
	if s.Kurulan != "2.0" || s.Istenen != "1.0" {
		t.Fatalf("%+v", s)
	}
	d.Close() // sonraki açılış internet istememeli
	k.y = eski
	if err := k.tamamla(); err != nil {
		t.Fatal(err)
	}
}

// Depodaki yeni sürüm, özeti GitHub'da yayımlanmadıysa kurulmaz
func TestOzetiYayimlanmayanSurumKurulmaz(t *testing.T) {
	d, k := kur(t)
	kaldir(d)
	if err := k.tamamla(); err == nil || varMi(k.yol(clientAdi())) {
		t.Fatalf("doğrulanmamış sürüm kuruldu: %v", err)
	}
	yeni := *k.y
	yeni.Surum, yeni.Ozetler = "2.0", map[string]string{"client-data": strings.Repeat("0", 64)}
	for p := range k.y.Ozetler {
		yeni.Ozetler[p] = strings.Repeat("0", 64)
	}
	d.yeniYama = &yeni
	if err := k.tamamla(); err == nil || varMi(k.yol(clientAdi())) {
		t.Fatalf("özeti tutmayan sürüm kuruldu: %v", err)
	}
}

func TestYeniYamaYenidenIndirmez(t *testing.T) {
	d, k := kur(t)
	if err := k.tamamla(); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(k.yol("config.json"), []byte("oyuncunun ayarı"), 0o644)
	d.Close()
	k.y.Kimlik = "y2"
	if err := k.tamamla(); err != nil {
		t.Fatal(err)
	}
	dogrula(t, k)
	if b, _ := os.ReadFile(k.yol("config.json")); string(b) != "oyuncunun ayarı" {
		t.Fatal("oyuncunun ayarı ezildi")
	}
}

func TestYeniKurulumIngilizce(t *testing.T) {
	_, k := kur(t)
	if err := k.tamamla(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(k.yol("config.json")); !strings.Contains(string(b), `"language": "en"`) {
		t.Fatalf("dil en değil: %s", b)
	}
}

// Önceki başlatıcıyla kurulan oyunda sonradan yamaya eklenen pack .orijinal klasöründe değildir
func TestEskiKurulumaYeniPackYamasi(t *testing.T) {
	d, k := kur(t)
	farklar := k.y.Dosyalar
	k.y.Dosyalar = map[string]map[string]Fark{}
	if err := k.tamamla(); err != nil {
		t.Fatal(err)
	}
	if varMi(k.yol(orijinalKlasoru, "root.zip")) {
		t.Fatal("yamalanmayan pack .orijinal klasöründe")
	}
	os.WriteFile(k.yol("config.json"), []byte(`{"display": {"width": 1920}, "locale": {"language": "tr"}}`), 0o644)
	os.Rename(k.yol(clientAdi()), k.yol(paketAdi()))
	d.Close()
	k.y.Dosyalar, k.y.Kimlik = farklar, "y2"
	if err := k.tamamla(); err != nil {
		t.Fatal(err)
	}
	dogrula(t, k)
	if b, _ := os.ReadFile(k.yol("config.json")); string(b) != `{"display": {"width": 1920}, "locale": {"language": "tr"}}` {
		t.Fatalf("oyuncunun seçtiği dil değişti: %s", b)
	}
	k.y.Kimlik = "y3"
	if err := k.tamamla(); err != nil {
		t.Fatal(err)
	}
	dogrula(t, k)
}

func TestDegisenOyunDosyasinaYamaUygulanmaz(t *testing.T) {
	f := Fark{Orijinal: ozetle([]byte("a")), Sonuc: ozetle([]byte("b")), Adimlar: []Adim{{Ekle: "b"}}}
	if _, err := f.uygula([]byte("başka")); err == nil {
		t.Fatal("hata bekleniyordu")
	}
}

func TestArsivDisariYazamaz(t *testing.T) {
	_, k := kur(t)
	os.MkdirAll(k.klasor, 0o755)
	yol := filepath.Join(t.TempDir(), "kotu.zip")
	os.WriteFile(yol, zipYap(t, map[string]string{"../disari.txt": "x"}), 0o644)
	if err := k.cikar(yol, 0, 1); err == nil || varMi(filepath.Join(k.klasor, "..", "disari.txt")) {
		t.Fatal("arşiv klasörün dışına yazdı")
	}
}

// Yayındaki yama kendi içinde tutarlı mı
func TestGomuluYama(t *testing.T) {
	y, err := yamaOku(gomuluYama)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"client-windows-amd64", "client-macos-arm64", "client-macos-amd64", "client-data"} {
		if len(y.Ozetler[p]) != 64 {
			t.Errorf("%s özeti yok", p)
		}
	}
	for pack, farklar := range y.Dosyalar {
		for ad, f := range farklar {
			if f.Icerik != nil {
				if _, err := f.uygula(nil); err != nil {
					t.Errorf("%s/%s: %v", pack, ad, err)
				}
			}
		}
	}
}

// Windows programında _ctypes yok: dosya başında yüklenirse oyun hiç açılmaz
func TestWindowsCtypesYuklemez(t *testing.T) {
	y, err := yamaOku(gomuluYama)
	if err != nil {
		t.Fatal(err)
	}
	for ad, f := range y.Dosyalar["root.zip"] {
		if !strings.HasSuffix(ad, ".py") {
			continue
		}
		metin := string(f.Icerik)
		for _, a := range f.Adimlar {
			metin += "\n" + a.Ekle
		}
		for _, satir := range strings.Split(metin, "\n") {
			if strings.HasPrefix(satir, "import ctypes") || strings.HasPrefix(satir, "from ctypes") {
				t.Errorf("%s: %q", ad, satir)
			}
		}
	}
}
