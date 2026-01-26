# Gin PostgreSQL API

Hướng dẫn cài đặt và chạy dự án API viết bằng Go + Gin (Windows / PowerShell).

## Tổng quan
- Ngôn ngữ: Go
- Framework: Gin
- Cơ sở dữ liệu: PostgreSQL
- Port mặc định: 8080

> Lưu ý: file `config/database.go` hiện đang chứa DSN (chuỗi kết nối) được hard-code. Bạn nên thay bằng biến môi trường hoặc một file cấu hình để tránh lộ thông tin nhạy cảm.

## Yêu cầu (Prerequisites)
- Go (phiên bản được chỉ định trong `go.mod`): go 1.22
- Git (nếu cần clone repository)
- PostgreSQL (nếu bạn muốn kết nối đến DB thật)

Kiểm tra phiên bản Go:

```powershell
go version
```

## Cài đặt nhanh
Mở PowerShell và chạy các lệnh sau:

```powershell
# di chuyển vào thư mục dự án
cd C:\Users\Admin\OneDrive\Desktop\golang\ginapi

# tải dependency
go mod download
```

## Chạy ứng dụng (development)
Bạn có thể chạy trực tiếp bằng `go run`:

```powershell
# chạy bằng go run
go run .
# hoặc
go run main.go
```

Ứng dụng sẽ lắng nghe trên http://localhost:8080

## Build (tạo file .exe trên Windows)

```powershell
# build và đặt file thực thi vào tmp\main.exe
go build -o tmp\main.exe .\main.go

# chạy file exe
.\tmp\main.exe
```

> Ghi chú: trong thư mục `tmp/` có sẵn một `main.exe` (nếu có), bạn có thể chạy trực tiếp `.	mp\main.exe`.

## Cấu hình cơ sở dữ liệu
File `config/database.go` hiện đang dùng một chuỗi DSN có sẵn (hard-coded):

```go
dsn := "host=ep-sweet-firefly-a1lubyao-pooler.ap-southeast-1.aws.neon.tech port=5432 user=land17_owner password=npg_Lubjstv0U8Ri dbname=land17 sslmode=require"
```

Bạn cần thay đổi `dsn` này để phù hợp với PostgreSQL của bạn. Ví dụ DSN kết nối tới PostgreSQL local:

```go
dsn := "host=localhost port=5432 user=postgres password=yourpassword dbname=yourdb sslmode=disable"
```

Để an toàn, tốt nhất là đọc các giá trị này từ biến môi trường. Ví dụ thay thế `ConnectDB` bằng phiên bản đơn giản sau:

```go
import (
    "database/sql"
    "fmt"
    "log"
    "os"
    _ "github.com/lib/pq"
)

func ConnectDB() {
    host := os.Getenv("DB_HOST")
    port := os.Getenv("DB_PORT")
    user := os.Getenv("DB_USER")
    pass := os.Getenv("DB_PASS")
    name := os.Getenv("DB_NAME")

    dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", host, port, user, pass, name)
    db, err := sql.Open("postgres", dsn)
    if err != nil {
        log.Fatal("Open DB error:", err)
    }
    if err = db.Ping(); err != nil {
        log.Fatal("Ping DB error:", err)
    }
    DB = db
    log.Println("PostgreSQL connected")
}
```

Và đặt biến môi trường trong PowerShell trước khi chạy app:

```powershell
$env:DB_HOST = "localhost"
$env:DB_PORT = "5432"
$env:DB_USER = "postgres"
$env:DB_PASS = "yourpassword"
$env:DB_NAME = "yourdb"

# sau đó chạy
go run .
```

## Kiểm thử API
Ví dụ gọi endpoint (GET) bằng PowerShell:

```powershell
Invoke-RestMethod -Uri http://localhost:8080/api/your-endpoint -Method GET
```

Hoặc dùng curl (nếu cài):

```powershell
curl http://localhost:8080/api/your-endpoint
```

Thay `api/your-endpoint` bằng route thực tế trong dự án (xem `routes/` để biết các route đã đăng ký).

## Hot-reload (auto-restart) với air

Trong quá trình phát triển, bạn có thể dùng `air` để tự động rebuild và restart khi file nguồn thay đổi.

1) Cài đặt `air` (PowerShell):

```powershell
# cài bằng go install (yêu cầu Go toolchain đã có)
go install github.com/cosmtrek/air@latest

# đảm bảo GOPATH/bin (hoặc GOBIN nếu bạn set) nằm trong PATH, ví dụ:
$env:Path += ";$env:USERPROFILE\go\bin"

# kiểm tra
air -v
```

2) Tạo file cấu hình `.air.toml` (đặt ở gốc dự án). Dưới đây là ví dụ tối giản phù hợp cho dự án này:

```toml
# .air.toml
root = "."
tmp_dir = "tmp"

[build]
    cmd = "go build -o tmp/main.exe ./main.go"
    bin = "tmp/main.exe"
    include_ext = ["go", "tpl", "tmpl", "html"]
    exclude_dir = ["tmp", "vendor"]

[log]
    time = true
```

3) Chạy dev server với hot-reload:

```powershell
# trong thư mục dự án
air
```

Khi file `.go` thay đổi, `air` sẽ chạy lệnh build và khởi động lại binary. Bạn có thể tinh chỉnh `cmd` trong `.air.toml` nếu muốn dùng `go run` thay vì build.

Gợi ý bảo mật: đừng commit `.air.toml` nếu nó chứa cấu hình đặc thù môi trường; thay vào đó commit một file mẫu như `.air.toml.example`.

## Xử lý lỗi thường gặp
- "Ping DB error" hoặc "Open DB error": kiểm tra DSN, PostgreSQL đang chạy, cổng/username/password/sslmode.
- Port 8080 đang bị chiếm dụng: chỉnh lại cổng trong `main.go` (dòng `r.Run(":8080")`).

## Lời khuyên bảo mật
- Không commit thông tin đăng nhập (username/password) vào git.
- Sử dụng biến môi trường, file .env (và thêm `.env` vào `.gitignore`) hoặc hệ thống quản lý bí mật khi deploy.

## Thông tin thêm
- Go version yêu cầu: 1.22 (theo `go.mod`).

Nếu bạn muốn, tôi có thể:
- Đưa cấu hình DB sang dùng biến môi trường và cập nhật `config/database.go` giúp.
- Thêm file `.env.example` và hướng dẫn `direnv`/`dotenv`.

---
Cần mình cập nhật `config/database.go` để dùng biến môi trường luôn không? Tôi có thể làm và chạy nhanh để kiểm tra.
