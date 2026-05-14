#!/usr/bin/env bash
# Gera dist/HostBR-Seguranca-linux-amd64.tar.gz no Ubuntu (ou outro Linux com Go instalado).
set -euo pipefail
root="$(cd "$(dirname "$0")" && pwd)"
dist="${root}/dist"
stage="${dist}/linux-bundle"
rm -rf "${stage}"
mkdir -p "${stage}"

(
	cd "${root}"
	go build -trimpath -ldflags='-s -w' -o "${stage}/hostbr-seguranca" .
)

cp "${root}/install/linux/hostbr-seguranca.service" "${stage}/"
cp "${root}/install/linux/install.sh" "${stage}/"
chmod +x "${stage}/install.sh"

out="${dist}/HostBR-Seguranca-linux-amd64.tar.gz"
tar -czf "${out}" -C "${stage}" .
rm -rf "${stage}"

echo "Pronto: ${out}"
echo "Na VPS: scp o .tar.gz, tar -xzf ..., cd na pasta extraída, sudo bash install.sh"
