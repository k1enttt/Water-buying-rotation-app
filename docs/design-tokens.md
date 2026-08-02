# Bộ màu — Tới Lượt

**Chốt ngày:** 02/08/2026

---

## Ba vai màu

| Vai | Màu | Dùng khi |
|---|---|---|
| **primary** | `petrol` `#00555a` | Bấm được / đang ở đây |
| **accent** | `amber` `#ffc94b` | Chú ý chỗ này |
| **danger** | `red` của Mantine | Cẩn thận, khó lùi |

Amber chỉ dùng cho nhãn và dấu nhấn. Nút bấm luôn là petrol hoặc đỏ.

App không dùng màu vàng nào khác ngoài amber — cả nhắc nhở lẫn trạng thái chờ
đều là amber. Hai nhóm phân biệt bằng **độ đặc**, không bằng màu:

- **Tô đặc** = việc của bạn ngay bây giờ — `tới lượt`, `★ trưởng phòng`.
- **Nhạt hoặc chỉ có viền** = thông tin nền — dải nhắc, `chờ xác nhận`.

---

## Hai thang màu

Mỗi màu trải thành 10 sắc độ, `0` nhạt nhất tới `9` đậm nhất.

**petrol** — mã đã chốt nằm ở sắc độ **9**

| 0 | 1 | 2 | 3 | 4 | 5 | **6** | 7 | 8 | **9** |
|---|---|---|---|---|---|---|---|---|---|
| `#ebfdfe` | `#c1f9fc` | `#96f5fb` | `#6cf1f9` | `#41edf7` | `#16e9f5` | **`#09cbd6`** | `#07a3ac` | `#057a81` | **`#00555a`** |

**amber** — mã đã chốt nằm ở sắc độ **4**

| 0 | 1 | 2 | 3 | **4** | 5 | 6 | 7 | 8 | 9 |
|---|---|---|---|---|---|---|---|---|---|
| `#fbf7ee` | `#f7eaca` | `#f6dda3` | `#f9d379` | **`#ffc94b`** | `#ffbd24` | `#fbb000` | `#d49400` | `#ac7800` | `#855d00` |

---

## Sắc độ dùng cho từng chỗ

| Chỗ | Nền sáng | Nền tối | Màu mực |
|---|---|---|---|
| Nút chính, tab đang chọn, thanh tiến độ, avatar | petrol `9` `#00555a` | petrol `6` `#09cbd6` | trắng ở nền sáng, **đen** ở nền tối |
| Badge `tới lượt` · nhãn `★ trưởng phòng` | amber `4` `#ffc94b` | amber `4` `#ffc94b` | đen |
| Nền thẻ người tới lượt | amber `1` `#f7eaca` | amber `9` tối lại | — |
| Dải nhắc · badge `chờ xác nhận` · thẻ chờ xác nhận | nền amber `1`, chữ amber `9` | nền amber `9` tối lại, chữ amber `0` | — |
| Rời phòng · xoá · bản ghi bị phản đối · lỗi lưu | đỏ Mantine | đỏ Mantine | trắng |

Ba chỗ khiến sắc độ phải đổi theo nền:

- **Amber luôn đi với mực đen.** Chữ trắng trên `#ffc94b` chỉ đạt `1.5:1`; chữ đen đạt `11.4:1`.
- **Petrol sáng hẳn lên ở nền tối, và đảo cả màu mực.** `#00555a` trên nền `#242424` chỉ đạt `1.8:1`; sắc độ `6` đạt `7.8:1`, nhưng nó sáng nên phải đổi sang mực đen (`10.5:1`).
- **Amber không bao giờ làm viền mảnh hay chữ trên nền trắng.** Ở đó `#ffc94b` chỉ đạt `1.5:1`, mà kéo nó sẫm lại cho đủ tương phản thì ra màu nâu — đặt cạnh badge vàng kim sẽ đọc ra hai màu khác nhau. Cần nhấn mạnh thì tô nền pha loãng, đừng kẻ viền.
