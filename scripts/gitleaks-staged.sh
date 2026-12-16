#!/usr/bin/env sh
# Ejecuta gitleaks sobre los cambios staged si el binario está disponible.
# En CI el escaneo completo corre en .github/workflows/security.yml.
set -eu

if command -v gitleaks >/dev/null 2>&1; then
  exec gitleaks git --pre-commit --staged
fi

echo "gitleaks no está instalado; se omite el escaneo local (CI lo ejecuta en security.yml)." >&2
