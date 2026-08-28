module mathplatform-backend

go 1.22

require (
	github.com/go-playground/validator/v10 v10.22.0
	github.com/gofiber/fiber/v2 v2.52.5
	github.com/golang-jwt/jwt/v5 v5.2.1
	github.com/google/uuid v1.6.0
	github.com/joho/godotenv v1.5.1
	github.com/microcosm-cc/bluemonday v1.0.27
	golang.org/x/crypto v0.33.0
	gorm.io/driver/mysql v1.5.7
	gorm.io/gorm v1.25.10
)

require (
	github.com/andybalholm/brotli v1.0.5 // indirect
	github.com/aymerick/douceur v0.2.0 // indirect
	github.com/gabriel-vasile/mimetype v1.4.3 // indirect
	github.com/go-playground/locales v0.14.1 // indirect
	github.com/go-playground/universal-translator v0.18.1 // indirect
	github.com/go-sql-driver/mysql v1.7.0 // indirect
	github.com/gorilla/css v1.0.1 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	github.com/klauspost/compress v1.17.0 // indirect
	github.com/leodido/go-urn v1.4.0 // indirect
	github.com/mattn/go-colorable v0.1.13 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/mattn/go-runewidth v0.0.15 // indirect
	github.com/philhofer/fwd v1.1.2 // indirect
	github.com/rivo/uniseg v0.2.0 // indirect
	github.com/tinylib/msgp v1.1.8 // indirect
	github.com/valyala/bytebufferpool v1.0.0 // indirect
	github.com/valyala/fasthttp v1.51.0 // indirect
	github.com/valyala/tcplisten v1.0.0 // indirect
	golang.org/x/net v0.26.0 // indirect
	golang.org/x/sys v0.30.0 // indirect
	golang.org/x/text v0.22.0 // indirect
)

// Catatan: replace di bawah ini HANYA relevan untuk resolusi dependency di
// lingkungan build tertentu yang tidak bisa mengakses golang.org (mis. proxy
// terbatas). Jika lingkungan Anda punya akses internet normal, blok replace
// ini aman dihapus / diabaikan — `go mod tidy` akan tetap bekerja tanpanya.
replace (
	golang.org/x/crypto => github.com/golang/crypto v0.33.0
	golang.org/x/mod => github.com/golang/mod v0.17.0
	golang.org/x/net => github.com/golang/net v0.35.0
	golang.org/x/sync => github.com/golang/sync v0.10.0
	golang.org/x/sys => github.com/golang/sys v0.30.0
	golang.org/x/term => github.com/golang/term v0.29.0
	golang.org/x/text => github.com/golang/text v0.21.0
	golang.org/x/tools => github.com/golang/tools v0.4.0
	gopkg.in/yaml.v3 => github.com/go-yaml/yaml v0.0.0-20220521004930-f6f7691b1fde
	gorm.io/driver/mysql => github.com/go-gorm/mysql v1.5.7
	gorm.io/gorm => github.com/go-gorm/gorm v1.25.10
)
