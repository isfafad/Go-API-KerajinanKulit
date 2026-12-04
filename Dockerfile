# --- Tahap 1: Build (Merakit Aplikasi) ---
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Salin file 'go.mod' dan 'go.sum' dulu
COPY go.mod go.sum ./
# Unduh semua library/dependency
RUN go mod download

# Salin semua sisa kode project Anda (kredensial sensitif diabaikan oleh .dockerignore)
COPY . .

# Build/compile aplikasi Go Anda
# Kita target "." (direktori saat ini) karena app.go ada di root
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/main .

# --- Tahap 2: Final (Aplikasi Jadi) ---
# Mulai dari image 'alpine' kosong yang SANGAT KECIL
FROM alpine:latest
WORKDIR /app

# Hanya salin hasil build (file 'main') dari tahap 1
COPY --from=builder /app/main .

# Catatan: serviceAccountKey.json dimount via volume di docker-compose.yml
# agar kredensial Firebase tidak tertanam permanen di dalam Docker image.

# BUAT folder uploads di dalam container
# Folder ini akan kita "pasang" ke volume agar datanya awet
RUN mkdir -p /app/uploads

# (Opsional) Jika Anda pakai file .env, salin juga
# COPY .env .

# Beri tahu Docker port berapa yang dipakai aplikasi Anda
# (Asumsi port 8080, sesuaikan jika beda di app.go)
EXPOSE 8080

# Perintah untuk menjalankan aplikasi
CMD ["./main"]