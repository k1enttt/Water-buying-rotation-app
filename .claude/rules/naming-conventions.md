---
scope: toàn dự án
status: active
last-reviewed: 2026-08-01
paths:
  - "backend/**/*.go"
  - "frontend/**/*.ts"
  - "frontend/**/*.tsx"
---

# Quy tắc đặt tên — mã tiếng Anh, chữ tiếng Việt

Ranh giới: **thứ máy đọc thì tiếng Anh, thứ người đọc thì tiếng Việt.**

## Bắt buộc tiếng Anh

| Loại | Ví dụ đúng | Ví dụ sai |
|---|---|---|
| Hàm, method | `nextBuyer`, `postPurchase` | `nguoiTiepTheo` |
| Biến, hằng, tham số | `drinkers`, `roomCode` | `nguoiUong` |
| Type, struct, class, interface | `Member`, `LedgerEntry` | `ThanhVien` |
| Field của struct / component prop | `rotationOrder` | `thuTuVong` |
| React component | `HomePage`, `MemberList` | `TrangChu` |
| Collection và field PocketBase | `memberships.display_name` | `thanh_vien.ten` |
| Giá trị select / enum | `active`, `unavailable` | `dang_o`, `vang_mat` |
| ID bản ghi | do PocketBase sinh, hoặc slug tiếng Anh | `phong-305` |
| Đường dẫn route | `/members`, `/history` | `/thanh-vien` |
| Tên file, tên thư mục | `ledger_test.go` | `so_cai_test.go` |
| Tên hàm test | `TestNoEligibleBuyer` | `TestKhongAiDuDieuKienMua` |
| Tên nhánh git | `feat/purchase-hook` | `feat/hook-mua-hang` |

## Bắt buộc / được phép tiếng Việt

| Loại | Ghi chú |
|---|---|
| Comment trong mã | Kể cả doc comment của package và hàm |
| Chuỗi hiển thị cho người dùng | Nhãn nút, tiêu đề, thông báo lỗi trên UI |
| Thông báo lỗi trong test | `t.Errorf("balance(%s) = %s, muốn %s", ...)` |
| Commit message, PR title, PR body | Xem quy tắc git riêng |
| Tài liệu trong `docs/`, `README.md` | |

## Ngoại lệ có chủ đích

**Dữ liệu mẫu trong test được dùng tên tiếng Việt.** `newRoom(t, "an", "binh", "cuong")` giữ đúng tên trong bảng đối chiếu §4.4 của đặc tả và trong `docs/sim_rotation.py`. Đây là *dữ liệu*, không phải định danh — đổi sang `alice/bob/carol` thì mất luôn khả năng soi chéo ba tài liệu với nhau.

Ngoại lệ này chỉ áp dụng cho giá trị chuỗi làm dữ liệu mẫu, không áp dụng cho tên hàm test chứa chúng.

## Trường hợp lẫn lộn

Một dòng vừa có mã vừa có chữ thì mỗi phần theo quy tắc của nó:

```tsx
// Nhãn hiển thị tiếng Việt, mọi thứ còn lại tiếng Anh.
const NAV = [
  { to: '/members', label: 'Thành viên', icon: IconUsers },
]
```

```go
// Nghĩa vụ chia cho những người đang uống nước tại thời điểm mua.
drinkers := activeOf(members)
```

Tên biến `drinkers` tiếng Anh, comment giải thích tiếng Việt. Không viết `nguoiUong` chỉ vì comment bên trên là tiếng Việt.
