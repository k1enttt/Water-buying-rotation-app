# Bộ màu — Tới Lượt

**Chốt ngày:** 02/08/2026

App chỉ chạy ở **nền sáng** — không có chế độ tối. App cũng chỉ tự khai **một**
màu; các màu mang nghĩa khác giữ nguyên bảng mặc định của Mantine.

---

## Bốn vai màu

| Vai | Màu | Dùng khi |
|---|---|---|
| **brand** | `#1e45fc` — tự khai | Bấm được / đang ở đây / tới lượt |
| **danger** | `red` của Mantine | Cẩn thận, khó lùi |
| **warning** | `yellow` của Mantine | Có gì đó cần để ý |
| **neutral** | `gray` của Mantine | Chữ, nền, viền, trạng thái nghỉ |

Brand là màu duy nhất hút mắt. Không có màu nhấn thứ hai — thứ tự quan trọng thể
hiện bằng cách vẽ, không bằng màu.

**Ba mức nút, không có mức thứ tư:**

| Mức | Vẽ thế nào | Dùng cho |
|---|---|---|
| **chính** | tô đặc brand, chữ trắng | Việc chính của màn. Mỗi màn một cái |
| **phụ** | nền trong suốt, viền và chữ brand | Mọi nút chữ còn lại: lối đi thứ hai, huỷ, đóng, để sau |

Nút **có chữ** chỉ có đúng hai mức trên. Không có mức thứ ba kiểu "chỉ có chữ,
không viền" — thiếu viền thì không còn tín hiệu nào nói nó bấm được.

Nút **chỉ có icon** (`ActionIcon`: chuông hộp thư, mũi tên đổi thứ tự, dấu ba
chấm, nút quay lại) thì ngược lại — không đóng khung, vì viền quanh từng icon
nhỏ làm màn hình đầy hộp. Icon lấy màu `brand` `9` `#021883`, gần như đen, và
đó là đúng: icon công cụ là đồ dùng trung tính, không phải chỗ khoe thương hiệu.

---

## Thang màu brand

Mã đã chốt nằm ở sắc độ **6**, đúng chỗ Mantine mặc định tô.

| 0 | 1 | 2 | 3 | 4 | 5 | **6** | 7 | 8 | 9 |
|---|---|---|---|---|---|---|---|---|---|
| `#eff1fb` | `#d1d7f6` | `#b1bdf3` | `#90a1f2` | `#6c84f3` | `#4665f7` | **`#1e45fc`** | `#032be5` | `#0222b4` | `#021883` |

---

## Sắc độ dùng cho từng chỗ

| Chỗ | Màu | Mực |
|---|---|---|
| Nút chính · tab đang chọn · thanh tiến độ | brand `6` `#1e45fc` | trắng |
| Badge `tới lượt` · nhãn `★ trưởng phòng` | brand `6` `#1e45fc` | trắng |
| Viền thẻ người tới lượt | brand `6` `#1e45fc` | — |
| Nút phụ — viền và chữ, nền trong suốt | brand `6` `#1e45fc` | — |
| Nền thẻ "bạn" · hộp thư chưa đọc | brand `1` `#d1d7f6` | — |
| Dải nhắc · badge `chờ xác nhận` · thẻ chờ xác nhận | vàng Mantine | — |
| Rời phòng · xoá · bản ghi bị phản đối · lỗi lưu | đỏ Mantine | trắng |
| Màu thanh trình duyệt · icon PWA | `#1e45fc` | — |
| Avatar | Mantine tự sinh từ tên (`color="initials"`) | — |

Avatar cố ý nằm ngoài bảng màu: màu ở đó dùng để **phân biệt người**, không phải
để thể hiện thương hiệu. Ở `Avatar.Group` trên Trang chủ, nơi các avatar chồng
lên nhau và không có tên đi kèm, màu là thứ duy nhất tách được người này với
người kia.

Chữ trắng trên `#1e45fc` đạt `6.3:1`, và chính `#1e45fc` nổi `6.3:1` trên nền
trắng — nên brand dùng được cho cả nền tô đặc lẫn chữ và đường viền mảnh.
