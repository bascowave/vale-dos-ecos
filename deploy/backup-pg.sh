#!/usr/bin/env bash
# Backup diário compactado do PostgreSQL (pg_dump -Fc) com retenção 7 diários + 4 semanais,
# criptografia assimétrica obrigatória por padrão (age) e envio opcional (opt-in) para Cloudflare R2.
#
# Uso (via Docker Compose na VPS, criptografado com chave pública age):
#   BACKUP_AGE_RECIPIENT="age1..." ./deploy/backup-pg.sh
#
# Uso (via DATABASE_URL direta, fora do Docker):
#   BACKUP_AGE_RECIPIENT="age1..." \
#   DATABASE_URL="postgres://vale:senha@127.0.0.1:5432/vale?sslmode=disable" \
#   ./deploy/backup-pg.sh
#
# Envio opcional para Cloudflare R2 (requer age + rclone ou aws CLI; recusa envio sem cifra):
#   BACKUP_AGE_RECIPIENT="age1..." \
#   R2_BUCKET="<BUCKET>" \
#   R2_ENDPOINT="https://<ACCOUNT_ID>.r2.cloudflarestorage.com" \
#   R2_ACCESS_KEY_ID="<ACCESS_KEY_ID>" \
#   R2_SECRET_ACCESS_KEY="<SECRET_ACCESS_KEY>" \
#   ./deploy/backup-pg.sh
#
# Uso apenas local/dev sem criptografia (recusado quando R2_BUCKET está definida):
#   BACKUP_SEM_CIFRA=1 ./deploy/backup-pg.sh
#
# Cron diário recomendado (03:15 UTC):
#   15 3 * * * cd /opt/vale-dos-ecos && BACKUP_AGE_RECIPIENT="age1..." ./deploy/backup-pg.sh >> /var/log/vale-backup.log 2>&1

set -euo pipefail
umask 077

BACKUP_DIR="${BACKUP_DIR:-/var/backups/vale-dos-ecos}"
COMPOSE_FILE="${COMPOSE_FILE:-deploy/docker-compose.vps.yml}"
ENV_FILE="${ENV_FILE:-deploy/.env}"
PG_USER="${POSTGRES_USER:-vale}"
PG_DB="${POSTGRES_DB:-vale}"
RETENCAO_DIARIA="${RETENCAO_DIARIA:-7}"
RETENCAO_SEMANAL="${RETENCAO_SEMANAL:-4}"

# Criptografia ponta-a-ponta (obrigatória por padrão; apenas a chave pública age1... fica no servidor).
BACKUP_AGE_RECIPIENT="${BACKUP_AGE_RECIPIENT:-}"
BACKUP_SEM_CIFRA="${BACKUP_SEM_CIFRA:-0}"

# Opções de envio off-site para Cloudflare R2 (desligado se R2_BUCKET estiver vazia).
R2_BUCKET="${R2_BUCKET:-}"
R2_ENDPOINT="${R2_ENDPOINT:-}"
R2_PREFIX="${R2_PREFIX:-postgres/${PG_DB}}"
R2_REGION="${R2_REGION:-auto}"
R2_ACCESS_KEY_ID="${R2_ACCESS_KEY_ID:-}"
R2_SECRET_ACCESS_KEY="${R2_SECRET_ACCESS_KEY:-}"

# Zero ou negativo apagaria todos os backups, até o recém-criado; "08" ou "7d" nunca apagaria nada.
validar_retencao() {
	if [[ ! "${RETENCAO_DIARIA}" =~ ^[1-9][0-9]{0,3}$ || ! "${RETENCAO_SEMANAL}" =~ ^[1-9][0-9]{0,3}$ ]]; then
		echo "Erro: RETENCAO_DIARIA e RETENCAO_SEMANAL devem ser números inteiros de 1 a 9999." >&2
		exit 1
	fi
}

validar_cripto() {
	if [[ "${BACKUP_SEM_CIFRA}" == "1" ]]; then
		if [[ -n "${R2_BUCKET}" ]]; then
			echo "Erro: BACKUP_SEM_CIFRA=1 não é permitido quando R2_BUCKET está definida (cópias off-site devem ser criptografadas)." >&2
			exit 1
		fi
		echo "[$(date -u +%FT%TZ)] AVISO: backup local sem criptografia (BACKUP_SEM_CIFRA=1)." >&2
		return 0
	fi
	if [[ -z "${BACKUP_AGE_RECIPIENT}" ]]; then
		echo "Erro: BACKUP_AGE_RECIPIENT (chave pública age1...) é obrigatória. Use BACKUP_SEM_CIFRA=1 apenas em dev/local sem R2." >&2
		exit 1
	fi
	if [[ "${BACKUP_AGE_RECIPIENT}" != age1* ]]; then
		echo "Erro: BACKUP_AGE_RECIPIENT deve ser uma chave pública age válida (prefixo age1...)." >&2
		exit 1
	fi
	if ! command -v age >/dev/null 2>&1; then
		echo "Erro: utilitário 'age' não está instalado (necessário para criptografar os backups)." >&2
		exit 1
	fi
}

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

# Tira a senha de DATABASE_URL: URL_SEM_SENHA vai em --dbname e URL_SENHA em PGPASSWORD,
# para não expor a senha em argv / ps. As mensagens de erro nunca mostram a URL.
preparar_url() {
	URL_SEM_SENHA=""
	URL_SENHA=""
	if [[ -z "${DATABASE_URL:-}" ]]; then
		return 0
	fi

	local re='^(postgres(ql)?://)(([^/@]*)@)?(.*)$'
	if [[ ! "${DATABASE_URL}" =~ ${re} ]]; then
		echo "Erro: DATABASE_URL em formato não reconhecido (use postgres://usuario:senha@host:porta/banco)." >&2
		exit 1
	fi
	local esquema="${BASH_REMATCH[1]}"
	local userinfo="${BASH_REMATCH[4]}"
	local resto="${BASH_REMATCH[5]}"
	local usuario="${userinfo%%:*}"
	# '@' sobrando indica '@' ou '/' sem %XX na senha.
	if [[ "${resto}" == *@* || "${usuario}" == *\?* ]]; then
		echo "Erro: DATABASE_URL em formato não reconhecido (na senha, escreva '@' como %40 e '/' como %2F)." >&2
		exit 1
	fi

	local consulta="" par chave
	local -a pares=()
	if [[ "${resto}" == *\?* ]]; then
		consulta="${resto#*\?}"
	fi
	IFS='&' read -r -a pares <<< "${consulta}"
	for par in ${pares[@]+"${pares[@]}"}; do
		chave="${par%%=*}"
		# Nome com %XX também é recusado: a libpq o decodifica (pass%77ord = password).
		if [[ "${chave}" == "password" || "${chave}" == "sslpassword" || "${chave}" == *%* ]]; then
			echo "Erro: DATABASE_URL não pode ter senha nos parâmetros; use postgres://usuario:senha@host:porta/banco." >&2
			exit 1
		fi
	done

	if [[ "${userinfo}" != *:* ]]; then
		URL_SEM_SENHA="${DATABASE_URL}"
		return 0
	fi

	local senha="${userinfo#*:}"
	local validos='^([^%]|%[0-9A-Fa-f]{2})*$'
	if [[ ! "${senha}" =~ ${validos} || "${senha}" == *%00* ]]; then
		echo "Erro: DATABASE_URL com codificação %XX inválida na senha (escreva '%' como %25)." >&2
		exit 1
	fi
	# Barras invertidas literais são dobradas antes de o printf '%b' interpretar os \xXX.
	local barra='\' prefixo_hex='\x'
	senha="${senha//"${barra}"/"${barra}${barra}"}"
	senha="${senha//\%/"${prefixo_hex}"}"
	printf -v URL_SENHA '%b' "${senha}"

	if [[ -n "${usuario}" ]]; then
		usuario="${usuario}@"
	fi
	URL_SEM_SENHA="${esquema}${usuario}${resto}"
}

validar_retencao
validar_cripto
validar_r2
preparar_url

DAILY_DIR="${BACKUP_DIR}/daily"
WEEKLY_DIR="${BACKUP_DIR}/weekly"
mkdir -p "${DAILY_DIR}" "${WEEKLY_DIR}"
chmod 700 "${BACKUP_DIR}" "${DAILY_DIR}" "${WEEKLY_DIR}"

# Sobras de um processo morto à força (podem estar em claro). Só temporários deste script,
# parados há mais de 60 minutos; nunca .dump nem .dump.age.
find "${DAILY_DIR}" "${WEEKLY_DIR}" -maxdepth 1 -type f \( -name 'vale-*.tmp' -o -name 'vale-*.tmp.*' \) -mmin +60 -exec rm -f {} +

STAMP="$(date -u +%Y-%m-%d_%H%M%SZ)"
DOW="$(date -u +%u)" # 7 = domingo
TMP_FILE="$(mktemp "${DAILY_DIR}/vale-${STAMP}.tmp.XXXXXX")"
AGE_TMP_FILE=""
WEEKLY_TMP_FILE=""

cleanup() {
	if [[ -n "${TMP_FILE}" ]]; then
		rm -f "${TMP_FILE}"
	fi
	if [[ -n "${AGE_TMP_FILE}" ]]; then
		rm -f "${AGE_TMP_FILE}"
	fi
	if [[ -n "${WEEKLY_TMP_FILE}" ]]; then
		rm -f "${WEEKLY_TMP_FILE}"
	fi
}
trap cleanup EXIT

echo "[$(date -u +%FT%TZ)] Iniciando backup PostgreSQL (${PG_DB})..."

if [[ -n "${DATABASE_URL:-}" ]]; then
	# A senha vai só no ambiente deste comando; a URL em argv já está sem ela.
	if [[ -n "${URL_SENHA}" ]]; then
		PGPASSWORD="${URL_SENHA}" pg_dump -Fc --no-owner --no-privileges --dbname="${URL_SEM_SENHA}" > "${TMP_FILE}"
	else
		pg_dump -Fc --no-owner --no-privileges --dbname="${URL_SEM_SENHA}" > "${TMP_FILE}"
	fi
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

if [[ "${BACKUP_SEM_CIFRA}" == "1" ]]; then
	SUFIXO_EXT=".dump"
	FINAL_FILE="${DAILY_DIR}/vale-${STAMP}${SUFIXO_EXT}"
	mv -f "${TMP_FILE}" "${FINAL_FILE}"
	TMP_FILE=""
else
	SUFIXO_EXT=".dump.age"
	AGE_TMP_FILE="$(mktemp "${DAILY_DIR}/vale-${STAMP}.age.tmp.XXXXXX")"
	age -r "${BACKUP_AGE_RECIPIENT}" -o "${AGE_TMP_FILE}" "${TMP_FILE}"
	chmod 600 "${AGE_TMP_FILE}"
	rm -f "${TMP_FILE}"
	TMP_FILE=""
	FINAL_FILE="${DAILY_DIR}/vale-${STAMP}${SUFIXO_EXT}"
	mv -f "${AGE_TMP_FILE}" "${FINAL_FILE}"
	AGE_TMP_FILE=""
fi

SIZE="$(du -h "${FINAL_FILE}" | cut -f1)"
echo "[$(date -u +%FT%TZ)] Backup diário verificado: ${FINAL_FILE} (${SIZE})"

WEEKLY_FILE=""
if [[ "${DOW}" == "7" ]]; then
	WEEKLY_FILE="${WEEKLY_DIR}/vale-week-${STAMP}${SUFIXO_EXT}"
	# Copia para um temporário: com o disco cheio, uma cópia cortada não pode passar por backup bom.
	WEEKLY_TMP_FILE="$(mktemp "${WEEKLY_DIR}/vale-week-${STAMP}.tmp.XXXXXX")"
	cp -p "${FINAL_FILE}" "${WEEKLY_TMP_FILE}"
	mv -f "${WEEKLY_TMP_FILE}" "${WEEKLY_FILE}"
	WEEKLY_TMP_FILE=""
	echo "[$(date -u +%FT%TZ)] Cópia semanal salva: ${WEEKLY_FILE}"
fi

# Retenção segura para disco de 100 GB: mantém apenas os N arquivos mais recentes (ordem UTC lexicográfica).
podar() {
	local dir="$1"
	local manter="$2"
	local i=0
	local -a arquivos=()
	local prev_nullglob
	prev_nullglob="$(shopt -p nullglob || true)"
	shopt -s nullglob
	arquivos=("${dir}"/vale-*.dump.age "${dir}"/vale-*.dump)
	eval "${prev_nullglob}"
	if (( ${#arquivos[@]} == 0 )); then
		return 0
	fi
	while IFS= read -r arq; do
		[[ -z "${arq}" ]] && continue
		i=$((i + 1))
		if (( i > manter )); then
			rm -f "${arq}"
			echo "[$(date -u +%FT%TZ)] Removido backup antigo: ${arq}"
		fi
	done < <(LC_ALL=C printf '%s\n' "${arquivos[@]}" | sort -r)
}

podar "${DAILY_DIR}" "${RETENCAO_DIARIA}"
podar "${WEEKLY_DIR}" "${RETENCAO_SEMANAL}"

# O envio vem depois da poda: uma falha no R2 sai com erro sem deixar o disco encher.
if [[ -n "${R2_BUCKET}" ]]; then
	enviar_r2 "${FINAL_FILE}" "daily/vale-${STAMP}${SUFIXO_EXT}"
	if [[ -n "${WEEKLY_FILE}" ]]; then
		enviar_r2 "${WEEKLY_FILE}" "weekly/vale-week-${STAMP}${SUFIXO_EXT}"
	fi
fi

echo "[$(date -u +%FT%TZ)] Backup concluído."
