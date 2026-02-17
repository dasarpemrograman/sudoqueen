# Sudoqueen

## Penjelasan Singkat
Aplikasi ini dapat digunakan untuk menyelesaikan puzzle LinkedIn Queens menggunakan exhaustive search.
Test states didapat dari situs [https://queens-game.com](https://queens-game.com)

## Requirements
Install Go Programming Language
### Linux
`curl -sS https://webi.sh/golang | sh; \
source ~/.config/envman/PATH.env`

### Windows
`curl.exe https://webi.ms/golang | powershell`

## Cara Kompilasi
`go build -o bin/sudoqueen src/main.go`

## Cara Menjalankan dan Menggunakan
1. Ganti konfigurasi aplikasi (input dan output filename serta interval live update ke layar) di file .env
2. Jalankan dengan `./bin/sudoqueen`

## Author
Muhammad Faiz Alfikrona 18223009
