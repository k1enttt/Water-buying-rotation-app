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

---

## Hai thang màu

Mỗi màu trải thành 10 sắc độ, `0` nhạt nhất tới `9` đậm nhất.

**petrol** — mã đã chốt nằm ở sắc độ **9**

| 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | **9** |
|---|---|---|---|---|---|---|---|---|---|
| `#f3f6f6` | `#d7e5e6` | `#b6d8da` | `#92cfd3` | `#68cad0` | `#3bc8d1` | `#20b6bf` | `#119aa2` | `#067980` | **`#00555a`** |

**amber** — mã đã chốt nằm ở sắc độ **4**

| 0 | 1 | 2 | 3 | **4** | 5 | 6 | 7 | 8 | 9 |
|---|---|---|---|---|---|---|---|---|---|
| `#fbf7ee` | `#f7eaca` | `#f6dda3` | `#f9d379` | **`#ffc94b`** | `#ffbd24` | `#fbb000` | `#d49400` | `#ac7800` | `#855d00` |

---

## Sắc độ dùng cho từng chỗ

| Chỗ | Nền sáng | Nền tối | Màu mực |
|---|---|---|---|
| Nút chính, tab đang chọn, thanh tiến độ, avatar | petrol `9` `#00555a` | petrol `8` `#067980` | trắng |
| Badge `tới lượt` · nhãn `★ trưởng phòng` | amber `4` `#ffc94b` | amber `4` `#ffc94b` | đen |
| Viền thẻ người tới lượt | amber `9` `#855d00` | amber `4` `#ffc94b` | — |
| Rời phòng · xoá · bản ghi bị phản đối · lỗi lưu | đỏ Mantine | đỏ Mantine | trắng |

Ba chỗ khiến sắc độ phải đổi theo nền:

- **Amber luôn đi với mực đen.** Chữ trắng trên `#ffc94b` chỉ đạt `1.5:1`; chữ đen đạt `11.4:1`.
- **Petrol nhạt đi ở nền tối.** `#00555a` trên nền `#242424` chỉ đạt `1.8:1`; sắc độ `8` đạt `3.0:1`.
- **Viền amber đậm lên ở nền sáng.** Nền của đường viền là màu trắng của thẻ, nên `#ffc94b` chỉ đạt `1.5:1`; sắc độ `9` đạt `5.9:1`.
