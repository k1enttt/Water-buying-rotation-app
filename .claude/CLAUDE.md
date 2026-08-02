# Tới Lượt

App quản lý lượt mua nước cho nhóm ở chung. Đặc tả sản phẩm: `docs/spec.md` — đọc §4 trước khi động vào bất cứ thứ gì liên quan tới sổ cái.

Toàn bộ thuật toán chia lượt nằm trong `backend/internal/ledger`, thuần Go và không chạm database. Sửa logic lượt thì sửa ở đó và bổ sung test, đừng nhét vào hook.

Client không bao giờ được ghi trực tiếp vào `turn_ledger`. API rule create/update/delete của collection đó để trống — mọi bút toán do hook backend sinh ra. Đây là thứ giữ cho bất biến "tổng sổ cái mỗi phòng = 0" luôn đúng.

## Rules (`.claude/rules/`)

- `naming-conventions.md` — mã tiếng Anh, chữ tiếng Việt: tên hàm/biến/type/component/collection/route/file phải tiếng Anh; comment, chuỗi UI, commit message, docs thì tiếng Việt
- `comments.md` — mã nói làm gì, comment nói vì sao. Không mô tả thiết kế giao diện, không kể lại thay đổi, không chép lại điều mã đã nói. Ngược lại phải ghi mục đích vô hình của một khai báo, và điều kiện đo được của một con số
