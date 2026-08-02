# Tới Lượt

App quản lý lượt mua nước cho nhóm ở chung. Trả lời hai câu hỏi: **đến lượt ai** và **bình còn hay hết**.

Thay vì giữ một con trỏ "đang chỉ vào ai", app duy trì một sổ cái lượt chỉ ghi thêm. Mỗi lần mua sinh hai loại bút toán — người mua được cộng, những người đang uống bị trừ phần của mình — nên mua hộ, vắng mặt, thành viên mới hay ghi nhầm đều tự cân bằng lại mà không ai phải chỉnh tay.

## Tech stack

Mantine 9 (React + TypeScript) · PocketBase v0.39 chạy dạng Go framework · Bun

Frontend build đổ vào `backend/pb_public`, nên bản phát hành là **một binary duy nhất** phục vụ cả API lẫn web app.

## Khởi động

Cần Go ≥ 1.25 và Bun ≥ 1.3. Đăng nhập Google là cửa duy nhất vào app, nên phải có `backend/.env` với `GOOGLE_CLIENT_ID` / `GOOGLE_CLIENT_SECRET` trước — cách lấy khoá xem [`DEVELOPMENT.md`](DEVELOPMENT.md#cấu-hình-đăng-nhập-google).

Hai tiến trình, hai cửa sổ terminal:

```sh
# 1. Backend — cổng 8090, migration tự chạy lúc khởi động
cd backend && set -a && . ./.env && set +a && go run . serve

# 2. Frontend — cổng 5173, proxy /api sang 8090
cd frontend && bun install && bun dev
```

Mở http://localhost:5173.

## Trạng thái

Đã có: schema, thuật toán sổ cái kèm test, khung ứng dụng Mantine.

Chưa có: hook backend sinh bút toán từ `purchases`, custom route `next`/`recalc`/`claim`, cron, màn hình thật, PWA, thông báo đẩy. Lộ trình ở §15 của đặc tả.

## Tài liệu

- [`DEVELOPMENT.md`](DEVELOPMENT.md) — dựng môi trường, chạy dev, build, test, quy ước đóng góp
- [`docs/spec.md`](docs/spec.md) — đặc tả đầy đủ
