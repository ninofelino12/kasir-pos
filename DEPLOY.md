# Cara Push ke GitHub dan Deploy ke Vercel

Repo ini: **kasir-pos**
- Lokal: `/home/ninofelino12/kasir`
- Remote: `https://github.com/ninofelino12/kasir-pos.git`
- Branch default: `main`

## 1. Commit perubahan

```bash
cd /home/ninofelino12/kasir
git add cmd/server/main.go vercel.json api/cashier.html   # sesuaikan file
git commit -m "deskripsikan perubahan"
```

Cek apa saja yang akan dikirim:
```bash
git status
git diff --cached
```

## 2. Push ke GitHub

```bash
git push origin main
```

Jika muncul error autentikasi, gunakan HTTPS dengan token, SSH, atau `git credential` yang sudah tersedia di lingkungan ini.

## 3. Deploy ke Vercel production

Satu file deploy helper sudah ada:
```bash
./deploy.sh
```

Atau langkah manual:
```bash
# deploy ulang production dari deployment yang sudah ada
vercel redeploy go-api-starter-dd1e9uu11-ninofelinos-projects.vercel.app --environment=production
```

Catatan:
- `vercel --prod` digunakan hanya untuk deploy awal.
- Untuk redeploy, jangan pakai `--prod`; gunakan `--environment=production`.

## 4. Cek hasil deploy

Alias production:
```
https://go-api-starter-ashen.vercel.app
```

Cek cepat dengan curl:
```bash
curl -fsSL -m 20 https://go-api-starter-ashen.vercel.app/
```

Endpoint baca produk (contoh smoke test):
```bash
curl -fsSL -m 20 https://go-api-starter-ashen.vercel.app/products
curl -fsSL -m 20 https://go-api-starter-ashen.vercel.app/products/barcode?barcode=SKU1
curl -fsSL -m 20 https://go-api-starter-ashen.vercel.app/invoice/number
```

## Variasi

- Push tanpa commit ulang (jika sudah commit):
  ```bash
  git push
  ```
- Push branch lain ke remote dengan nama berbeda:
  ```bash
  git push origin nama-branch
  ```
- Lihat riwayat push terakhir:
  ```bash
  git log --oneline -5
  git remote -v
  ```

## File penting di repo ini

- `cmd/server/main.go`
- `vercel.json`
- `api/cashier.html`
- `internal/handlers/*`
- `go.mod` / `go.sum`
