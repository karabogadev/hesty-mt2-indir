package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"slices"
)

// Oyunun model ve hareket dosyaları (.gr2) Oodle1 ile sıkıştırılmış bölümlerden oluşur. Oyun bir karakteri ilk
// kez gösterirken bunları ana iş parçacığında açar ve donar. gr2Ac aynı dosyayı açılmış bölümlerle yazar.

const (
	gr2Baslik     = 32 // imza, başlık boyu, başlık biçimi
	gr2BolumBoyu  = 44
	gr2Sikismamis = 0
	gr2Oodle1     = 2
	oodleBaslik   = 36 // üç aşamanın 12'şer baytlık ayarı
	gr2EnBuyuk    = 256 << 20
)

var (
	gr2Imzalar = [][]byte{{0xb8, 0x67, 0xb0, 0xca}, {0x29, 0xde, 0x6c, 0xc0}} // sürüm 6 ve 7
	errGr2     = errors.New("unexpected gr2 file")
	errOodle1  = errors.New("damaged gr2 section")
)

type gr2Bolum struct {
	Bicim, Yer, Boy, AcikBoy, Hizalama, Durak1, Durak2 uint32
	IsaretYeri, IsaretSayisi, KarmaYeri, KarmaSayisi   uint32
}

// gr2Ac sıkışmış bölüm yoksa nil döndürür.
func gr2Ac(d []byte) ([]byte, error) {
	if len(d) < gr2Baslik+gr2BolumBoyu || !slices.ContainsFunc(gr2Imzalar, func(i []byte) bool { return bytes.Equal(i, d[:4]) }) {
		return nil, nil
	}
	le := binary.LittleEndian
	baslikBoyu, ilk, sayi := int(le.Uint32(d[16:])), gr2Baslik+int(le.Uint32(d[44:])), int(le.Uint32(d[48:]))
	if baslikBoyu > len(d) || ilk+sayi*gr2BolumBoyu > baslikBoyu {
		return nil, errGr2
	}
	bolumler, sikisik := make([]gr2Bolum, sayi), false
	for i := range bolumler {
		if _, err := binary.Decode(d[ilk+i*gr2BolumBoyu:], le, &bolumler[i]); err != nil {
			return nil, err
		}
		sikisik = sikisik || bolumler[i].Bicim == gr2Oodle1
	}
	if !sikisik {
		return nil, nil
	}
	dilim := func(yer, boy uint32) ([]byte, error) {
		if uint64(yer)+uint64(boy) > uint64(len(d)) {
			return nil, errGr2
		}
		return d[yer : yer+boy], nil
	}
	yeni := slices.Clone(d[:baslikBoyu])
	hizala := func(n int) {
		for len(yeni)%n != 0 {
			yeni = append(yeni, 0)
		}
	}
	isaretler := make([][2][]byte, sayi)
	for i := range bolumler {
		b := &bolumler[i]
		veri, err := dilim(b.Yer, b.Boy)
		if err != nil {
			return nil, err
		}
		if isaretler[i][0], err = dilim(b.IsaretYeri, b.IsaretSayisi*12); err != nil {
			return nil, err
		}
		if isaretler[i][1], err = dilim(b.KarmaYeri, b.KarmaSayisi*16); err != nil {
			return nil, err
		}
		switch b.Bicim {
		case gr2Sikismamis:
		case gr2Oodle1:
			if veri, err = oodle1Ac(veri, b.Durak1, b.Durak2, b.AcikBoy); err != nil {
				return nil, err
			}
		default:
			return nil, errGr2
		}
		hizala(16)
		b.Bicim, b.Yer, b.Boy, b.AcikBoy = gr2Sikismamis, uint32(len(yeni)), uint32(len(veri)), uint32(len(veri))
		b.Durak1, b.Durak2 = b.Boy, b.Boy
		yeni = append(yeni, veri...)
	}
	for i := range bolumler {
		b := &bolumler[i]
		hizala(4)
		b.IsaretYeri = uint32(len(yeni))
		yeni = append(yeni, isaretler[i][0]...)
		b.KarmaYeri = uint32(len(yeni))
		yeni = append(yeni, isaretler[i][1]...)
	}
	for i := range bolumler {
		if _, err := binary.Encode(yeni[ilk+i*gr2BolumBoyu:], le, &bolumler[i]); err != nil {
			return nil, err
		}
	}
	le.PutUint32(yeni[36:], uint32(len(yeni)))
	return yeni, nil
}

// aralikOkur, aralık kodlu bit akışını okur.
type aralikOkur struct {
	veri               []byte
	yer                int
	deger, pay, birPay uint32
}

func (o *aralikOkur) bak(ust uint32) uint32 {
	for o.pay <= 0x800000 {
		var a, b byte
		if o.yer < len(o.veri) {
			a = o.veri[o.yer]
		}
		if o.yer+1 < len(o.veri) {
			b = o.veri[o.yer+1]
		}
		o.deger = o.deger<<8 | uint32(a&1)<<7 | uint32(b>>1)
		o.pay <<= 8
		o.yer++
	}
	o.birPay = o.pay / ust
	return min(o.deger/o.birPay, ust-1)
}

func (o *aralikOkur) al(ust, bas, boy uint32) {
	o.deger -= o.birPay * bas
	if bas+boy < ust {
		o.pay = o.birPay * boy
	} else {
		o.pay -= o.birPay * bas
	}
}

func (o *aralikOkur) duz(ust uint32) uint32 {
	n := o.bak(ust)
	o.al(ust, n, 1)
	return n
}

const olcek = 0x4000

// uyarlanan, gördükçe ağırlıkları güncellenen bir simge tablosudur. Sıfırıncı simge "yeni simge" demektir.
type uyarlanan struct {
	sinir                               int
	baslar, simgeler, agirliklar        []uint16
	toplam                              uint32
	artis, enCokArtis, yenile, yarilama uint32
}

func yeniUyarlanan(enBuyuk, sinir uint32) uyarlanan {
	u := uyarlanan{
		sinir: int(sinir) + 1, baslar: []uint16{0, olcek}, simgeler: []uint16{0}, agirliklar: []uint16{4},
		toplam: 4, artis: 4, enCokArtis: 128, yenile: 8, yarilama: max(256, min(32*enBuyuk, 15160)),
	}
	if enBuyuk > 64 {
		u.enCokArtis = min(2*enBuyuk, u.yarilama/2-32)
	}
	return u
}

func (u *uyarlanan) araliklariKur() {
	u.baslar = u.baslar[:0]
	carpan, bas := 8*olcek/u.toplam, uint32(0)
	for _, a := range u.agirliklar {
		u.baslar = append(u.baslar, uint16(bas))
		bas += uint32(a) * carpan / 8
	}
	u.baslar = append(u.baslar, olcek)
	if u.artis > u.enCokArtis/2 {
		u.yenile = u.toplam + u.enCokArtis
	} else {
		u.artis *= 2
		u.yenile = u.toplam + u.artis
	}
}

func (u *uyarlanan) agirliklariYarila() {
	u.toplam = 0
	for i := range u.agirliklar {
		u.agirliklar[i] /= 2
		u.toplam += uint32(u.agirliklar[i])
	}
	degis := func(i, j int) {
		u.agirliklar[i], u.agirliklar[j] = u.agirliklar[j], u.agirliklar[i]
		u.simgeler[i], u.simgeler[j] = u.simgeler[j], u.simgeler[i]
	}
	for i := 1; i < len(u.agirliklar); i++ {
		for i < len(u.agirliklar) && u.agirliklar[i] == 0 {
			son := len(u.agirliklar) - 1
			degis(i, son)
			u.agirliklar, u.simgeler = u.agirliklar[:son], u.simgeler[:son]
		}
	}
	if len(u.agirliklar) > 1 {
		agir := 1
		for i := 2; i < len(u.agirliklar); i++ {
			if u.agirliklar[i] > u.agirliklar[agir] {
				agir = i
			}
		}
		degis(agir, len(u.agirliklar)-1)
	}
	if len(u.agirliklar) < u.sinir && u.agirliklar[0] == 0 {
		u.agirliklar[0] = 1
		u.toplam++
	}
}

// oku bir simge okur; tabloda yoksa akıştan yeniUst'e göre düz okuyup tabloya ekler.
func (u *uyarlanan) oku(o *aralikOkur, yeniUst uint32) uint32 {
	if u.toplam >= u.yenile {
		if u.yenile >= u.yarilama {
			u.agirliklariYarila()
		}
		u.araliklariKur()
	}
	n := uint16(o.bak(olcek))
	alt, ust := 0, len(u.baslar)
	for ust-alt > 1 {
		if orta := (alt + ust) / 2; u.baslar[orta] <= n {
			alt = orta
		} else {
			ust = orta
		}
	}
	if alt >= len(u.agirliklar) {
		alt = len(u.agirliklar) - 1
	}
	o.al(olcek, uint32(u.baslar[alt]), uint32(u.baslar[alt+1]-u.baslar[alt]))
	u.agirliklar[alt]++
	u.toplam++
	if alt > 0 {
		return uint32(u.simgeler[alt])
	}
	if len(u.agirliklar) >= len(u.baslar) && o.duz(2) == 1 {
		i := len(u.baslar) - 1 + int(o.duz(uint32(len(u.agirliklar)-len(u.baslar)+1)))
		u.agirliklar[i] += 2
		u.toplam += 2
		return uint32(u.simgeler[i])
	}
	yeni := o.duz(yeniUst)
	u.simgeler = append(u.simgeler, uint16(yeni))
	u.agirliklar = append(u.agirliklar, 2)
	u.toplam += 2
	if len(u.agirliklar) == u.sinir {
		u.toplam -= uint32(u.agirliklar[0])
		u.agirliklar[0] = 0
	}
	return yeni
}

func oodle1Ac(veri []byte, durak1, durak2, boy uint32) ([]byte, error) {
	if boy == 0 {
		return nil, nil
	}
	if len(veri) <= oodleBaslik || boy > gr2EnBuyuk || durak1 > durak2 || durak2 > boy {
		return nil, errOodle1
	}
	acik := make([]byte, 0, boy+512)
	o := &aralikOkur{veri: veri[oodleBaslik:], deger: uint32(veri[oodleBaslik] >> 1), pay: 0x80}
	for asama, durak := range []uint32{durak1, durak2, boy} {
		if uint32(len(acik)) >= durak {
			continue
		}
		ayar := veri[asama*12:]
		bir, iki := binary.LittleEndian.Uint32(ayar), binary.LittleEndian.Uint32(ayar[4:])
		harfUst, geriUst, harfSayisi, yuksekSayisi := bir&0x1ff, bir>>9, iki&0x1ff, iki>>19
		if harfUst == 0 {
			return nil, errOodle1
		}
		dusukUst, ortaUst, yuksekUst := min(geriUst+1, 4), min(geriUst/4+1, 256), geriUst/1024+1
		dusuk, yuksek := yeniUyarlanan(dusukUst-1, dusukUst), yeniUyarlanan(yuksekUst-1, yuksekSayisi+1)
		orta := make([]uyarlanan, yuksekUst)
		for i := range orta {
			orta[i] = yeniUyarlanan(ortaUst-1, ortaUst)
		}
		var harf [4]uyarlanan
		for i := range harf {
			harf[i] = yeniUyarlanan(harfUst-1, harfSayisi)
		}
		var boylar [65]uyarlanan
		for i := range boylar {
			boylar[i] = yeniUyarlanan(64, uint32(ayar[8+3-min(i/16, 3)]))
		}
		boylar[64] = yeniUyarlanan(64, uint32(ayar[8]))
		onceki, asamaBasi := uint32(0), len(acik)
		for uint32(len(acik)) < durak {
			if o.yer > len(o.veri)+8 {
				return nil, errOodle1
			}
			onceki = boylar[onceki].oku(o, 65)
			if onceki == 0 {
				acik = append(acik, byte(harf[len(acik)%4].oku(o, harfUst)))
				continue
			}
			uzunluk := int(onceki) + 1
			if onceki >= 61 {
				uzunluk = [...]int{128, 192, 256, 512}[onceki-61]
			}
			geri := min(geriUst, uint32(len(acik)-asamaBasi))
			a := dusuk.oku(o, dusukUst)
			c := yuksek.oku(o, geri/1024+1)
			if int(c) >= len(orta) {
				return nil, errOodle1
			}
			b := orta[c].oku(o, min(geri/4+1, 256))
			uzaklik := int(c<<10 + b<<2 + a + 1)
			if uzaklik > len(acik) {
				return nil, errOodle1
			}
			for bas := len(acik) - uzaklik; uzunluk > 0; uzunluk-- {
				acik = append(acik, acik[bas])
				bas++
			}
		}
	}
	return acik[:boy], nil
}
