# Tới Lượt

App quản lý lượt mua nước cho nhóm ở chung. Trả lời hai câu hỏi: **đến lượt ai** và **bình còn hay hết**.

Thay vì giữ một con trỏ "đang chỉ vào ai", app duy trì một sổ cái lượt chỉ ghi thêm. Mỗi lần mua sinh hai loại bút toán — người mua được cộng, những người đang uống bị trừ phần của mình — nên mua hộ, vắng mặt, thành viên mới hay ghi nhầm đều tự cân bằng lại mà không ai phải chỉnh tay.

Đặc tả đầy đủ: [`docs/dactaappnuoc.md`](docs/dactaappnuoc.md).

## Tech stack

Mantine 9 (React + TypeScript) · PocketBase v0.39 chạy dạng Go framework · Bun

Frontend build đổ vào `backend/pb_public`, nên bản phát hành là **một binary duy nhất** phục vụ cả API lẫn web app.

## Yêu cầu

| | Phiên bản | Cài |
|---|---|---|
| Go | ≥ 1.25 | tarball từ [go.dev/dl](https://go.dev/dl/), giải nén vào `~/.local/go` |
| Bun | ≥ 1.3 | `curl -fsSL https://bun.sh/install \| bash` |

Cả hai cài vào thư mục người dùng, không cần `sudo`. Nhớ thêm `~/.local/go/bin` và `~/.bun/bin` vào `PATH`.

## Cấu hình đăng nhập Google

Đăng nhập là cửa duy nhất vào app nên thiếu bước này là không ai vào được. Tạo OAuth client ở [Google Cloud Console](https://console.cloud.google.com) → Credentials → OAuth client ID → Web application, rồi thêm **đúng** hai redirect URI:

```
http://127.0.0.1:8090/api/oauth2-redirect
https://<tên-miền-thật>/api/oauth2-redirect
```

Google so khớp chuỗi tuyệt đối: `localhost` và `127.0.0.1` là hai thứ khác nhau, thiếu hay thừa dấu `/` cuối cũng trượt. Sai một ký tự thì Google trả `redirect_uri_mismatch` ngay ở màn đăng nhập.

Đặt khoá vào `backend/.env` (đã gitignore, không bao giờ vào git):

```sh
GOOGLE_CLIENT_ID=...
GOOGLE_CLIENT_SECRET=...
```

Backend đọc hai biến này lúc khởi động và ghi provider vào collection `users`. Xoay khoá chỉ cần sửa file rồi khởi động lại, không cần migration.

## Chạy lúc phát triển

Hai tiến trình, hai cửa sổ terminal:

```sh
# 1. Backend — migration tự chạy lúc khởi động
cd backend && set -a && . ./.env && set +a && go run . serve

# 2. Frontend — vite proxy /api sang cổng 8090
cd frontend && bun install && bun dev
```

Mở http://localhost:5173. Trang quản trị PocketBase ở http://localhost:8090/_/ (lần đầu sẽ hỏi tạo tài khoản superuser).

## Build bản phát hành

```sh
cd frontend && bun run build     # đổ vào ../backend/pb_public
cd ../backend && go build -o toiluot .
./toiluot serve
```

## Kiểm thử

```sh
cd backend && go test ./...
```

`internal/ledger` giữ toàn bộ thuật toán chia lượt và không chạm database, nên bộ test chạy trong một phần giây mà không cần dựng server. Chín kịch bản trong đó đối chiếu với bản mô phỏng Python gốc ở [`docs/sim_rotation.py`](docs/sim_rotation.py); mỗi bước kiểm tra bất biến của hệ thống: **tổng sổ cái của một phòng luôn bằng 0**.

## Bố cục

```
backend/
  main.go              PocketBase + phục vụ pb_public
  internal/ledger/     thuật toán xoay vòng + bù trừ (thuần Go, không chạm DB)
  migrations/          schema 8 collection dưới dạng code
frontend/              Vite + React + Mantine
docs/                  đặc tả và bản mô phỏng
```

Client **không bao giờ** ghi trực tiếp vào `turn_ledger` — API rule create/update/delete để trống, mọi bút toán do hook backend sinh ra. Đó là thứ giữ cho bất biến tổng = 0 luôn đúng.

## Trạng thái

Đã có: schema, thuật toán sổ cái kèm test, khung ứng dụng Mantine.

Chưa có: hook backend sinh bút toán từ `purchases`, custom route `next`/`recalc`/`claim`, cron, màn hình thật, PWA, thông báo đẩy. Lộ trình ở §15 của đặc tả.
