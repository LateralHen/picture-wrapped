<div align="center">

# Picture Wrapped

**Il riassunto del tuo anno fotografico.**

Come lo Spotify Wrapped, ma con le tue foto: quante ne hai fatte, con cosa, quando e a che focale.

[**Scarica l'ultima versione**](https://github.com/LateralHen/picture-wrapped/releases/latest)

<img src="docs/demo.gif" alt="Picture Wrapped in funzione nel terminale" width="800">

<sub>Dati di esempio</sub>

<sub><a href="README.md">Read in English</a></sub>

</div>

## Cosa ti racconta

- **Quante foto** hai scattato e in quanti giorni
- **L'obiettivo e la macchina** che usi di più
- **La tua focale preferita**, e come si distribuiscono tutte le altre
- **Il mese, l'ora e la giornata** in cui hai scattato di più
- **Quanto buio hai sfidato**: ISO più alto e posa più lunga
- **Il tuo profilo** da fotografo

| Profilo | Ci finisci se... |
|---|---|
| Nottambulo | scatti spesso dopo le 20 |
| Cecchino | vai spesso oltre i 70mm |
| Esploratore | stai quasi sempre a 24mm o meno |
| Cacciatore di luce | scatti spesso a f/2.8 o più aperto |
| Mitraglia | fai tante foto per ogni scena |
| Tuttofare | fai un po' di tutto |

## L'app

Apri, scegli la cartella delle foto e scorri le schermate animate, come le storie.

| Sistema | File |
|---|---|
| Linux (x86-64) | [picture-wrapped-app-linux.tar.gz](https://github.com/LateralHen/picture-wrapped/releases/latest/download/picture-wrapped-app-linux.tar.gz) |
| Windows | [picture-wrapped-app-windows.zip](https://github.com/LateralHen/picture-wrapped/releases/latest/download/picture-wrapped-app-windows.zip) |

**Linux:** estrai l'archivio e lancia `./installa.sh`: l'app compare nel menu. Con `./installa.sh togli` la rimuovi.

**Windows:** estrai lo zip e apri `Picture Wrapped.exe`. Se compare l'avviso di Windows, scegli **Ulteriori informazioni** e poi **Esegui comunque**.

**Mac:** l'app non è tra i file da scaricare perché non ho un Mac su cui provarla. Puoi usare la [versione da terminale](#dal-terminale), che crea le stesse immagini, oppure [compilarla dai sorgenti](#compilare-dai-sorgenti).

Si va avanti con un clic, Spazio o la freccia destra, e indietro con la freccia sinistra. `F` mette a schermo intero.

## Le immagini da condividere

Ogni schermata diventa anche un'**immagine verticale** (1080x1920), pronta per le storie: è l'ultimo fotogramma dell'animazione. L'app le salva da sola in `Pictures/picture-wrapped-2026`, il programma da terminale nella cartella da cui lo lanci.

Le foto le pesca a caso tra le tue, ma sempre in tema: per la focale preferita una scattata a quella focale, per il buio quella con gli ISO più alti, e così via. I numeri non cambiano, le foto sì. A ogni avvio le immagini vengono rifatte: sposta quelle che vuoi tenere.

Prima di pubblicarle controlla chi si vede.

## Dal terminale

C'è anche una versione che gira tutta nel terminale. Scarica il file del tuo sistema, estrailo e apri il terminale in quella cartella.

| Sistema | File |
|---|---|
| Linux (x86-64) | [picture-wrapped-linux.tar.gz](https://github.com/LateralHen/picture-wrapped/releases/latest/download/picture-wrapped-linux.tar.gz) |
| Windows | [picture-wrapped-windows.zip](https://github.com/LateralHen/picture-wrapped/releases/latest/download/picture-wrapped-windows.zip) |
| Mac con chip Apple (M1 e successivi) | [picture-wrapped-mac-apple.tar.gz](https://github.com/LateralHen/picture-wrapped/releases/latest/download/picture-wrapped-mac-apple.tar.gz) |
| Mac con Intel | [picture-wrapped-mac-intel.tar.gz](https://github.com/LateralHen/picture-wrapped/releases/latest/download/picture-wrapped-mac-intel.tar.gz) |

**Linux**

```sh
./picture-wrapped-linux ~/Pictures
```

**Windows**

```powershell
.\picture-wrapped-windows.exe C:\percorso\delle\foto
```

**Mac**

Il programma non è firmato, quindi la prima volta va sbloccato:

```sh
xattr -d com.apple.quarantine picture-wrapped-mac-*
./picture-wrapped-mac-apple ~/Pictures
```

Con un Mac Intel usa `./picture-wrapped-mac-intel`.

### Opzioni

```
picture-wrapped [opzioni] [anno] [cartella]
```

| Esempio su Linux | Cosa fa |
|---|---|
| `./picture-wrapped-linux` | anno corrente, cartella immagini |
| `./picture-wrapped-linux 2025 ~/Foto` | anno e cartella a scelta |
| `./picture-wrapped-linux -tutto` | tutte le foto, di ogni anno |
| `./picture-wrapped-linux -solo X-T5,X100V` | solo le macchine indicate |
| `./picture-wrapped-linux -veloce` | senza animazioni |
| `./picture-wrapped-linux -immagini` | solo le immagini, senza le schermate |
| `./picture-wrapped-linux -rifai 1,4` | rifà solo le immagini 1 e 4 con altre foto |

Le opzioni vanno prima di anno e cartella. Senza cartella cerca in `Pictures/import`, poi in `Pictures` e in `Immagini`.

## Come conta

- **Formati:** CR3, CR2, NEF, ARW, DNG, RAF, ORF, RW2, PEF e JPG, sottocartelle comprese.
- **Doppioni:** le copie dello stesso scatto e i JPG che hanno già il loro RAW contano una volta sola.
- **Scene:** focali, ISO e profilo si calcolano sulle scene, non sulle singole foto. Una raffica vale una scena, così trenta scatti di fila non falsano la classifica.
- **Non supportati:** gli HEIC dell'iPhone e la libreria dell'app Foto del Mac.

**Le tue foto restano tue:** il programma le legge soltanto, non modifica nessuna foto e non si collega a internet.

## Compilare dai sorgenti

Si compila su Linux, Windows e Mac. Servono [Git](https://git-scm.com/downloads) e [Go](https://go.dev/dl/) 1.25 o successivo, nient'altro.

**L'app**, su Linux e Mac:

```sh
git clone https://github.com/LateralHen/picture-wrapped.git
cd picture-wrapped/sorgenti
go build -tags app -o ../picture-wrapped-app .
../picture-wrapped-app
```

Su Windows le ultime due righe diventano:

```powershell
go build -tags app -ldflags "-H=windowsgui" -o ..\picture-wrapped-app.exe .
..\picture-wrapped-app.exe
```

**Il programma da terminale** si compila allo stesso modo, senza `-tags app`:

```sh
go build -o ../picture-wrapped .
```

Ogni tag `v*` fa partire una GitHub Action che compila tutto e pubblica la release.

## Licenza

Codice con licenza [MIT](LICENSE). Il carattere Bricolage Grotesque è distribuito con la [SIL Open Font License](sorgenti/caratteri/LICENZA-OFL.txt).
