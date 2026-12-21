#!/bin/sh
# Mette Picture Wrapped nel menu delle applicazioni, solo per il tuo utente.
# Per toglierlo: ./installa.sh togli
set -e
cd "$(dirname "$0")"
programma="$HOME/.local/bin/picture-wrapped-app"
dati="${XDG_DATA_HOME:-$HOME/.local/share}"
voce="$dati/applications/picture-wrapped.desktop"
icona="$dati/icons/hicolor/512x512/apps/picture-wrapped.png"

if [ "$1" = togli ]; then
	rm -f "$programma" "$voce" "$icona"
	echo "Picture Wrapped tolto dal menu."
	exit
fi

mkdir -p "$(dirname "$programma")" "$(dirname "$voce")" "$(dirname "$icona")"
if [ -f picture-wrapped-app ]; then
	install -m 755 picture-wrapped-app "$programma"
	install -m 644 icona.png "$icona"
else # lanciato dalla cartella del progetto
	install -m 755 ../picture-wrapped-app "$programma"
	install -m 644 ../sorgenti/icona.png "$icona"
fi
sed "s|PROGRAMMA|\"$programma\"|" picture-wrapped.desktop > "$voce"
echo "Fatto: cerca Picture Wrapped nel menu delle applicazioni."
