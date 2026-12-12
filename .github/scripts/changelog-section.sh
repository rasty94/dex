#!/bin/sh
# Imprime la seccion de CHANGELOG.md de una version, sin su linea de titulo.
# Uso: changelog-section.sh <version> [ruta-changelog]
# Sale con 1 si la seccion falta o esta vacia: una release sin notas no se publica.
set -eu

if [ $# -lt 1 ] || [ -z "$1" ]; then
  echo "uso: $0 <version> [changelog]" >&2
  exit 2
fi
version=$1
changelog=${2:-CHANGELOG.md}

if [ ! -r "$changelog" ]; then
  echo "changelog-section: no se puede leer $changelog" >&2
  exit 1
fi

# La cabecera se compara como prefijo literal (index), no como regex: los puntos de la version no son comodines.
rc=0
awk -v head="## [$version] —" '
  index($0, head) == 1 { found = 1; on = 1; next }
  on && /^## / { exit }
  on { lines[++n] = $0 }
  END {
    if (!found) exit 3
    s = 1; while (s <= n && lines[s] ~ /^[ \t]*$/) s++
    e = n; while (e >= s && lines[e] ~ /^([ \t]*|---+)$/) e--
    if (e < s) exit 4
    for (i = s; i <= e; i++) print lines[i]
  }' "$changelog" || rc=$?

case $rc in
  0) ;;
  3) echo "changelog-section: no hay seccion '## [$version] —' en $changelog" >&2; exit 1 ;;
  4) echo "changelog-section: la seccion de $version esta vacia en $changelog" >&2; exit 1 ;;
  *) echo "changelog-section: awk fallo con codigo $rc" >&2; exit 1 ;;
esac
