# Phát triển

Hướng dẫn dựng môi trường và đóng góp cho **Tới Lượt**. Phần giới thiệu sản phẩm ở [`README.md`](README.md), đặc tả đầy đủ ở [`docs/spec.md`](docs/spec.md).

## Yêu cầu

| | Phiên bản | Cài |
|---|---|---|
| Go | ≥ 1.25 | tarball từ [go.dev/dl](https://go.dev/dl/), giải nén vào `~/.local/go` |
| Bun | ≥ 1.3 | `curl -fsSL https://bun.sh/install \| bash` |

Cả hai cài vào thư mục người dùng, không cần `sudo`. Nhớ thêm `~/.local/go/bin` và `~/.bun/bin` vào `PATH`.

## Cấu hình đăng nhập Google

Đăng nhập là cửa duy nhất vào app nên thiếu bước này là không ai vào được.

**1. Tạo OAuth client**

Vào [Google Cloud Console](https://console.cloud.google.com) → **Credentials** → **Create credentials** → **OAuth client ID** → loại **Web application**.

**2. Thêm đúng năm Authorized redirect URI**

```
http://localhost:5173/api/oauth2-redirect
http://127.0.0.1:5173/api/oauth2-redirect
http://localhost:8090/api/oauth2-redirect
http://127.0.0.1:8090/api/oauth2-redirect
https://<tên-miền-thật>/api/oauth2-redirect
```

- Cổng **5173** cho lúc dev qua vite, **8090** cho lúc chạy binary đã build. SDK dựng redirect URI từ `window.location.origin` (xem `frontend/src/pocketbase.ts`) — tức là origin trên thanh địa chỉ, không phải cổng của PocketBase.
- Phải có cả `localhost` lẫn `127.0.0.1`: Google so khớp chuỗi tuyệt đối, hai cái đó là hai thứ khác nhau.
- Thiếu hay thừa dấu `/` cuối cũng trượt. Sai một ký tự thì Google trả `redirect_uri_mismatch` ngay ở màn đăng nhập.

**3. Đặt khoá vào `backend/.env`**

File này đã gitignore, không bao giờ vào git.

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

| Cổng | Ai nghe | Để làm gì |
|---|---|---|
| 5173 | vite dev server | Nơi mở app lúc dev: HMR, phục vụ mã frontend chưa build. Mọi `/api` và `/_` được proxy sang 8090 nên trình duyệt chỉ thấy một origin duy nhất. |
| 8090 | PocketBase | API, realtime, trang quản trị `/_/`. Ở bản phát hành nó phục vụ luôn frontend đã build trong `pb_public`, lúc đó 5173 không tồn tại. |

Cả hai là cổng mặc định của vite và PocketBase, không cấu hình ở đâu trong repo. Đổi cổng backend bằng `go run . serve --http=127.0.0.1:<cổng>` thì nhớ sửa `server.proxy` trong `frontend/vite.config.ts` cho khớp.

## Build bản phát hành

```sh
cd frontend && bun run build     # đổ vào ../backend/pb_public
cd ../backend && go build -o toiluot .
./toiluot serve
```

Bản phát hành nghe ở cổng 8090, phục vụ cả API lẫn web app từ một binary.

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

## Quy ước

Sửa logic lượt thì sửa trong `backend/internal/ledger` và bổ sung test ở đó, đừng nhét vào hook.

Client **không bao giờ** ghi trực tiếp vào `turn_ledger` — API rule create/update/delete để trống, mọi bút toán do hook backend sinh ra. Đó là thứ giữ cho bất biến tổng = 0 luôn đúng.

Đặt tên: **mã tiếng Anh, chữ tiếng Việt** — tên hàm/biến/type/collection/route/file tiếng Anh; comment, chuỗi UI, commit message, docs tiếng Việt. Chi tiết ở [`.claude/rules/naming-conventions.md`](.claude/rules/naming-conventions.md).
