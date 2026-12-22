<div align="center">

# Picture Wrapped

**Your year in photos.**

Like Spotify Wrapped, but with your own pictures: how many you took, with what gear, when, and at which focal length.

[**Download the latest version**](https://github.com/LateralHen/picture-wrapped/releases/latest)

<img src="docs/demo.gif" alt="Picture Wrapped running in the terminal" width="800">

<sub>Sample data</sub>

<sub><a href="README.it.md">Leggi in italiano</a></sub>

</div>

The interface is in Italian only, for now.

## What it tells you

- **How many photos** you took, and on how many days
- **The lens and camera** you use the most
- **Your favorite focal length**, and how all the others are spread
- **The month, the hour and the day** you shot the most
- **How dark you dared to go**: highest ISO and longest exposure
- **Your profile** as a photographer

| Profile | You get it if... |
|---|---|
| Nottambulo (night owl) | you often shoot after 8 pm |
| Cecchino (sniper) | you often go beyond 70mm |
| Esploratore (explorer) | you are almost always at 24mm or wider |
| Cacciatore di luce (light hunter) | you often shoot at f/2.8 or wider |
| Mitraglia (machine gun) | you take many photos of every scene |
| Tuttofare (all-rounder) | you do a bit of everything |

## The app

Open it, choose your photo folder and go through the animated screens, like stories.

| System | File |
|---|---|
| Linux (x86-64) | [picture-wrapped-app-linux.tar.gz](https://github.com/LateralHen/picture-wrapped/releases/latest/download/picture-wrapped-app-linux.tar.gz) |
| Windows | [picture-wrapped-app-windows.zip](https://github.com/LateralHen/picture-wrapped/releases/latest/download/picture-wrapped-app-windows.zip) |

**Linux:** extract the archive and run `./installa.sh`: the app appears in your menu. `./installa.sh togli` removes it.

**Windows:** extract the zip and open `Picture Wrapped.exe`. If Windows shows a warning, choose **More info** and then **Run anyway**.

**Mac:** the app is not among the downloads because I don't have a Mac to test it on. You can use the [terminal version](#from-the-terminal), which creates the same images, or [build it from source](#building-from-source).

Click, Space or the right arrow moves forward, the left arrow goes back. `F` toggles full screen.

## Images to share

Every screen also becomes a **vertical image** (1080x1920), ready for stories: it is the last frame of the animation. The app saves them on its own in `Pictures/picture-wrapped-2026`; the terminal program saves them in the folder you run it from.

The photos are picked at random from yours, but always on theme: one taken at your favorite focal length, the one with the highest ISO for darkness, and so on. The numbers stay the same, the photos change. Images are redone on every launch, so move the ones you want to keep.

Before posting them, check who is in the picture.

## From the terminal

There is also a version that runs entirely in the terminal. Download the file for your system, extract it and open a terminal in that folder.

| System | File |
|---|---|
| Linux (x86-64) | [picture-wrapped-linux.tar.gz](https://github.com/LateralHen/picture-wrapped/releases/latest/download/picture-wrapped-linux.tar.gz) |
| Windows | [picture-wrapped-windows.zip](https://github.com/LateralHen/picture-wrapped/releases/latest/download/picture-wrapped-windows.zip) |
| Mac with Apple silicon (M1 and later) | [picture-wrapped-mac-apple.tar.gz](https://github.com/LateralHen/picture-wrapped/releases/latest/download/picture-wrapped-mac-apple.tar.gz) |
| Mac with Intel | [picture-wrapped-mac-intel.tar.gz](https://github.com/LateralHen/picture-wrapped/releases/latest/download/picture-wrapped-mac-intel.tar.gz) |

**Linux**

```sh
./picture-wrapped-linux ~/Pictures
```

**Windows**

```powershell
.\picture-wrapped-windows.exe C:\path\to\your\photos
```

**Mac**

The program is not signed, so it has to be unlocked the first time:

```sh
xattr -d com.apple.quarantine picture-wrapped-mac-*
./picture-wrapped-mac-apple ~/Pictures
```

On an Intel Mac use `./picture-wrapped-mac-intel`.

### Options

```
picture-wrapped [options] [year] [folder]
```

| Example on Linux | What it does |
|---|---|
| `./picture-wrapped-linux` | current year, pictures folder |
| `./picture-wrapped-linux 2025 ~/Photos` | a year and folder of your choice |
| `./picture-wrapped-linux -tutto` | all photos, from every year |
| `./picture-wrapped-linux -solo X-T5,X100V` | only the cameras listed |
| `./picture-wrapped-linux -veloce` | no animations |
| `./picture-wrapped-linux -immagini` | only the images, without the screens |
| `./picture-wrapped-linux -rifai 1,4` | redoes only images 1 and 4 with other photos |

Options go before the year and folder. Without a folder it looks in `Pictures/import`, then in `Pictures` and in `Immagini`.

## How it counts

- **Formats:** CR3, CR2, NEF, ARW, DNG, RAF, ORF, RW2, PEF and JPG, including subfolders.
- **Duplicates:** copies of the same shot, and JPGs that already have their RAW, count once.
- **Scenes:** focal lengths, ISO and profile are worked out on scenes, not on single photos. A burst counts as one scene, so thirty shots in a row don't skew the ranking.
- **Not supported:** iPhone HEIC files and the Mac Photos library.

**Your photos stay yours:** the program only reads them, never changes any photo and does not connect to the internet.

## Building from source

It builds on Linux, Windows and Mac. You need [Git](https://git-scm.com/downloads) and [Go](https://go.dev/dl/) 1.25 or later, nothing else.

**The app**, on Linux and Mac:

```sh
git clone https://github.com/LateralHen/picture-wrapped.git
cd picture-wrapped/sorgenti
go build -tags app -o ../picture-wrapped-app .
../picture-wrapped-app
```

On Windows the last two lines become:

```powershell
go build -tags app -ldflags "-H=windowsgui" -o ..\picture-wrapped-app.exe .
..\picture-wrapped-app.exe
```

**The terminal program** builds the same way, without `-tags app`:

```sh
go build -o ../picture-wrapped .
```

Every `v*` tag starts a GitHub Action that builds everything and publishes the release.

## License

Code under the [MIT](LICENSE) license. The Bricolage Grotesque typeface is distributed under the [SIL Open Font License](sorgenti/caratteri/LICENZA-OFL.txt).
