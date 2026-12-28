#!/usr/bin/env bash
# Roda uma fatia dos testes de um pacote: fatia-testes.sh <fatia> <total> [opções do go test] <pacote>
# A lista vem do próprio go test, então teste novo entra sozinho em alguma fatia.
set -euo pipefail
fatia=$1 total=$2
shift 2
lista=$(go test -list . "$@")
nomes=$(awk -v f="$fatia" -v t="$total" '/^(Test|Example|Fuzz)/ { if (n++ % t == f - 1) print $1 }' <<<"$lista")
if [ -z "$nomes" ]; then
  echo "Nenhum teste na fatia $fatia de $total." >&2
  exit 1
fi
echo "Fatia $fatia de $total: $(wc -l <<<"$nomes") testes"
go test -run "^($(paste -sd '|' - <<<"$nomes"))\$" "$@"
