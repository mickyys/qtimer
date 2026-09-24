#!/usr/bin/env bash
#
# Construye el binario de QuintaTimer Uploader Desktop y lo empaqueta en un ZIP.
#
# Uso:
#   ./build-release.sh [platform] [version]
#
#   platform  Objetivo wails: darwin/universal, darwin/arm64, darwin/amd64,
#             windows/amd64 (por defecto), windows/arm64, linux/amd64...
#   version   Etiqueta para el nombre del ZIP (por defecto: fecha + hash corto git).
#
# Ejemplos:
#   ./build-release.sh                  # -> ZIP Windows amd64
#   ./build-release.sh darwin/arm64     # -> ZIP macOS Apple Silicon
#   ./build-release.sh windows/amd64 v1.0.0
#
# Salidas en: dist/quintatimer-uploader-<plataforma>-<version>.zip
# El binario crudo queda en build/bin/.
#
set -euo pipefail

cd "$(dirname "$0")"

PLATFORM="${1:-windows/amd64}"
VERSION="${2:-}"
PROJECT_NAME="quintatimer-uploader"
OUTPUT_NAME="Uploader"

if [[ -z "$VERSION" ]]; then
  VERSION="$(date +%Y%m%d-%H%M%S)"
  if GH="$(git rev-parse --short HEAD 2>/dev/null)"; then
    VERSION="${VERSION}-${GH}"
  fi
fi

PLATFORM_NAME="${PLATFORM//\//-}"
DIST_DIR="dist"
RELEASE_NAME="${PROJECT_NAME}-${PLATFORM_NAME}-${VERSION}"
RELEASE_ZIP="${DIST_DIR}/${RELEASE_NAME}.zip"

echo "==> Compilando: ${PLATFORM}"
echo "==> Versión:    ${VERSION}"

# Limpieza explícita de build/bin/ (equivalente a -clean de wails). En Windows
# build/bin/agent.exe debe estar presente CUANDO makensis corre dentro del
# `wails build --nsis`, por eso se compila antes y no se usa -clean (que lo
# borraría en plena generación del instalador).
rm -rf build/bin
mkdir -p build/bin

# agent.exe: binario del Windows Service. Solo aplica a targets Windows; mismo
# GOARCH que el Desktop para que el instalador (project.nsi) y el ZIP lo
# incluyan junto al ejecutable.
if [[ "${PLATFORM}" == windows/* ]]; then
  GOARCH="${PLATFORM#windows/}"
  echo "==> Compilando agent.exe (windows/${GOARCH})"
  CGO_ENABLED=0 GOOS=windows GOARCH="${GOARCH}" go build -o build/bin/agent.exe ../../cmd/agent
fi

# El binario que exportará Wails: build/bin/Uploader.exe (o .app / sin ext.).
# En Windows se genera además el instalador NSIS desde build/windows/installer
# (project.nsi registra e inicia el servicio GoAgent con agent.exe).
WAILS_ARGS=(-platform "${PLATFORM}")
if [[ "${PLATFORM}" == windows/* ]]; then
  WAILS_ARGS+=(-nsis)
fi
CGO_ENABLED=0 wails build "${WAILS_ARGS[@]}"

echo "==> Buscando artefacto en build/bin/ ..."
ARTIFACT=""
case "${PLATFORM}" in
  windows/*)
    CANDIDATE="build/bin/${OUTPUT_NAME}.exe"
    ;;
  darwin/*)
    CANDIDATE="build/bin/${OUTPUT_NAME}.app"
    ;;
  *)
    CANDIDATE="build/bin/${OUTPUT_NAME}"
    ;;
esac

# Wails puede variar el nombre real (quintatimer-uploader.exe / Uploader.exe).
if [[ -e "$CANDIDATE" ]]; then
  ARTIFACT="$CANDIDATE"
else
  ARTIFACT="$(find build/bin -maxdepth 1 ! -name bin | head -1)"
fi

if [[ -z "${ARTIFACT:-}" || ! -e "$ARTIFACT" ]]; then
  echo "ERROR: no se encontró artefacto para ${PLATFORM} en build/bin/" >&2
  exit 1
fi

echo "==> Artefacto:  ${ARTIFACT}"

mkdir -p "$DIST_DIR"
rm -f "$RELEASE_ZIP"

# El ZIP reúne el Desktop y, en Windows, agent.exe en la misma raíz, tal como
# espera findAgentBinary() (busca junto al ejecutable del Desktop). En Windows
# se incluye también el instalador NSIS generado por wails build --nsis.
FILES_TO_ZIP=("$ARTIFACT")
if [[ -e build/bin/agent.exe ]]; then
  FILES_TO_ZIP+=("build/bin/agent.exe")
fi
if [[ "${PLATFORM}" == windows/* ]]; then
  INSTALLER="$(find build/bin -maxdepth 1 -name '*installer.exe' | head -1)"
  if [[ -n "$INSTALLER" ]]; then
    FILES_TO_ZIP+=("$INSTALLER")
  fi
fi
zip -r -j "$RELEASE_ZIP" "${FILES_TO_ZIP[@]}" >/dev/null

echo
echo "==> Listo: ${RELEASE_ZIP}"
ls -lh "$RELEASE_ZIP"