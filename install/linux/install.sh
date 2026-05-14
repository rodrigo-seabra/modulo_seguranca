#!/usr/bin/env bash
set -euo pipefail

SERVICE_NAME="hostbr-seguranca"
SYSTEM_USER="hostbr-seguranca"
INSTALL_BIN_DIR="/opt/hostbr-seguranca"
STATE_HOME="/var/lib/${SYSTEM_USER}"

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
agent_src="${script_dir}/hostbr-seguranca"

if [[ ! -f "${agent_src}" ]]; then
	echo "Não encontrei hostbr-seguranca nesta pasta. Extraia o tarball completo e rode de lá." >&2
	exit 1
fi

if [[ "$(id -u)" -ne 0 ]]; then
	echo "Execute como root, por exemplo: sudo ./install.sh" >&2
	exit 1
fi

if ! id -u "${SYSTEM_USER}" &>/dev/null; then
	useradd --system --home-dir "${STATE_HOME}" --create-home --shell /usr/sbin/nologin "${SYSTEM_USER}"
fi

install -d -m 0755 "${INSTALL_BIN_DIR}"
install -m 0755 "${agent_src}" "${INSTALL_BIN_DIR}/hostbr-seguranca"
chown root:root "${INSTALL_BIN_DIR}/hostbr-seguranca"

install -d -m 0700 -o "${SYSTEM_USER}" -g "${SYSTEM_USER}" "${STATE_HOME}"

install -m 0644 "${script_dir}/hostbr-seguranca.service" "/etc/systemd/system/${SERVICE_NAME}.service"
systemctl daemon-reload
systemctl enable --now "${SERVICE_NAME}.service"

echo "Instalado. Status:"
systemctl --no-pager -l status "${SERVICE_NAME}.service" || true
echo
echo "Teste: curl -s http://127.0.0.1:38291/health"
echo "Logs: journalctl -u ${SERVICE_NAME} -f"
