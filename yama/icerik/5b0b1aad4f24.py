# Hesty MT2: giriş ekranındaki "Beni hatırla", "Müzik" ve "Efekt" kutuları.
# Kayıt oyun klasörünün dışında durur; oyun başkasına verilince ID ve şifre birlikte gitmez.
import os
import snd
import musicInfo
import systemSetting

if os.name == "nt":
	KLASOR = os.environ.get("APPDATA") or os.path.expanduser("~")
else:
	KLASOR = os.path.join(os.path.expanduser("~"), "Library", "Application Support")
DOSYA = os.path.join(KLASOR, "Hesty MT2", "giris.txt")

def Oku():
	try:
		with open(DOSYA, "r", encoding="utf-8") as f:
			satirlar = f.read().split("\n")
		return satirlar[0], satirlar[1]
	except (OSError, IndexError, UnicodeError):
		return "", ""

def Yaz(kimlik, sifre):
	try:
		os.makedirs(os.path.dirname(DOSYA), mode=0o700, exist_ok=True)
		# Yalnızca bu kullanıcı okuyabilsin
		with os.fdopen(os.open(DOSYA, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600), "w", encoding="utf-8") as f:
			f.write("%s\n%s\n" % (kimlik, sifre))
	except OSError as hata:
		print("Beni hatirla kaydedilemedi:", hata)

def Sil():
	try:
		os.remove(DOSYA)
	except OSError:
		pass

# Müzik ve efekt ayrı ayrı açılıp kapanır. Oyunun kendi ses ayarını değiştirirler,
# bu yüzden seçim oyunun içinde de geçerlidir. Kapanmadan önceki düzey geri gelir.
oncekiMuzik = 0.5
oncekiEfekt = 1.0

def MuzikAcik():
	return systemSetting.GetMusicVolume() > 0

def MuzikDegistir():
	global oncekiMuzik
	duzey = oncekiMuzik
	if MuzikAcik():
		oncekiMuzik = systemSetting.GetMusicVolume()
		duzey = 0.0
	systemSetting.SetMusicVolume(duzey)
	snd.SetMusicVolume(duzey)
	if duzey and musicInfo.loginMusic:
		snd.FadeInMusic("BGM/" + musicInfo.loginMusic)

def EfektAcik():
	return systemSetting.GetSoundVolume() > 0

def EfektDegistir():
	global oncekiEfekt
	duzey = oncekiEfekt
	if EfektAcik():
		oncekiEfekt = systemSetting.GetSoundVolume() / 5.0
		duzey = 0.0
	systemSetting.SetSoundVolumef(duzey)
	snd.SetSoundVolumef(duzey)
