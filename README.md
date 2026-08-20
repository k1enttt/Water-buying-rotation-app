<div align="center">
  <img src="frontend/public/icon.svg" width="72" alt="">
  <h1>Tới Lượt</h1>
  <p><em>Hết cãi nhau chuyện mua nước</em></p>
  <p>
    <img src="https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white" alt="Go 1.25">
    <img src="https://img.shields.io/badge/PocketBase-0.39-B8DBE4?logo=pocketbase&logoColor=black" alt="PocketBase 0.39">
    <img src="https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black" alt="React 19">
    <img src="https://img.shields.io/badge/PWA-5A0FC8?logo=pwa&logoColor=white" alt="PWA">
    <img src="https://img.shields.io/badge/License-MIT-green" alt="License: MIT">
  </p>
</div>

App quản lý lượt mua nước cho nhóm ở chung. Trả lời hai câu hỏi: **đến lượt ai** và **bình còn hay hết**.

Thay vì giữ một con trỏ "đang chỉ vào ai", app duy trì một sổ cái lượt chỉ ghi thêm. Mỗi lần mua sinh hai loại bút toán — người mua được cộng, những người đang uống bị trừ phần của mình — nên mua hộ, vắng mặt, thành viên mới hay ghi nhầm đều tự cân bằng lại mà không ai phải chỉnh tay.

## Tech stack

| | Dùng gì | Ghi chú |
|---|---|---|
| Frontend | React + TypeScript, Mantine 9 | build bằng Vite, đổ vào `backend/pb_public` |
| Backend | PocketBase v0.39 chạy dạng Go framework | API, realtime, hook, cron trong cùng một tiến trình |
| Dữ liệu | SQLite (của PocketBase) | schema khai báo bằng code trong `backend/migrations` |
| Đăng nhập | Google OAuth2 qua auth sẵn có của PocketBase | token JWT trong `authStore`, không mật khẩu |
| Phân quyền | API rule của từng collection | không middleware tự viết |
| Công cụ | Bun | |

Bản phát hành là **một binary duy nhất** phục vụ cả API lẫn web app.

## Khởi động

Cần có trước:

- Go ≥ 1.25
- Bun ≥ 1.3
- File `backend/.env` chứa `GOOGLE_CLIENT_ID` và `GOOGLE_CLIENT_SECRET` — đăng nhập Google là cửa duy nhất vào app, thiếu là không ai vào được. Cách lấy khoá: [`DEVELOPMENT.md`](DEVELOPMENT.md#cấu-hình-đăng-nhập-google).

Hai tiến trình, hai cửa sổ terminal:

```sh
# 1. Backend — cổng 8090, migration tự chạy lúc khởi động
cd backend && set -a && . ./.env && set +a && go run . serve

# 2. Frontend — cổng 5173, proxy /api sang 8090
cd frontend && bun install && bun dev
```

Mở http://localhost:5173.

## Trạng thái

Đã có — đủ cho một phòng thật dùng:

- Đăng nhập Google, tạo phòng, mã mời, thành viên ảo và "Nhận là tôi"
- Sổ cái lượt, thuật toán bù trừ, hàng chờ dự đoán, màn "Vì sao đến lượt X?"
- Trang chủ, ghi nhận mua, lịch sử, thành viên, cài đặt
- Hủy bản ghi ghi nhầm, xác nhận / phản đối ghi hộ, rời phòng
- Hộp thư trong app và Web Push, kèm giờ yên lặng và công tắc từng loại
- PWA cài được, đọc offline; một tài khoản giữ nhiều phòng

Chưa nối:

- Kéo thả sắp thứ tự vòng (hiện là hai nút ↑↓)
- Thông báo `turn_assigned` và `overdue`
- Điều chỉnh lượt thủ công cho admin
- Bắt đầu kỳ mới, xuất CSV, xóa phòng

Lộ trình đầy đủ ở §15 của đặc tả.

## Tài liệu

- [`DEVELOPMENT.md`](DEVELOPMENT.md) — dựng môi trường, chạy dev, build, test, quy ước đóng góp
- [`docs/spec.md`](docs/spec.md) — đặc tả đầy đủ

## Tác giả

k1enttt — [kientathuc@gmail.com](mailto:kientathuc@gmail.com)

## Giấy phép

[MIT](LICENSE)
