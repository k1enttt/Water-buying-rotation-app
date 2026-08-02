# Đặc tả — Màn hình cho thành viên thường & bộ màu chủ đạo

**Ngày:** 02/08/2026
**Mockup nguồn:** `docs/sprint-1/mockup-rev7.html` (bản chép của Rev 7)
**Đặc tả sống:** [`docs/spec.md`](../../spec.md)

Hai phần dưới đây độc lập về nghiệp vụ nhưng gặp nhau ở một chỗ: nhãn
`★ trưởng phòng` và badge `tới lượt` đều dùng màu accent mới. Làm phần B trước
thì phần A có sẵn token để dùng.

---

## 0. Phạm vi

**Trong phạm vi**

| # | Việc |
|---|---|
| A1 | Chép mockup Rev 7 vào `docs/sprint-1/mockup-rev7.html` |
| A2 | Siết quyền ghi `memberships` — chặn thành viên tự phong trưởng phòng |
| A3 | Route chuyển quyền trưởng phòng |
| A4 | Màn Thành viên: nhãn `★ trưởng phòng`, ẩn nút đổi thứ tự với thành viên thường |
| A5 | Màn Cài đặt: dòng "Trưởng phòng", lời nhắn "nhắn ai" cho thành viên thường |
| B | Bộ màu trong `theme.ts` — đã xong, xem Phần B |

**Ngoài phạm vi** — cố ý bỏ, không phải quên

| Bỏ | Vì sao |
|---|---|
| Xuất CSV | Backend chưa có gì phía sau. Vẽ nút không chạy còn tệ hơn không vẽ |
| Thông báo cho trưởng phòng mới | Thêm một `notification_type` chỉ để báo một sự kiện hiếm. Người chuyển quyền đằng nào cũng đang nói chuyện trực tiếp với người nhận |
| Bắt đầu kỳ mới, Tạm dừng phòng, Xoá phòng | Mockup ghi rõ là **ẩn hẳn** với thành viên thường; với trưởng phòng thì backend cũng chưa có |
| Bỏ mục "Báo khi tới lượt tôi" | Mục đó chưa từng được vẽ (`SettingsPage.tsx:36`) — không có gì để bỏ |

---

# Phần A — Phân vai trưởng phòng / thành viên

## A.1 Ba vấn đề đang có

**Không chỗ nào trong app trả lời "ai là trưởng phòng".** Thành viên bị chặn ở
Cài đặt đọc được `Chỉ admin của phòng mới đổi được những mục này`
(`SettingsPage.tsx:165`) rồi dừng ở đó — không biết phải nhắn ai. Đây là một ngõ
cụt, và là lý do chính mockup Rev 7 tồn tại.

**Màn Thành viên chưa phân vai gì cả.** `MembersPage.tsx:76-103` vẽ hai nút mũi
tên đổi thứ tự vòng cho **mọi người**. Thành viên thường bấm vào thì hoặc đổi
được thật (xem vấn đề thứ ba), hoặc nhận lỗi im lặng.

**Thành viên thường tự phong mình làm trưởng phòng được.**
`applyRoomRules(memberships)` (`migrations/1785542400_init_schema.go:93`) đặt
`UpdateRule = roomMemberRule`, tức *bất kỳ thành viên nào của phòng* cũng
`PATCH` được *bất kỳ bản ghi membership nào* của phòng đó — kể cả đặt
`role: "admin"` cho chính mình, đổi `display_name` của người khác, hay ghi đè
`purchase_count`. Ẩn nút trên giao diện không vá được lỗ này; phải sửa ở rule.

## A.2 Vai trưởng phòng đang được lưu ở ba chỗ

| Nơi lưu | Kiểu | Ai đọc |
|---|---|---|
| `memberships.role` | `'admin' \| 'member'` | Frontend (`SettingsPage.tsx:68`, `HomePage.tsx:61`), `notifications.go:204`, `purchase.go:89` |
| `rooms.admin_users` | quan hệ nhiều | `roomWriteRule` — quyết định ai `PATCH` được `rooms` |
| `rooms.owner` | quan hệ một | `rooms.DeleteRule`, và `SettingsPage.tsx:68` |

Ba chỗ này phải đi cùng nhau. `leave.go:60,89,93` đã giữ đồng bộ hai chỗ đầu khi
có người rời phòng; **nó không đụng tới `owner`**.

**Quyết định:** route chuyển quyền ghi cả ba. Nếu để `owner` đứng yên thì người
vừa giao quyền vẫn thoả `room.owner === user?.id` ở `SettingsPage.tsx:68` và vẫn
sửa được luật chơi — chuyển quyền trở thành giả.

**Quyết định:** sau khi chuyển, phòng có **đúng một** trưởng phòng. Route hạ toàn
bộ admin hiện tại xuống `member` rồi nâng đúng người được chọn. Schema cho phép
nhiều admin (`admin_users` MaxSelect 20) nhưng mockup vẽ dòng "Trưởng phòng" số
ít, và nhiều trưởng phòng thì lại không trả lời được câu "nhắn ai".

> `ponytail:` một trưởng phòng mỗi phòng. Cần nhiều admin thì đổi route thành
> thêm/bớt thay vì thay thế, và dòng "Trưởng phòng" thành danh sách.

## A.3 Siết quyền ghi `memberships`

Migration mới `backend/migrations/1785672000_lock_membership_writes.go`:

```
roomAdminRule = `@request.auth.id != "" &&
                 (room.owner.id = @request.auth.id ||
                  room.admin_users.id ?= @request.auth.id)`
```

Chỉ đổi `memberships.UpdateRule` sang rule này. `ListRule`/`ViewRule`/`CreateRule`
giữ nguyên `roomMemberRule` — mọi thành viên vẫn phải đọc được danh sách phòng,
và `claimMembership` vẫn cần tạo.

**Cái này làm hỏng gì:** đúng một chỗ, và đúng theo ý muốn. `useSwapRotation`
(`queries.ts:267-279`) ghi thẳng `rotation_order` từ client, dựa vào chính rule
đang mở — comment ở `queries.ts:271` nói rõ điều đó. Sau khi siết, chỉ trưởng
phòng đổi được thứ tự vòng, khớp với mockup ("thành viên thường không kéo đổi
thứ tự được"). Không cần viết route mới.

**Cái này không làm hỏng gì khác:** toàn bộ code client chỉ ghi vào `memberships`
ở đúng hai dòng `queries.ts:274-275`. Các bút toán cache (`purchase_count`,
`balance_units`, `last_purchased_at`) do hook Go ghi bằng `app.Save`, không đi
qua API rule.

**Hệ quả cho tương lai:** §5.2 E8 (thành viên tự bật "đang vắng") sẽ không dùng
được đường ghi thẳng nữa. Hiện chưa có giao diện nào cho E8 — `MembersPage.tsx:71`
mới chỉ *hiện* trạng thái. Khi làm E8 thì thêm route riêng.

> `ponytail:` siết bằng rule chứ không bằng hook guard theo kiểu
> `purchase.go:guardStatusChange`. Rule là một dòng và chặn cả lớp vấn đề
> (`role`, `display_name`, `status`, cache) thay vì từng trường. Cần cho thành
> viên sửa đúng một trường của chính mình thì lúc đó mới cần hook.

## A.4 Route chuyển quyền

`POST /api/rooms/{id}/transfer` — đăng ký trong `rooms.go` cạnh
`/rooms/{id}/leave`. Code mới nằm ở `backend/internal/api/transfer.go`.

**Request** `{ "membershipId": "..." }`
**Response** `200 {"ok": true}`

**Điều kiện vào** — kiểm theo thứ tự này:

| Kiểm | Không đạt |
|---|---|
| Người gọi là admin của phòng `id` | `403` `Chỉ trưởng phòng mới chuyển quyền được` |
| `membershipId` thuộc đúng phòng đó | `400` `Không tìm thấy thành viên này` |
| `status != "left"` | `400` `Người này đã rời phòng` |
| `user != ""` (không phải thành viên ảo) | `400` `Người này chưa nhận tài khoản, chưa giữ quyền được` |
| Không phải chính mình | `400` `Bạn đang là trưởng phòng rồi` |

**Thân, trong một `RunInTransaction`** theo đúng khuôn `leave.go:24`:

1. Mọi membership của phòng đang có `role == "admin"` → `role = "member"`.
2. Membership đích → `role = "admin"`.
3. `rooms.admin_users = [membership đích.user]`.
4. `rooms.owner = membership đích.user`.

Nguyên tử là bắt buộc: đứt giữa bước 1 và 2 thì phòng không còn trưởng phòng nào,
và không ai sửa được `rooms` nữa để tự cứu.

## A.5 Màn Thành viên (mockup 11)

**Nguồn dữ liệu cho ★:** `Standing` (`pocketbase.ts:113`) không có `role`, nhưng
`useMemberships(roomId)` đã trả về đủ bản ghi `Membership` kèm `role` và đang
được `SettingsPage` dùng. `MembersPage` gọi thêm hook đó rồi tra theo
`membershipId`. React Query dùng chung cache nên không phát sinh request.

> Không đụng vào struct standings phía Go và bộ test của nó. Dữ liệu đã có sẵn ở
> client, thêm một `useMemberships` rẻ hơn hẳn một trường mới xuyên backend.

**Đổi ở `MembersPage.tsx`:**

- Thẻ của người có `role === 'admin'` thêm `<Badge variant="light">★ trưởng
  phòng</Badge>`, đặt cạnh badge `tới lượt` hiện có. **Làm khác đặc tả gốc:** bản
  đầu ghi màu `amber`, nhưng bảng màu chốt lại là đơn sắc nên không còn màu đó.
  Dùng `variant="light"` để phân biệt bằng độ đặc — tô đặc nghĩa là "việc của bạn
  ngay bây giờ", nhãn này là thông tin nền.
- Hai `ActionIcon` mũi tên (`MembersPage.tsx:76-103`) chỉ hiện khi người đang
  đăng nhập là admin. Thành viên thường không thấy — **ẩn hẳn chứ không
  `disabled`**: nút xám vẫn nói "bạn có thể làm được, chỉ là chưa", sai thông điệp.
- Dòng gợi ý cuối trang (`MembersPage.tsx:143-145`) nói về mũi tên, nên cũng chỉ
  hiện với admin.

## A.6 Màn Cài đặt (mockup 12a / 12b)

Không tách thành hai component. Sự khác nhau giữa hai vai gói gọn trong cờ
`canEdit` vốn đã có ở `SettingsPage.tsx:68`; tách file là nhân đôi phần thân
giống hệt nhau.

**Thêm dòng "Trưởng phòng"** vào khối *Phòng*, ngay dưới ô Tên phòng:

- Cả hai vai đều thấy. Đây là chỗ duy nhất trong app trả lời "ai là trưởng phòng".
- Nội dung: `display_name` của membership có `role === 'admin'`. Nhiều admin thì
  nối bằng `, ` — thực tế sau A.4 luôn là một người.
- Trưởng phòng thấy `An (bạn) ▸`, bấm được → mở modal chuyển quyền.
- Thành viên thường thấy `An` trong một khối chỉ đọc. **Làm khác đặc tả gốc:**
  bản đầu ghi viền `amber` để hút mắt. Bỏ vì hai lẽ — không còn màu amber, và
  trong app này màu brand nghĩa là "bấm được", tô viền brand lên một khối không
  bấm được là nói dối. Tên đã lặp lại ngay ở câu Alert bên dưới nên vẫn đủ nổi.

**Sửa lời Alert** (`SettingsPage.tsx:165`) từ
`Chỉ admin của phòng mới đổi được những mục này`
thành `🔒 Chỉ trưởng phòng đổi được. Nhắn **An** nếu cả phòng muốn đổi.`
Biến ngõ cụt thành bước tiếp theo. Tên lấy từ cùng nguồn với dòng trên.

**Giữ nguyên** cách hiện tại là khoá-mà-vẫn-hiện-giá-trị (`disabled` trên
`TextInput`/`NumberInput`). Mockup 12b đòi đúng vậy: thành viên cần biết luật
đang là gì thì mới hiểu vì sao bản ghi của mình tự xác nhận sau ngần ấy giờ.

**Modal chuyển quyền** — file mới `TransferAdminModal.tsx`:

- Danh sách membership `status !== 'left'` và `user !== ''`, trừ chính mình.
- Chọn một người, nút xác nhận ghi rõ hậu quả: *"An sẽ thành trưởng phòng. Bạn
  mất quyền sửa luật chơi và đổi thứ tự vòng."*
- Không có ai đủ điều kiện (phòng một người, hoặc còn lại toàn thành viên ảo) →
  hiện lý do thay vì danh sách rỗng.
- `useTransferAdmin` trong `queries.ts`, `onSuccess` invalidate `keys.room(roomId)`.

## A.7 Kiểm thử

Frontend không có bộ test nào (không có `vitest` trong `package.json`) — giữ
nguyên, không dựng hạ tầng test mới cho việc này. Kiểm bằng tay theo A.8.

Go, `backend/internal/api/transfer_test.go`, theo khuôn `leave_test.go`:

| Test | Khẳng định |
|---|---|
| `TestTransferAdminMovesAllThreeFields` | `role` cũ về `member`, `role` mới thành `admin`, `admin_users` và `owner` đều trỏ người mới |
| `TestTransferAdminRejectsNonAdmin` | 403, không trường nào đổi |
| `TestTransferAdminRejectsLeftMember` | 400 |
| `TestTransferAdminRejectsVirtualMember` | 400 khi `user == ""` |
| `TestTransferAdminRejectsSelf` | 400 |

Thêm một test rule: thành viên thường `PATCH` `memberships` của người khác phải
bị chặn. **Làm khác đặc tả gốc:** đặt ở `transfer_test.go` chứ không phải
`routes_test.go`, vì nó cùng mối quan tâm với route chuyển quyền. Đã kiểm test
này thật sự đỏ khi gỡ migration — không có rule thì cả ba đòn trả HTTP 200 và
dữ liệu hỏng thật. Đây là test canh cái lỗ ở A.1; thiếu nó thì
một migration sau lỡ tay mở lại rule mà không ai biết.

## A.8 Kiểm bằng tay

Hai tài khoản, một phòng. Với tài khoản thành viên thường:

1. Màn Thành viên — thấy ★ trên thẻ trưởng phòng, **không** thấy mũi tên.
2. Màn Cài đặt — thấy dòng "Trưởng phòng: An", các ô luật chơi khoá nhưng đọc
   được giá trị, Alert nhắc đúng tên An.
3. `PATCH` thẳng qua devtools để tự đặt `role: "admin"` → 403.

Với tài khoản trưởng phòng: chuyển quyền cho người kia, rồi tải lại cả hai máy —
vai phải đảo hoàn toàn ở cả hai.

---

# Phần B — Bộ màu chủ đạo

**Đã xong.** Bộ màu chốt cuối cùng khác hẳn thứ ghi trong bản đầu của đặc tả
này: một màu đơn sắc `#1e45fc`, bỏ chế độ tối, màu ngữ nghĩa giữ nguyên bảng
Mantine. Chi tiết ở [`docs/design-tokens.md`](../../design-tokens.md).

Đường đi tới đó có ghi lại trong lịch sử git, từ `53146a1` tới `fb5f6ea`.

---

## Phụ lục — Toàn bộ file đụng tới

**Thêm mới**

| File | Việc |
|---|---|
| `docs/sprint-1/mockup-rev7.html` | Chép từ mockup Rev 7 |
| `backend/migrations/1785672000_lock_membership_writes.go` | A.3 |
| `backend/internal/api/transfer.go` | A.4 |
| `backend/internal/api/transfer_test.go` | A.7 |
| `frontend/src/TransferAdminModal.tsx` | A.6 |
| `frontend/src/theme.ts` | B.5 |

**Sửa**

| File | Việc |
|---|---|
| `backend/internal/api/rooms.go` | Đăng ký route `/rooms/{id}/transfer` |
| `backend/internal/api/routes_test.go` | Test rule `memberships` |
| `frontend/src/queries.ts` | `useTransferAdmin`; ghi chú lại `useSwapRotation` giờ là admin-only |
| `frontend/src/MembersPage.tsx` | A.5 |
| `frontend/src/SettingsPage.tsx` | A.6 |
| `frontend/src/main.tsx` | Gắn theme |

**Xoá**

| File | Vì sao |
|---|---|
| `docs/color-pairs.html` | Công cụ chọn màu dùng một lần, đã xong việc |

## Thứ tự làm

Phần B trước — nó độc lập, và làm xong thì phần A có sẵn token màu để dùng.
Trong phần A thì A.3 (siết rule) trước A.5 (ẩn mũi tên): sửa lỗ bảo mật trước,
chỉnh giao diện sau, để nếu phải dừng giữa chừng thì thứ còn dang dở là cái vô
hại.

**Đã làm theo đúng thứ tự đó.** Phần B ở `fb5f6ea`, phần A ở `dad191f`
(backend) và `70ccb43` (frontend).
