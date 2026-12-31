#!/usr/bin/env python3
"""client-yama/uygula.py çıktısından yama.json üretir. Orijinal oyun içeriği yama.json'a girmez.

Kullanım: yama/hazirla.py CLIENT_YAMA_KLASORU ORIJINAL_PACK_KLASORU ADRES SURUM
Örnek:    yama/hazirla.py ../metin2-oyun/client-yama ../metin2-oyun/yedek wss://mt2.karaboga.dev 2026.12.31-shadowtest.4
"""
import difflib, hashlib, json, os, re, shutil, subprocess, sys, tempfile, urllib.request, zipfile

BURASI = os.path.dirname(os.path.abspath(__file__))
KOK = "https://git.old-metin2.com/api/packages/metin2/generic"
PAKETLER = {
    "client-windows-amd64": "windows-amd64.zip",
    "client-macos-arm64": "macos-arm64.zip",
    "client-macos-amd64": "macos-amd64.zip",
    "client-data": "client-data.zip",
}
PACKLER = ("root.zip", "locale_tr.zip")


def ozet(veri):
    return hashlib.sha256(veri).hexdigest()


def adimlar(eski, yeni):
    """Satır satır karşılaştırır; ortak yerler bayt aralığı, yeni yerler metin olur."""
    a, b = eski.splitlines(keepends=True), yeni.splitlines(keepends=True)
    yer = [0]
    for satir in a:
        yer.append(yer[-1] + len(satir))
    sonuc = []
    for tur, a1, a2, b1, b2 in difflib.SequenceMatcher(None, a, b, autojunk=False).get_opcodes():
        if tur == "equal":
            sonuc.append({"kopya": [yer[a1], yer[a2] - yer[a1]]})
        elif b2 > b1:
            sonuc.append({"ekle": b"".join(b[b1:b2]).decode("utf-8")})
    return sonuc


def ozet_indir(paket, dosya, surum):
    istek = urllib.request.Request(f"{KOK}/{paket}/{surum}/{dosya}.sha256", headers={"User-Agent": "curl/8"})
    with urllib.request.urlopen(istek, timeout=30) as r:
        deger = r.read().decode().split()[0].lower()
    if not re.fullmatch(r"[0-9a-f]{64}", deger):
        sys.exit(f"{paket}: özet okunamadı")
    return deger


def main():
    if len(sys.argv) != 5:
        sys.exit(__doc__)
    betik, orijinal, adres, surum = sys.argv[1:]
    icerik = os.path.join(BURASI, "icerik")
    shutil.rmtree(icerik, ignore_errors=True)
    os.makedirs(icerik)
    dosyalar = {}
    with tempfile.TemporaryDirectory() as gecici:
        subprocess.run([sys.executable, os.path.join(betik, "uygula.py"), orijinal, gecici, adres], check=True)
        for pack in PACKLER:
            farklar = {}
            with zipfile.ZipFile(os.path.join(orijinal, pack)) as e, zipfile.ZipFile(os.path.join(gecici, pack)) as y:
                eskiler = set(e.namelist())
                for ad in y.namelist():
                    yeni = y.read(ad)
                    eski = e.read(ad) if ad in eskiler else None
                    if yeni == eski:
                        continue
                    try:
                        yeni.decode("utf-8")
                        metin = True
                    except UnicodeDecodeError:
                        metin = False
                    if metin and eski is not None:
                        farklar[ad] = {"orijinal": ozet(eski), "sonuc": ozet(yeni), "adimlar": adimlar(eski, yeni)}
                        continue
                    kayit = ozet(yeni)[:12] + os.path.splitext(ad)[1]
                    with open(os.path.join(icerik, kayit), "wb") as f:
                        f.write(yeni)
                    farklar[ad] = {"sonuc": ozet(yeni), "icerik": kayit}
                    if eski is not None:
                        farklar[ad]["orijinal"] = ozet(eski)
            dosyalar[pack] = farklar
    kimlik = ozet(json.dumps(dosyalar, sort_keys=True).encode())[:16]
    yama = {"surum": surum, "kimlik": kimlik, "dosyalar": dosyalar,
            "ozetler": {p: ozet_indir(p, d, surum) for p, d in PAKETLER.items()}}
    with open(os.path.join(BURASI, "yama.json"), "w", encoding="utf-8") as f:
        json.dump(yama, f, ensure_ascii=False, indent=1)
        f.write("\n")
    for pack, farklar in dosyalar.items():
        print(pack, ", ".join(farklar))


main()
