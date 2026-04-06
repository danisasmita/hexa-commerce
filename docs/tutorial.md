# 🧪 Tutorial: Melihat Cakupan Tes (Coverage)

Gunakan perintah bawaan Go untuk melihat bagian mana saja yang sudah dites (Hijau) dan yang belum (Merah).

## 🚀 Langkah-langkah Visual Coverage

1. Buka terminal di folder `backend`.
2. Jalankan perintah untuk membuat profile coverage:
   ```bash
   go test -coverprofile=coverage.out ./...
   ```
3. Buka hasilnya secara visual di browser Anda:
   ```bash
   go tool cover -html=coverage.out
   ```

---

# 📝 Tutorial: Update Dokumentasi API (Swagger)

Setiap kali Anda menambahkan endpoint baru atau mengubah informasi API, Anda harus memperbarui dokumentasi Swagger.

## 🚀 Langkah-langkah Generate Ulang

### 1. Tambahkan Anotasi di Handler
Pastikan Anda sudah menulis komentar Swagger (seperti `@Summary`, `@Router`) di atas fungsi handler Anda.

### 2. Jalankan Perintah Swag
```bash
~/go/bin/swag init -g cmd/main.go --output docs
```

### 3. Verifikasi
1. Jalankan aplikasi: `go run cmd/main.go`
2. Buka browser: [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

---
*Tips: Selalu jaga kode Anda tetap Hijau (Tested) dan Dokumentasi tetap Update! Standar industri adalah menggunakan alat bawaan Go untuk keandalan maksimal.*
