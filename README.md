# Hesty MT2 launcher

The Windows and Mac launcher that connects to the [mt2.karaboga.dev](https://mt2.karaboga.dev) server.

| System | Download |
| --- | --- |
| Windows 10 and 11, 64-bit | [Hesty-MT2-Windows.zip](https://github.com/karabogadev/hesty-mt2-indir/releases/latest/download/Hesty-MT2-Windows.zip) |
| Mac, Apple and Intel processors | [Hesty-MT2-Mac.zip](https://github.com/karabogadev/hesty-mt2-indir/releases/latest/download/Hesty-MT2-Mac.zip) |

There is no installer. Extract the zip into a folder and open **Hesty MT2**. The first start downloads about 1.1 GB of game files
(it needs 2.6 GB of free space while installing), later starts open the game right away. You can move the whole folder anywhere.

- If **Windows** says it protected your PC: More info, Run anyway.
- If **Mac** does not open it: System Settings, Privacy & Security, Open Anyway. When macOS opens the app read-only from the
  downloads folder, the game is installed in the `Hesty MT2` folder in your home folder and opens from there afterwards.
- On a display with 100 Hz or more the game runs at **120 FPS**, otherwise at 60. 120 FPS needs about twice the processor time and more
  battery. To get 60 again, set the display to 60 Hz in the system settings and open the launcher again.

## Game files

There are **no** game files in this repo or in the launcher releases. The launcher downloads them from the package depot on
[mt2.karaboga.dev](https://mt2.karaboga.dev) to the player's computer, checks their SHA-256 sums and applies the patch with the server
address, the login screen and the English texts. This is a non-profit project; the Metin2 name and the game content belong to their
owners. It is not affiliated with Gameforge or Webzen.

After the patch the launcher unpacks the compressed models and animations (`.gr2`) inside `pack/*.zip` once. The game would otherwise unpack
them while it draws, which freezes the picture whenever a character or monster appears for the first time. The content stays the same and
takes about 110 MB more. Raise `hizliSurum` in `hizlandir.go` when installed games have to go through this step again. For a game folder
that was not installed by the launcher:

```sh
go run . -paketler -klasor ../metin2-oyun/client
```

The frame rate is written inside the game program and has no setting. `kare.go` holds the bytes that turn 60 FPS into 120 for the three
builds of the game; the speed of the game stays the same. At every start the launcher picks the rate that fits the display (`-fps 60` or
`-fps 120` decides it by hand, also together with `-paketler`). A program whose bytes do not match is left alone and runs at 60 FPS, so
look for the places again when the client version changes: the wait of 16.5 ms in the main loop, and every copy of the game clock step
`16 + (counter & 1)`. On Mac the launcher also renews the page sums in the signature, because Apple processors refuse the program otherwise.

On Windows the launcher also asks for the faster graphics chip on laptops with two of them, unless the player already chose one in the
Windows graphics settings.

When the wanted version is no longer in the depot, the launcher reads `yama.json` from the latest release of this repo and installs
the version named there, checked against the sums given there. If that is missing too, it stops: no file from the depot runs unless its
sum is published here. In that case publish a new release as shown below; old launchers use it as well.

## Publishing a release

```sh
# 1. Build the patch again (client-patch is in the hesty-mt2 repo; the last value is the Old Metin2 client version)
yama/hazirla.py ../metin2-oyun/client-patch ../metin2-oyun/backup wss://mt2.karaboga.dev 2026.12.31-shadowtest.4
# 2. Try it with the real files: ./paketle.sh 1.1.0, then open the package in cikti/
# 3. Push main and try the game itself on a real Windows: gh workflow run surum.yml, then look at ekran.png in the result
# 4. Push the tag; GitHub builds the packages, tries them on Windows and Mac, starts the game on Windows, then publishes them
git commit -am "New client version" && git tag v1.1.0 && git push origin main v1.1.0
```

The site links to the latest release, so the launcher release must stay marked as "Latest". Publish other releases, such as game
packages, with `gh release create --latest=false`.
