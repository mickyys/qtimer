#!/usr/bin/env bash
# Publica una versión de la pantalla en GitHub Releases.
# El tag se crea solo cuando se ejecuta este script, nunca de forma automática.
#
# Uso:
#   scripts/release-windows.sh            # usa la versión de main.go
#   scripts/release-windows.sh 1.2.0      # versión explícita
set -euo pipefail

cd "$(dirname "$0")/.."

version="${1:-}"
if [[ -z "$version" ]]; then
  version="$(sed -n 's/^var version = "\(.*\)"/\1/p' main.go)"
fi
if [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "uso: $0 [version]  (por ejemplo 1.2.0)" >&2
  exit 1
fi

tag="screen-v$version"
asset="quintatimer-screen-windows-amd64-$version.zip"

if git rev-parse -q --verify "refs/tags/$tag" >/dev/null; then
  echo "El tag $tag ya existe. Elige otra versión." >&2
  exit 1
fi

echo "==> Comprobando la app"
go vet ./...
go test ./...

echo "==> Compilando para Windows"
(cd frontend && npm install)
wails build -platform windows/amd64 -clean

echo "==> Empaquetando $asset"
mkdir -p dist
rm -f "dist/$asset"
zip -j "dist/$asset" build/bin/quintatimer-screen.exe

echo "==> Creando el Release $tag"
gh release create "$tag" "dist/$asset" \
  --target "$(git branch --show-current)" \
  --title "QuintaTimer Screen $version" \
  --notes "Ejecutable portable para Windows (x86-64).

- Contiene solo \`quintatimer-screen.exe\`.
- Al abrirlo crea \`config.json\`, \`cache.json\`, \`respaldo.json\` y \`logs/\` junto al ejecutable.
- Requiere WebView2 (incluido en Windows 11 y Edge actualizado).
- Sin firma digital: SmartScreen puede advertir la primera vez."

echo
echo "Listo: $(gh release view "$tag" --json url --jq .url)"
