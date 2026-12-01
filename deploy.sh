#!/usr/bin/env bash
set -euo pipefail

trap 'echo "\nDeploy dibatalkan atau gagal." >&2' ERR

REPO_NAME=${REPO_NAME:-"kasir-pos"}
REMOTE=${REMOTE:-"origin"}
BRANCH=${BRANCH:-"main"}

SKIP_CHECK=false
PUSH_ONLY=false
VERBOSE=false
for arg in "$@"; do
  case "$arg" in
    --skip-check) SKIP_CHECK=true ;;
    --push-only) PUSH_ONLY=true ;;
    --verbose) VERBOSE=true ;;
    -v) VERBOSE=true ;;
    --help|--h|-h)
      echo "Usage: $0 [OPTIONS]"
      echo
      echo "Opsi:"
      echo "  --skip-check   Lompati verifikasi git diff"
      echo "  --push-only    Hanya push ke GitHub, jangan deploy ke Vercel"
      echo "  --verbose      Tampilkan output git dan vercel secara detail"
      echo "  --help         Bantuan cepat"
      exit 0
      ;;
    *) echo "Argumen tidak dikenal: $arg" >&2; exit 1 ;;
  esac
done

echo "==> Repo: $REPO_NAME ($REMOTE / $BRANCH)"

echo "==> Verifikasi perubahan Git..."
if ! git diff --quiet; then
  echo "Ada perubahan yang belum di-commit:"
  git status --short
  echo
  if [ "$SKIP_CHECK" = false ]; then
    echo "Commit atau lewati dengan: $0 --skip-check"
    exit 1
  fi
  echo " Lewati verifikasi (--skip-check)."
fi

if ! git diff --cached --quiet; then
  echo "Ada file yang sudah di-add tapi belum di-commit."
fi

COMMIT_MSG=$(git log -1 --pretty=%B 2>/dev/null || echo "(tidak ada commit sebelumnya)")
echo "Commit terakhir: $COMMIT_MSG"

echo "==> Push ke GitHub..."
if [ "$VERBOSE" = true ]; then
  git push "$REMOTE" "$BRANCH"
else
  git push "$REMOTE" "$BRANCH" >/dev/null
fi

if [ "$PUSH_ONLY" = true ]; then
  echo "Selesai: push ke GitHub saja."
  echo "Production alias: https://go-api-starter-ashen.vercel.app"
  exit 0
fi

echo "==> Deploy ke Vercel production..."
if [ "$VERBOSE" = true ]; then
  vercel redeploy go-api-starter-dd1e9uu11-ninofelinos-projects.vercel.app --environment=production
else
  vercel redeploy go-api-starter-dd1e9uu11-ninofelinos-projects.vercel.app --environment=production >/dev/null
fi

echo "==> Cek respons production..."
if curl -fsSL -m 20 https://go-api-starter-ashen.vercel.app/ >/dev/null; then
  echo "Deploy berhasil: https://go-api-starter-ashen.vercel.app"
else
  echo "Warning: cek URL production gagal." >&2
  exit 1
fi
