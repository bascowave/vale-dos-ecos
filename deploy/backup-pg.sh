#!/usr/bin/env bash
# Backup diário compactado do PostgreSQL (pg_dump -Fc) com retenção 7 diários + 4 semanais
# e envio opcional (opt-in) para Cloudflare R2 (compatível com S3 e Bucket Lock).
#
# Uso (via Docker Compose na VPS):
#   ./deploy/backup-pg.sh
#
# Uso (via DATABASE_URL direta, fora do Docker):
#   DATABASE_URL="postgres://vale:senha@127.0.0.1:5432/vale?sslmode=disable" ./deploy/backup-pg.sh
#
# Envio opcional para Cloudflare R2 (requer rclone ou aws CLI):
#   R2_BUCKET="<BUCKET>" \
#   R2_ENDPOINT="https://<ACCOUNT_ID>.r2.cloudflarestorage.com" \
#   R2_ACCESS_KEY_ID="<ACCESS_KEY_ID>" \
#   R2_SECRET_ACCESS_KEY="<SECRET_ACCESS_KEY>" \
#   ./deploy/backup-pg.sh
#   # Opcional: BACKUP_AGE_RECIPIENT="age1..." cifra a cópia enviada ao R2 (age).
#
# Cron diário recomendado (03:15 UTC):
#   15 3 * * * cd /opt/vale-dos-ecos && ./deploy/backup-pg.sh >> /var/log/vale-backup.log 2>&1

set -euo pipefail

BACKUP_DIR="${BACKUP_DIR:-/var/backups/vale-dos-ecos}"
COMPOSE_FILE="${COMPOSE_FILE:-deploy/docker-compose.vps.yml}"
ENV_FILE="${ENV_FILE:-deploy/.env}"
PG_USER="${POSTGRES_USER:-vale}"
PG_DB="${POSTGRES_DB:-vale}"
RETENCAO_DIARIA="${RETENCAO_DIARIA:-7}"
RETENCAO_SEMANAL="${RETENCAO_SEMANAL:-4}"

# Opções de envio off-site para Cloudflare R2 (desligado se R2_BUCKET estiver vazia).
R2_BUCKET="${R2_BUCKET:-}"
R2_ENDPOINT="${R2_ENDPOINT:-}"
R2_PREFIX="${R2_PREFIX:-postgres/${PG_DB}}"
R2_REGION="${R2_REGION:-auto}"
R2_ACCESS_KEY_ID="${R2_ACCESS_KEY_ID:-}"
R2_SECRET_ACCESS_KEY="${R2_SECRET_ACCESS_KEY:-}"
BACKUP_AGE_RECIPIENT="${BACKUP_AGE_RECIPIENT:-}"

validar_r2() {
	if [[ -z "${R2_BUCKET}" ]]; then
		return 0
	fi
	if [[ -z "${R2_ENDPOINT}" || -z "${R2_ACCESS_KEY_ID}" || -z "${R2_SECRET_ACCESS_KEY}" ]]; then
		echo "Erro: com R2_BUCKET definida, informe R2_ENDPOINT, R2_ACCESS_KEY_ID e R2_SECRET_ACCESS_KEY." >&2
		exit 1
	fi
	R2_ENDPOINT="${R2_ENDPOINT%/}"
	if [[ "${R2_ENDPOINT}" != https://* || "${R2_ENDPOINT#https://}" == */* ]]; then
		echo "Erro: R2_ENDPOINT deve estar no formato https://<ACCOUNT_ID>.r2.cloudflarestorage.com (sem caminho ou /<bucket>)." >&2
		exit 1
	fi
	R2_PREFIX="${R2_PREFIX#/}"
	R2_PREFIX="${R2_PREFIX%/}"
	if ! command -v rclone >/dev/null 2>&1 && ! command -v aws >/dev/null 2>&1; then
		echo "Erro: R2_BUCKET definida, mas nem 'rclone' nem 'aws' estão instalados." >&2
		exit 1
	fi
	if [[ -n "${BACKUP_AGE_RECIPIENT}" ]] && ! command -v age >/dev/null 2>&1; then
		echo "Erro: BACKUP_AGE_RECIPIENT definida, mas 'age' não está instalado." >&2
		exit 1
	fi
}

# Envia um arquivo local ao R2 usando apenas variáveis de ambiente (sem credenciais em ps)
# e sem apagar objetos remotos (a poda remota fica nas Lifecycle Rules do bucket).
enviar_r2() {
	local arquivo_local="$1"
	local dest_rel="$2"
	local chave="${dest_rel}"
	if [[ -n "${R2_PREFIX}" ]]; then
		chave="${R2_PREFIX}/${dest_rel}"
	fi
	if command -v rclone >/dev/null 2>&1; then
		RCLONE_CONFIG_R2_TYPE=s3 \
		RCLONE_CONFIG_R2_PROVIDER=Cloudflare \
		RCLONE_CONFIG_R2_ACCESS_KEY_ID="${R2_ACCESS_KEY_ID}" \
		RCLONE_CONFIG_R2_SECRET_ACCESS_KEY="${R2_SECRET_ACCESS_KEY}" \
		RCLONE_CONFIG_R2_ENDPOINT="${R2_ENDPOINT}" \
		RCLONE_CONFIG_R2_REGION="${R2_REGION}" \
		RCLONE_CONFIG_R2_NO_CHECK_BUCKET=true \
			rclone copyto "${arquivo_local}" "r2:${R2_BUCKET}/${chave}"
	else
		AWS_ACCESS_KEY_ID="${R2_ACCESS_KEY_ID}" \
		AWS_SECRET_ACCESS_KEY="${R2_SECRET_ACCESS_KEY}" \
		AWS_DEFAULT_REGION="${R2_REGION}" \
			aws s3 cp --endpoint-url "${R2_ENDPOINT}" "${arquivo_local}" "s3://${R2_BUCKET}/${chave}"
	fi
	echo "[$(date -u +%FT%TZ)] Backup enviado ao R2: s3://${R2_BUCKET}/${chave}"
}

validar_r2

DAILY_DIR="${BACKUP_DIR}/daily"
WEEKLY_DIR="${BACKUP_DIR}/weekly"
mkdir -p "${DAILY_DIR}" "${WEEKLY_DIR}"

STAMP="$(date -u +%Y-%m-%d_%H%M%SZ)"
DOW="$(date -u +%u)" # 7 = domingo
TMP_FILE="${DAILY_DIR}/vale-${STAMP}.dump.tmp"
FINAL_FILE="${DAILY_DIR}/vale-${STAMP}.dump"
AGE_TMP_FILE=""

cleanup() {
	rm -f "${TMP_FILE}"
	if [[ -n "${AGE_TMP_FILE}" ]]; then
		rm -f "${AGE_TMP_FILE}"
	fi
}
trap cleanup EXIT

echo "[$(date -u +%FT%TZ)] Iniciando backup PostgreSQL (${PG_DB})..."

if [[ -n "${DATABASE_URL:-}" ]]; then
	pg_dump -Fc --no-owner --no-privileges --dbname="${DATABASE_URL}" > "${TMP_FILE}"
	pg_restore --list "${TMP_FILE}" > /dev/null
else
	COMPOSE_ARGS=(-f "${COMPOSE_FILE}")
	if [[ -f "${ENV_FILE}" ]]; then
		COMPOSE_ARGS+=(--env-file "${ENV_FILE}")
	fi
	docker compose "${COMPOSE_ARGS[@]}" exec -T postgres \
		sh -c 'pg_dump -Fc --no-owner --no-privileges -U "$POSTGRES_USER" -d "$POSTGRES_DB"' > "${TMP_FILE}"
	docker compose "${COMPOSE_ARGS[@]}" exec -T postgres \
		pg_restore --list < "${TMP_FILE}" > /dev/null
fi

chmod 600 "${TMP_FILE}"
mv -f "${TMP_FILE}" "${FINAL_FILE}"
SIZE="$(du -h "${FINAL_FILE}" | cut -f1)"
echo "[$(date -u +%FT%TZ)] Backup diário verificado: ${FINAL_FILE} (${SIZE})"

WEEKLY_FILE=""
if [[ "${DOW}" == "7" ]]; then
	WEEKLY_FILE="${WEEKLY_DIR}/vale-week-${STAMP}.dump"
	cp -p "${FINAL_FILE}" "${WEEKLY_FILE}"
	echo "[$(date -u +%FT%TZ)] Cópia semanal salva: ${WEEKLY_FILE}"
fi

if [[ -n "${R2_BUCKET}" ]]; then
	UPLOAD_FILE="${FINAL_FILE}"
	SUFIXO_EXT=".dump"
	if [[ -n "${BACKUP_AGE_RECIPIENT}" ]]; then
		AGE_TMP_FILE="${DAILY_DIR}/vale-${STAMP}.dump.age.tmp"
		age -r "${BACKUP_AGE_RECIPIENT}" -o "${AGE_TMP_FILE}" "${FINAL_FILE}"
		chmod 600 "${AGE_TMP_FILE}"
		UPLOAD_FILE="${AGE_TMP_FILE}"
		SUFIXO_EXT=".dump.age"
	fi
	enviar_r2 "${UPLOAD_FILE}" "daily/vale-${STAMP}${SUFIXO_EXT}"
	if [[ -n "${WEEKLY_FILE}" ]]; then
		enviar_r2 "${UPLOAD_FILE}" "weekly/vale-week-${STAMP}${SUFIXO_EXT}"
	fi
fi

# Retenção segura para disco de 100 GB: mantém apenas os N arquivos mais recentes.
podar() {
	local dir="$1"
	local manter="$2"
	local i=0
	while IFS= read -r arq; do
		[[ -z "${arq}" ]] && continue
		i=$((i + 1))
		if (( i > manter )); then
			rm -f "${arq}"
			echo "[$(date -u +%FT%TZ)] Removido backup antigo: ${arq}"
		fi
	done < <(ls -1t "${dir}"/*.dump 2>/dev/null || true)
}

podar "${DAILY_DIR}" "${RETENCAO_DIARIA}"
podar "${WEEKLY_DIR}" "${RETENCAO_SEMANAL}"

echo "[$(date -u +%FT%TZ)] Backup concluído."
