# Hesty MT2 başlatıcısı

[mt2.karaboga.dev](https://mt2.karaboga.dev) server'ına bağlanan Windows ve Mac başlatıcısı.

| Sistem | İndir |
| --- | --- |
| Windows 10 ve 11, 64 bit | [Hesty-MT2-Windows.zip](https://github.com/karabogadev/hesty-mt2-indir/releases/latest/download/Hesty-MT2-Windows.zip) |
| Mac, Apple ve Intel işlemci | [Hesty-MT2-Mac.zip](https://github.com/karabogadev/hesty-mt2-indir/releases/latest/download/Hesty-MT2-Mac.zip) |

Kurulum programı yok. Zip'i bir klasöre çıkar, **Hesty MT2**'yi aç. İlk açılışta yaklaşık 1,1 GB oyun dosyası iner
(kurarken 2,6 GB boş yer ister), sonraki açılışlarda oyun hemen başlar. Klasör bütün halinde başka yere taşınabilir.

- **Windows** "bilgisayarınızı korudu" derse: Ek bilgi, Yine de çalıştır.
- **Mac** açmazsa: Sistem Ayarları, Gizlilik ve Güvenlik, Yine de Aç. macOS uygulamayı indirilenler klasöründen
  salt okunur açarsa oyun ev klasöründeki `Hesty MT2` klasörüne kurulur; sonra oradan açılır.

## Oyun dosyaları

Bu repoda ve sürümlerde oyun dosyası **yoktur**. Başlatıcı onları [Old Metin2 Project](https://git.old-metin2.com)
deposundan oyuncunun bilgisayarına indirir, SHA-256 özetlerini doğrular ve server adresi ile giriş ekranı yamasını uygular.
Kâr amacı yoktur; Metin2 adı ve oyun içeriği sahiplerine aittir. Gameforge veya Webzen ile bağlantısı yoktur.

O depo eski sürümleri kısa sürede siler. İstenen sürüm kalkmışsa başlatıcı oradaki en yeni sürümü dener; yama o sürüme
uymuyorsa durur ve yeni başlatıcı ister. O zaman aşağıdaki gibi yeni sürüm çıkarılır.

## Yeni sürüm çıkarma

```sh
# 1. Yamayı yeniden üret (client-yama hesty-mt2 reposunda; son değer Old Metin2 client sürümü)
yama/hazirla.py ../metin2-oyun/client-yama ../metin2-oyun/yedek wss://mt2.karaboga.dev 2026.12.31-shadowtest.4
# 2. Etiketi gönder; GitHub paketleri yapar, Windows ve Mac'te gerçek kurulumla dener, sonra yayımlar
git commit -am "Yeni client sürümü" && git tag v1.0.1 && git push origin main v1.0.1
```

Yerelde deneme: `go test ./...` ve `./paketle.sh 1.0.1`.
