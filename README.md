<div align="center">

# Picture Wrapped

**Il riassunto del tuo anno fotografico, nel terminale.**

Come lo Spotify Wrapped, ma con le tue foto: quante ne hai fatte, con cosa, quando e a che focale.

[**Scarica l'ultima versione**](https://github.com/LateralHen/picture-wrapped/releases/latest)

<img src="docs/demo.gif" alt="Picture Wrapped in funzione nel terminale" width="800">

<sub>Dati di esempio</sub>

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

## Installazione

Non c'è niente da installare: scarica il file del tuo sistema, estrailo e apri il terminale in quella cartella.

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

## Uso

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

Le opzioni vanno prima di anno e cartella. Senza cartella cerca in `Pictures/import`, poi in `Pictures` e in `Immagini`.

## Come conta

- **Formati:** CR3, CR2, NEF, ARW, DNG, RAF, ORF, RW2, PEF e JPG, sottocartelle comprese.
- **Doppioni:** le copie dello stesso scatto e i JPG che hanno già il loro RAW contano una volta sola.
- **Scene:** focali, ISO e profilo si calcolano sulle scene, non sulle singole foto. Una raffica vale una scena, così trenta scatti di fila non falsano la classifica.
- **Non supportati:** gli HEIC dell'iPhone e la libreria dell'app Foto del Mac.

**Le tue foto restano tue:** il programma legge solo i dati di scatto, non modifica nessun file e non si collega a internet.

## Compilare dai sorgenti

Serve [Go](https://go.dev/dl/) 1.21 o successivo. Nessuna dipendenza esterna.

```sh
git clone https://github.com/LateralHen/picture-wrapped.git
cd picture-wrapped/sorgenti
go build -o ../picture-wrapped-linux .
```

Ogni tag `v*` fa partire una GitHub Action che compila per tutti i sistemi e pubblica la release.

## Licenza

[MIT](LICENSE)
