> **BẢN ĐÓNG BĂNG — SPRINT 1.** Chốt ngày 01/08/2026 từ commit `d00861e`.
> Đây là ảnh chụp để đối chiếu scope. Đặc tả sống nằm ở
> [`docs/spec.md`](../spec.md).
>
> **Đã sửa đổi có chủ đích — 01/08/2026:** kéo *hộp thư trong app* và *Web Push
> cho `nudge`* từ v1.1 vào MVP, thêm collection `notifications`. Nút "Huých"
> trước đây chỉ mở khay chia sẻ để người gửi tự dán tin nhắn vào nhóm chat; nay
> phải gửi thông báo thật tới người bị huých.
>
> **Nghiệp vụ đã có thêm, chưa ghi trong thân — 01/08/2026:** màn đăng nhập
> Google · chuông và hộp thư trên mọi trang · thẻ "Chờ bạn xác nhận" ở Trang chủ
> khi có người ghi hộ bạn · dải nhắc admin khi phòng còn bản ghi bị treo · mở app
> thì vào lại đúng phòng dùng gần nhất trên máy đó · mời vào phòng bằng QR ·
> đang ở phòng này mà mở lời mời phòng khác thì được hỏi lại trước khi đổi (E34).
> Chi tiết ở đặc tả sống.
>
> **Đã lạc hậu, cố ý không sửa — 01/08/2026:** phần thân dưới đây vẫn mô tả
> `water_state`, `purchases.is_stock`, `purchases.on_behalf_mode`, dự đoán ngày
> hết nước, kho bình dự trữ và bộ đếm vỏ bình. Cả năm thứ đó **đã bỏ khỏi sản
> phẩm** — xem dòng "Đã bỏ hẳn khỏi sản phẩm" trong `mockup.html` cùng thư mục.
> Không xóa khỏi bản đóng băng vì xóa là làm hỏng ảnh chụp; tra schema thì đọc
> `docs/spec.md`.
>
> **Cắt phạm vi — 01/08/2026.** Năm nghiệp vụ dưới đây **bỏ hẳn khỏi sản phẩm**,
> không phải hoãn:
>
> | Bỏ | Vì sao |
> |---|---|
> | **E10 · Đặt lịch vắng trước** | Các thành viên tự hẹn nhau và đặt hộ. Vẫn giữ E8 — bật/tắt "đang vắng" bằng tay |
> | **E15 · Tạm dừng phòng** | Không cần |
> | **E18 · Cảnh báo trùng bản ghi** | Không cần |
> | **Đính ảnh hóa đơn** khi ghi nhận | Mua nước không có hóa đơn |
> | **Trang Thống kê** (biểu đồ, huy hiệu, chia sẻ ảnh) | Hiện chưa cần |
>
> Kéo theo: bỏ collection `absences`, trường `purchases.photo`, khóa
> `duplicateWindowHours`, và trạng thái phòng `paused`.
>
> Bỏ cùng lượt hai thứ chưa từng được dùng: collection `invites` (mã mời đọc
> thẳng từ `rooms.code`) và `memberships.claim_token` (nhận thành viên ảo đi bằng
> id). `invites` đáng bỏ hơn cả vì nó đang mở quyền ghi cho mọi thành viên phòng
> vào một bảng không ai đọc.
>
> **Vẫn thuộc sprint 1, còn dở:** kéo thả sắp thứ tự vòng (E17) — hiện là hai
> nút ↑↓.
>
> **Đẩy sang sprint 2:** Bắt đầu kỳ mới · Xuất CSV · Xóa phòng · vuốt sang trái
> ở màn Lịch sử · hai loại thông báo `turn_assigned` và `overdue`.
>
> **Sửa link — 01/08/2026:** đặc tả sống đổi tên từ `dactaappnuoc.md` sang
> `spec.md` cho đúng quy tắc đặt tên của repo (tên file phải tiếng Anh). Chỉ hai
> đường dẫn trong khối này đổi theo; phần thân không đụng tới. Link chết thì bản
> đóng băng mất luôn tác dụng tra cứu.
>
> Ghi lại ở đây thay vì sửa lặng lẽ, vì mục đích của bản đóng băng là để scope
> không trôi mà không ai biết. Mọi sửa đổi sau này cũng phải để lại một dòng như
> dòng này.

---

# Đặc tả sản phẩm — App quản lý lượt mua nước cho nhóm ở chung

**Tên tạm:** *Tới Lượt* (Toi Luot)
**Phiên bản tài liệu:** 1.0 — 31/07/2026
**Tech stack:** Mantine (React + TypeScript) · PocketBase · PWA (web + mobile một codebase)
**Phạm vi v1:** chỉ quản lý **lượt mua**, không quản lý tiền bạc / công nợ tài chính

---

## 1. Vấn đề & mục tiêu

### 1.1 Vấn đề

Nhóm sinh viên ở chung dùng chung bình nước 20L. Việc mua nước được chia luân phiên nhưng:

- Không ai nhớ **ai là người mua gần nhất** — bình nước không có "biên lai".
- Không ai chắc **đến lượt ai** — đặc biệt sau khi có người mua hộ, có người đi vắng.
- Người sòng phẳng hay bị thiệt: người hay quên thì thoát, người hay nhớ thì mua nhiều hơn.
- Tranh cãi nhỏ nhưng lặp lại → khó chịu, ảnh hưởng quan hệ trong phòng.
- Bình hết đúng lúc không ai ở nhà → cả phòng nhịn khát nửa ngày.

### 1.2 Mục tiêu sản phẩm

| # | Mục tiêu | Đo bằng |
|---|---|---|
| M1 | Trả lời trong 1 giây câu hỏi "đến lượt ai?" | Thời gian mở app → thấy câu trả lời < 2s |
| M2 | Ghi nhận 1 lần mua trong ≤ 2 chạm | Số chạm từ màn hình chính |
| M3 | Không ai phải tranh cãi về tính công bằng | Chênh lệch số bình đã mua giữa các thành viên ≤ 1 |
| M4 | Không bao giờ hết nước quá 12 giờ | Thời gian trung bình từ lúc báo "hết" đến lúc có bình mới |
| M5 | Dùng được ngay cả khi chỉ 1 người trong phòng cài app | Phòng hoạt động với ≥ 1 tài khoản thật |

### 1.3 Ngoài phạm vi v1

- Chia tiền, ghi nợ tiền, ví điện tử, thanh toán.
- Đặt hàng trực tiếp với đại lý nước.
- Chấm công các việc nhà khác (mặc dù kiến trúc để mở cho v2 — xem §16).

---

## 2. Người dùng

### 2.1 Chân dung

| Vai | Mô tả | Nhu cầu chính |
|---|---|---|
| **Người khởi xướng** (thường là trưởng phòng) | Người bực nhất về chuyện này, người cài app đầu tiên | Tạo phòng nhanh, thêm được cả người chưa cài app |
| **Thành viên tích cực** | Cài app, dùng đều | Biết khi nào tới lượt mình, được ghi công |
| **Thành viên thụ động** | Không cài app / lười mở | Được người khác ghi hộ, nhận nhắc qua nhóm chat |

### 2.2 Ràng buộc bối cảnh

- Nhóm nhỏ: **2–12 người** (tối ưu cho 3–6).
- Thiết bị chính là **điện thoại**, mạng chập chờn (ký túc xá, nhà trọ).
- Mức độ tin cậy lẫn nhau cao → **không cần chống gian lận nặng**, chỉ cần "dấu vết để đối chiếu".
- Vòng đời một phòng ≈ 1 học kỳ đến vài năm; thành viên ra vào giữa chừng là chuyện bình thường.

---

## 3. Từ vựng nghiệp vụ (glossary)

| Thuật ngữ | Ý nghĩa |
|---|---|
| **Phòng** (`room`) | Một nhóm dùng chung nguồn nước |
| **Thành viên** (`membership`) | Một người trong phòng. Có thể **chưa có tài khoản** (thành viên ảo) |
| **Bình** / **Lần mua** (`purchase`) | Một sự kiện mua nước, có thể gồm nhiều bình (`quantity`) |
| **Chu kỳ nước** (`water_cycle`) | Quãng thời gian từ lúc mở một bình đến lúc bình đó hết |
| **Người được tính lượt** (`credited_to`) | Người được ghi công cho lần mua này |
| **Người đi mua** (`fulfilled_by`) | Người thực tế đi khiêng bình về (có thể khác `credited_to`) |
| **Sổ cái lượt** (`turn_ledger`) | Bảng ghi *chỉ thêm* mọi biến động về lượt. Nguồn sự thật duy nhất |
| **Điểm cân bằng** (`balance`) | Số lượt đã đóng góp trừ phần nghĩa vụ. Âm = đang nợ lượt |
| **Hàng chờ** (`queue`) | Thứ tự dự đoán N người mua tiếp theo |

---

## 4. Thuật toán "xoay vòng + bù trừ" (trái tim của app)

### 4.1 Nguyên lý

Thay vì giữ một con trỏ "đang chỉ vào ai", app duy trì một **sổ cái lượt chỉ ghi thêm**. Mỗi lần mua sinh ra hai loại bút toán:

```
Khi ghi nhận một lần mua qty bình:
  (a) ĐÓNG GÓP  : credited_to        +qty lượt
  (b) NGHĨA VỤ  : mỗi người đang uống nước  −qty/n lượt   (n = số người đang uống)
```

**Điểm cân bằng** của một người = tổng tất cả bút toán của người đó.

- `balance = 0` → đã đóng góp đúng phần của mình
- `balance < 0` → **đang nợ lượt**, cần mua sớm
- `balance > 0` → đã mua nhiều hơn phần mình, được nghỉ

Tổng điểm cân bằng của cả phòng **luôn bằng 0** — đây là bất biến để kiểm tra tính đúng đắn của dữ liệu.

### 4.2 Quy tắc chọn người tiếp theo

```
ứng_viên = thành viên có status = active

người_tiếp_theo = sắp xếp ứng_viên theo:
    1. balance TĂNG DẦN            (ai nợ nhiều nhất đi trước)
    2. lần mua gần nhất CŨ NHẤT    (ai lâu chưa mua đi trước)
    3. rotation_order TĂNG DẦN     (thứ tự vòng do phòng tự đặt)
  → lấy phần tử đầu tiên
```

Tiêu chí 3 chính là "vòng tròn A → B → C" mà người dùng hình dung. Tiêu chí 1 và 2 là phần "bù trừ" tự sửa sai.

### 4.3 Chống trôi số khi chia phân số

Nghĩa vụ `qty/n` là phân số. Nếu lưu bằng số thực sẽ trôi số sau vài trăm giao dịch, và tệ hơn: sai số 0.0001 sẽ **quyết định sai thứ tự hàng chờ** vì tiêu chí 1 được ưu tiên trước tiêu chí 2.

**Giải pháp:** lưu điểm cân bằng dưới dạng **số nguyên với đơn vị `1 lượt = 720720`**.

> 720 720 = BCNN(1, 2, 3, …, 16) → chia hết chính xác cho mọi số thành viên từ 1 đến 16.

Với phòng ≤ 16 người, phép chia luôn **chẵn tuyệt đối**, không có số dư, không có sai số. Phòng > 16 người dùng cơ chế dự phòng: phần dư `r` được phát cho `r` người đang có điểm cân bằng thấp nhất, đảm bảo tổng vẫn bằng đúng 0.

### 4.4 Ví dụ đối chiếu (đã chạy mô phỏng)

**Phòng An – Bình – Cường, thứ tự vòng 1-2-3.**

| # | Sự kiện | An | Bình | Cường | Đến lượt |
|---|---|---|---|---|---|
| — | Khởi tạo | 0 | 0 | 0 | **An** |
| 1 | An mua | +0.67 | −0.33 | −0.33 | **Bình** |
| 2 | Bình đi thực tập → **Cường mua hộ (ghi nợ)** | +0.33 | **−0.67** | +0.33 | **Bình** ← không phải Cường |
| 3 | Bình về, trả nợ lượt | 0 | 0 | 0 | **An** |
| 4 | An mua | +0.67 | −0.33 | −0.33 | **Cường** ← không phải Bình, vì Bình vừa mua ở #3 |

Ở bước 2, xoay vòng đơn giản sẽ bắt Cường mua tiếp bình 3 (Cường mua 2 lần liên tiếp). Bù trừ nhận ra Cường đã ứng trước và đẩy Bình lên.

Ở bước 4, tiêu chí 2 phát huy tác dụng: điểm cân bằng của Bình và Cường bằng nhau nhưng Cường lâu chưa mua hơn.

### 4.5 Vì sao *không* dùng con trỏ vòng đơn giản

| Tình huống | Con trỏ vòng | Sổ cái + bù trừ |
|---|---|---|
| Mua hộ | Phải hỏi "có dời con trỏ không?" — luôn gây tranh cãi | Tự động, nợ lượt được ghi nhận |
| Người đi vắng 1 tháng | Con trỏ dừng lại hoặc bỏ qua vĩnh viễn | Không tính nghĩa vụ khi vắng, quay lại là hòa |
| Thành viên mới | Chèn vào đâu trong vòng? | Bắt đầu từ 0, tự tìm chỗ |
| Ghi nhầm rồi hủy | Phải lùi con trỏ thủ công | Ghi bút toán nghịch đảo, tự đúng lại |
| Mua 2 bình một lúc | Không biểu diễn được | `qty = 2` |

### 4.6 Giải thích cho người dùng — bắt buộc có

Thuật toán "thông minh" chỉ được tin tưởng nếu nó **giải thích được**. Mọi màn hình hiển thị "Đến lượt X" phải có nút **"Vì sao?"** mở ra:

```
Vì sao đến lượt Bình?

Trong 6 bình gần đây:
  An     ██████ 2 bình   (đúng phần)
  Bình   ███    1 bình   (thiếu 1 bình)   ← ít nhất
  Cường  █████████ 3 bình (dư 1 bình)

• Bình đang nợ 1 lượt vì bình #2 do Cường mua hộ hôm 12/07.
• Lần cuối Bình mua: 28/06 (33 ngày trước).

[Xem toàn bộ lịch sử]   [Báo sai / Đổi lượt]
```

Không bao giờ hiển thị con số `−0.67` cho người dùng thường. Quy đổi thành ngôn ngữ tự nhiên: *"đang thiếu khoảng 1 bình"*, *"đã mua dư 1 bình"*, *"đang đúng phần"*.

---

## 5. Tình huống bắt buộc xử lý (edge cases)

Đây là phần cốt lõi của việc "phát triển ý tưởng cho đầy đủ". Mỗi dòng là một case **phải** có lối đi trong UI, không được để người dùng bí.

### 5.1 Nhóm: cách mua

| # | Tình huống | Cách xử lý |
|---|---|---|
| E1 | **Mua hộ, có ghi nợ** — Cường mua thay Bình, Bình sẽ mua bù sau | `credited_to = Cường`. Bình vẫn ở trạng thái nợ, hệ thống tự đẩy Bình lên đầu hàng chờ |
| E2 | **Mua hộ, coi như lượt của người nhờ** — Bình bận, nhờ Cường khiêng giùm nhưng lượt vẫn tính cho Bình | `credited_to = Bình`, `fulfilled_by = Cường`. Cường được gắn nhãn "đã giúp" (chỉ là ghi nhận xã giao, không ảnh hưởng số) |
| E3 | **Mua hộ kiểu tặng** — Cường mua và tuyên bố "khỏi trả" | Ghi như E1, rồi Cường bấm **"Tặng lượt cho Bình"** → sinh bút toán điều chỉnh `Cường −1, Bình +1`, có ghi lý do trong lịch sử |
| E4 | **Mua chung 2+ người** | `credited_to` là danh sách → mỗi người nhận `qty/số người` lượt |
| E5 | **Mua nhiều bình một lần** | `quantity = n`. Đóng góp và nghĩa vụ đều nhân n |
| E6 | **Mua dự trữ** (bình chưa hết đã mua sẵn) | Lượt được ghi nhận **ngay lúc mua**. Bình vào kho `stock`, khi bình đang dùng hết thì tự lấy từ kho, không sinh lượt mới |
| E7 | **Nhiều loại nước** (bình 20L + thùng lavie nhỏ) | v1: chỉ 1 loại. v2: mỗi loại có `weight` riêng (bình 20L = 1.0 lượt, thùng nhỏ = 0.3 lượt) |

### 5.2 Nhóm: vắng mặt & thành viên

| # | Tình huống | Cách xử lý |
|---|---|---|
| E8 | **Vắng mặt dài ngày** (về quê, thực tập, nghỉ hè) — không uống nước ở phòng | Trạng thái **`unavailable`**: loại khỏi hàng chờ **và** không tính nghĩa vụ. Quay lại là hòa, không nợ gì |
| E9 | **Có mặt nhưng không đi mua được** (ốm, thi cử, gãy chân) | *Không có trạng thái riêng.* Người đó cứ để `active`, hệ thống vẫn xếp lượt, và họ dùng E2 để nhờ người khác khiêng giùm — lượt vẫn tính cho họ. Đánh dấu `unavailable` trong trường hợp này sẽ cho họ uống nước không phải đóng góp |
| E10 | **Đặt lịch vắng trước** | Bản ghi `absence` có `from`/`to`. Hệ thống tự chuyển trạng thái theo ngày, không cần nhớ bật/tắt |
| E11 | **Thành viên mới vào giữa chừng** | Điểm cân bằng khởi tạo = 0, chỉ chịu nghĩa vụ từ các bình mua **sau khi** vào. Chèn cuối `rotation_order` |
| E12 | **Thành viên rời phòng khi đang nợ lượt** | Admin chọn 1 trong 3: (a) **Xóa nợ** — phần thiếu chia đều cho người ở lại; (b) **Giữ nguyên** — nếu bạn ấy hứa mua bù trước khi đi; (c) **Chuyển nợ cho người thay thế**. Mọi lựa chọn đều sinh bút toán điều chỉnh có ghi lý do |
| E13 | **Thành viên chưa cài app** (thành viên ảo) | Admin tạo chỉ với tên. Sau này người đó cài app, quét mã mời và **"Nhận là tôi"** → gắn `user` vào `membership`, giữ nguyên toàn bộ lịch sử |
| E14 | **Khách ở nhờ** | *Không xử lý trong hệ thống.* Khách không được tạo thành viên; thành viên nào đón khách thì tự thu xếp với khách bên ngoài app |
| E15 | **Cả phòng đi vắng** (nghỉ hè) | Chế độ **"Tạm dừng phòng"**: tắt mọi thông báo, đóng băng hàng chờ. Mở lại tiếp tục nguyên trạng |
| E16 | **Admin rời phòng** | Bắt buộc chuyển quyền trước khi rời. Nếu phòng mất admin (tài khoản bị xóa) → thành viên lâu năm nhất tự động được nâng quyền |
| E17 | **Đổi thứ tự vòng** | Kéo thả để sắp lại `rotation_order`. Không ảnh hưởng điểm cân bằng, chỉ đổi tiêu chí phá hòa thứ 3 |

### 5.3 Nhóm: sai sót & tranh chấp

| # | Tình huống | Cách xử lý |
|---|---|---|
| E18 | **Hai người cùng bấm "đã mua"** cho một bình | Phát hiện trùng: nếu đã có bản ghi trong vòng 3 giờ, hiện hộp thoại — *"Cường vừa ghi nhận mua lúc 19:32. Bạn muốn: [Mua chung với Cường] · [Đây là bình khác] · [Hủy]"* |
| E19 | **Ghi nhầm người mua** | Sửa trong 15 phút bởi người tạo; sau đó cần admin. Cơ chế: **hủy bản ghi cũ + tạo bản ghi mới**, không sửa đè |
| E20 | **Hủy một lần mua** | Không xóa dòng nào. Ghi các bút toán nghịch đảo, bản ghi chuyển `status = void` và vẫn hiện trong lịch sử với dấu gạch ngang |
| E21 | **Ghi muộn / ghi lùi ngày** | Chọn ngày giờ trong quá khứ. Nghĩa vụ được chia theo **danh sách người có mặt tại thời điểm đó** |
| E22 | **Tranh chấp "tôi không mua đâu"** | Mỗi bản ghi có trạng thái `pending` → `confirmed`. Tự động xác nhận sau 12 giờ, hoặc ngay khi một thành viên khác bấm xác nhận. Bất kỳ ai cũng có thể bấm **"Có gì đó không đúng"** → chuyển `disputed`, thông báo admin, tạm treo bút toán |
| E23 | **Đổi lượt cho nhau** | A đề nghị đổi lượt với B → B nhận thông báo, phải **đồng ý** → sinh cặp bút toán `A +1, B −1` với lý do "đổi lượt". Không cho đổi đơn phương |
| E24 | **Nghi ngờ thuật toán sai** | Màn hình "Vì sao?" (§4.6) + xuất toàn bộ sổ cái ra CSV để cả phòng cùng soi |
| E25 | **Reset đầu học kỳ** | Chức năng "Bắt đầu kỳ mới": chốt sổ, lưu bản tổng kết kỳ cũ, đưa mọi điểm cân bằng về 0 |

### 5.4 Nhóm: vận hành & kỹ thuật

| # | Tình huống | Cách xử lý |
|---|---|---|
| E26 | **Mất mạng khi ghi nhận** | Hàng đợi offline: lưu thao tác vào IndexedDB, UI hiển thị lạc quan với nhãn "chờ đồng bộ", tự gửi lại khi có mạng |
| E27 | **Bình hết lúc 2 giờ sáng** | **Giờ yên lặng** (mặc định 22:00–07:00): thông báo bị hoãn tới sáng, trừ khi người dùng tắt |
| E28 | **Không ai đủ điều kiện mua** (tất cả đang vắng mặt) | Hiện cảnh báo cho cả phòng: *"Không ai đang rảnh để mua. Ai giúp được thì bấm Tôi mua bình này."* Người tình nguyện được ghi công bình thường |
| E29 | **Vỏ bình cần trả lại đại lý** | Bộ đếm đơn giản `empty_bottles`. Tự tăng khi bình hết, giảm khi bấm "đã trả vỏ" |
| E30 | **Một người ở nhiều phòng** (phòng trọ + phòng lab) | Chuyển phòng nhanh ở thanh trên cùng. Thông báo có gắn tên phòng |
| E31 | **Đổi đại lý / đổi giá** | v1 chỉ lưu ghi chú tự do trên lần mua. Không tính tiền |
| E32 | **Xóa phòng / xuất dữ liệu** | Admin xuất CSV toàn bộ trước khi xóa. Xóa mềm 30 ngày rồi mới xóa hẳn |

---

## 6. User stories (theo độ ưu tiên)

### P0 — MVP không thể thiếu

- Là **thành viên**, tôi mở app và thấy ngay **ai đang tới lượt** và **bình còn hay hết**, để không phải hỏi trong nhóm chat.
- Là **người vừa mua nước**, tôi bấm một nút để ghi nhận, để lần sau không ai quên.
- Là **thành viên**, tôi báo "bình sắp hết / hết rồi" để người tới lượt được nhắc.
- Là **người khởi xướng**, tôi tạo phòng và thêm tên bạn cùng phòng **kể cả khi họ chưa cài app**.
- Là **thành viên mới**, tôi vào phòng bằng mã 6 ký tự và nhận đúng tên mình trong danh sách.
- Là **người mua hộ**, tôi ghi rõ mình mua thay ai và lượt được tính cho ai.
- Là **thành viên**, tôi xem lịch sử để biết ai đã mua bình nào, ngày nào.
- Là **thành viên**, tôi bấm "Vì sao đến lượt tôi?" và hiểu được lời giải thích.
- Là **thành viên**, tôi "huých nhẹ" người tới lượt và **họ nhận được thông báo thật** — trong app và trên điện thoại — chứ không phải tôi tự đi dán tin nhắn vào nhóm chat.

### P1 — cần cho trải nghiệm tốt

- Là **người tới lượt**, tôi nhận thông báo đẩy khi bình hết.
- Là **thành viên**, tôi đặt lịch vắng mặt để không bị xếp lượt oan.
- Là **thành viên**, tôi sửa hoặc hủy bản ghi sai.
- Là **admin**, tôi điều chỉnh lượt thủ công khi có tình huống ngoài dự kiến.
- Là **thành viên**, tôi thấy thống kê ai mua bao nhiêu bình trong tháng.

### P2 — làm sau

- Dự đoán ngày hết nước dựa trên tốc độ tiêu thụ, nhắc trước 1 ngày.
- Đổi lượt cho nhau có xác nhận hai chiều.
- Kho bình dự trữ và bộ đếm vỏ bình.
- Tổng kết kỳ, chia sẻ ảnh "bảng vàng" ra nhóm chat.
- Ghi chú giá tham khảo, đổi đại lý.

---

## 7. Luồng nghiệp vụ chính

### 7.1 Vòng đời một bình nước

```
        ┌──────────────────────────────────────────────────┐
        │                                                  │
        ▼                                                  │
    ĐANG DÙNG ──(ai đó báo)──▶ SẮP HẾT ──(ai đó báo)──▶ HẾT
        │                          │                     │
        │                          └──── mua sớm ────┐   │
        │                                            ▼   ▼
        └────────────── lấy từ kho dự trữ ────── GHI NHẬN LẦN MUA
                                                     │
                                              (pending 12h)
                                                     │
                                    ┌────────────────┼───────────────┐
                                    ▼                ▼               ▼
                              tự xác nhận     người khác xác nhận  bị phản đối
                                    │                │               │
                                    └────────┬───────┘               ▼
                                             ▼                  admin xử lý
                                    BÚT TOÁN VÀO SỔ CÁI          (sửa/hủy)
                                             │
                                             ▼
                                    HÀNG CHỜ CẬP NHẬT
                                             │
                                    push cho người tới lượt
```

### 7.2 Ghi nhận một lần mua (luồng chính, 2 chạm)

1. Màn hình chính → nút lớn **"Tôi vừa mua nước"**.
2. Bottom sheet mở ra với mọi thứ đã điền sẵn thông minh:
   - Người được tính lượt: **mặc định = tôi**
   - Số lượng: **1**
   - Thời điểm: **bây giờ**
3. Chạm **Xong**. → Hoàn tất.

Các tùy chọn nâng cao (mua hộ, mua chung, lùi ngày, ảnh, ghi chú) nằm sau một dòng **"Tùy chọn khác"** thu gọn — không cản đường luồng 2 chạm.

Nếu người ghi **không phải** người đang tới lượt, sheet hiện dòng gợi ý nhẹ nhàng:

> *Hôm nay tới lượt Bình. Bạn muốn ghi thế nào?*
> ○ **Tôi mua hộ, Bình sẽ mua bù** (mặc định)
> ○ Bình nhờ tôi khiêng, lượt tính cho Bình
> ○ Tôi mua tặng, Bình khỏi phải bù

Ba dòng này chính là E1 / E2 / E3, đặt đúng nơi người dùng cần quyết định.

### 7.3 Tạo phòng & mời

1. Đăng nhập bằng Google. Không có mật khẩu — kéo theo không cần SMTP, không có luồng quên mật khẩu, không có email xác thực. Đổi lại, người không có tài khoản Google phải nhờ bạn cùng phòng ghi hộ (vẫn dùng được app qua thành viên ảo, xem E13).
2. "Tạo phòng" → nhập tên phòng.
3. **Thêm thành viên chỉ bằng tên** — không cần email, không cần họ cài app. Nhập nhanh nhiều dòng.
4. Kéo thả sắp thứ tự vòng.
5. Nhận **mã phòng 6 ký tự** + link mời. Chia sẻ vào nhóm chat.
6. Người khác mở link → đăng nhập → chọn **"Tôi là ai trong danh sách này?"** → gắn tài khoản vào thành viên ảo.

Bước 6 là chi tiết quan trọng: nó giữ nguyên lịch sử đã ghi hộ, và làm cho app hữu ích **ngay từ ngày đầu** dù chỉ một người cài.

### 7.4 Xử lý phản đối

1. Bất kỳ ai bấm "Có gì đó không đúng" trên một bản ghi.
2. Bản ghi → `disputed`, bút toán bị treo (không tính vào điểm cân bằng).
3. Admin và người tạo bản ghi nhận thông báo.
4. Admin chọn: **Giữ nguyên** / **Sửa** / **Hủy**. Quyết định + lý do được ghi vào nhật ký.

---

## 8. Mô hình dữ liệu PocketBase

### 8.1 Sơ đồ quan hệ

```
users (auth)
  └─< memberships >─ rooms
                       ├─< purchases ─< turn_ledger
                       ├─< absences
                       ├─< invites
                       ├─< notifications
                       └─< activity_log
```

### 8.2 Collections

#### `users` (auth collection có sẵn)

| Field | Type | Ghi chú |
|---|---|---|
| `name` | text | Tên hiển thị |
| `avatar` | file | |
| `push_subscriptions` | json | Mảng các Web Push subscription (nhiều thiết bị) |
| `quiet_hours` | json | `{ from: "22:00", to: "07:00", enabled: true }` |

#### `rooms`

| Field | Type | Ghi chú |
|---|---|---|
| `name` | text, required | |
| `code` | text, unique, 6 ký tự | Mã tham gia |
| `owner` | relation → users | |
| `member_users` | relation → users, multiple | **Denormalize** để viết API rule đơn giản và nhanh |
| `settings` | json | Xem §8.3 |
| `status` | select | `active` / `paused` / `archived` |
| `current_term` | text | Nhãn kỳ hiện tại, ví dụ "HK1 2026" |

#### `memberships`

| Field | Type | Ghi chú |
|---|---|---|
| `room` | relation → rooms, cascade delete | |
| `user` | relation → users, **nullable** | Null = thành viên ảo chưa claim |
| `display_name` | text, required | Tên trong phòng, có thể khác tên tài khoản |
| `role` | select | `admin` / `member` |
| `status` | select | `active` / `unavailable` / `left` |
| `rotation_order` | number | Thứ tự vòng |
| `balance_units` | number | **Cache** của tổng sổ cái. Đơn vị 1 lượt = 720720 |
| `purchase_count` | number | Cache số lần mua (cho thống kê nhanh) |
| `last_purchased_at` | date | Cache, dùng cho tiêu chí phá hòa thứ 2 |
| `joined_at` / `left_at` | date | |
| `claim_token` | text | Token dùng một lần để nhận thành viên ảo |

> Ba trường `balance_units`, `purchase_count`, `last_purchased_at` là **bản sao để đọc nhanh**. Nguồn sự thật luôn là `turn_ledger`. Có một job kiểm tra định kỳ đối chiếu cache với sổ cái (§9.3).

#### `purchases`

| Field | Type | Ghi chú |
|---|---|---|
| `room` | relation → rooms | |
| `credited_to` | relation → memberships, **multiple** | Nhiều = mua chung, chia đều lượt |
| `fulfilled_by` | relation → memberships, nullable | Người thực tế đi mua nếu khác |
| `quantity` | number, min 1 | Số bình |
| `occurred_at` | date | Cho phép lùi ngày |
| `is_stock` | bool | Mua để dự trữ, chưa mở |
| `note` | text | |
| `photo` | file, nullable | Ảnh bình / hóa đơn |
| `status` | select | `pending` / `confirmed` / `disputed` / `void` |
| `confirmed_by` | relation → memberships, nullable | |
| `void_reason` | text | |
| `created_by` | relation → memberships | Người bấm nút (có thể ghi hộ) |
| `on_behalf_mode` | select | `debt` (E1) / `credit_owner` (E2) / `gift` (E3) |

#### `turn_ledger` — **append only, không bao giờ UPDATE hay DELETE**

| Field | Type | Ghi chú |
|---|---|---|
| `room` | relation → rooms | |
| `membership` | relation → memberships | |
| `delta_units` | number | Số nguyên, đơn vị 720720 = 1 lượt |
| `reason` | select | `contribution` / `consumption` / `void_reversal` / `gift` / `swap` / `leave_writeoff` / `admin_adjust` / `term_reset` |
| `purchase` | relation → purchases, nullable | |
| `note` | text | Bắt buộc với các `reason` thủ công |
| `created_by` | relation → memberships | |
| `occurred_at` | date | |

**Bất biến kiểm tra được:** `SUM(delta_units) GROUP BY room` phải luôn = 0.

#### `water_state` (một dòng cho mỗi phòng)

| Field | Type | Ghi chú |
|---|---|---|
| `room` | relation → rooms, unique | |
| `level` | select | `full` / `low` / `empty` |
| `level_updated_at` | date | |
| `level_updated_by` | relation → memberships | |
| `current_cycle_started_at` | date | Để tính tốc độ tiêu thụ |
| `stock_count` | number | Số bình dự trữ chưa mở |
| `empty_bottles` | number | Số vỏ cần trả |

#### `absences`

| Field | Type | Ghi chú |
|---|---|---|
| `membership` | relation → memberships | |
| `from_date` / `to_date` | date | `to_date` null = chưa hẹn ngày về |
| `reason` | text | |

#### `invites`

| Field | Type |
|---|---|
| `room` | relation → rooms |
| `code` | text, unique |
| `expires_at` | date |
| `max_uses` / `used_count` | number |

#### `notifications`

Hộp thư trong app. Mọi thông báo đều vào đây trước, push chỉ là cách đánh thức người dùng ở ngoài app (§11.2).

| Field | Type | Ghi chú |
|---|---|---|
| `room` | relation → rooms, cascade delete | |
| `recipient` | relation → memberships | Người nhận |
| `actor` | relation → memberships, nullable | Người gây ra, để hiện "An huých bạn" |
| `type` | select | Các loại ở §11.1 |
| `title` / `body` | text | Nội dung đã dựng sẵn ở backend, client chỉ hiển thị |
| `read_at` | date, nullable | Rỗng = chưa đọc |
| `deliver_after` | date, nullable | Khác rỗng = đang bị hoãn vì giờ yên lặng |

Client **không được tự tạo** thông báo — `createRule = null`, chỉ hook và route backend ghi. Người nhận chỉ được cập nhật `read_at` của chính mình.

#### `activity_log`

| Field | Type | Ghi chú |
|---|---|---|
| `room`, `actor`, `type`, `payload` (json), `created_at` | | Nhật ký mọi thao tác. Đây là "trọng tài" khi cả phòng cãi nhau |

### 8.3 Cấu trúc `rooms.settings`

```json
{
  "rotationMode": "balanced",
  "autoConfirmHours": 12,
  "editWindowMinutes": 15,
  "duplicateWindowHours": 3,
  "reminderOnEmpty": true,
  "reminderOverdueHours": 24,
  "predictiveReminder": true,
  "quietHours": { "from": "22:00", "to": "07:00" },
  "allowMemberEditOthers": false,
  "bottleLabel": "bình 20L"
}
```

### 8.4 API rules (PocketBase)

Nhờ trường denormalize `rooms.member_users`, mọi rule đều gọn:

```js
// rooms
listRule:   @request.auth.id != "" && member_users.id ?= @request.auth.id
viewRule:   @request.auth.id != "" && member_users.id ?= @request.auth.id
createRule: @request.auth.id != ""
updateRule: owner.id = @request.auth.id
            || @collection.memberships.user ?= @request.auth.id
               && @collection.memberships.room ?= id
               && @collection.memberships.role ?= "admin"
deleteRule: owner.id = @request.auth.id

// memberships, purchases, absences, water_state, activity_log
listRule:   @request.auth.id != "" && room.member_users.id ?= @request.auth.id
viewRule:   @request.auth.id != "" && room.member_users.id ?= @request.auth.id
createRule: @request.auth.id != "" && room.member_users.id ?= @request.auth.id
updateRule: @request.auth.id != "" && room.member_users.id ?= @request.auth.id
deleteRule: null   // không cho xóa từ client, chỉ hủy mềm qua hook

// turn_ledger — CHỈ ĐỌC từ client
listRule:   @request.auth.id != "" && room.member_users.id ?= @request.auth.id
viewRule:   @request.auth.id != "" && room.member_users.id ?= @request.auth.id
createRule: null   // chỉ hook backend được ghi
updateRule: null
deleteRule: null
```

> Quy tắc quan trọng: **client không bao giờ được tự ghi vào `turn_ledger`**. Toàn bộ bút toán do hook backend sinh ra từ `purchases`. Điều này giữ cho bất biến "tổng = 0" luôn đúng.

---

## 9. Logic backend (PocketBase mở rộng bằng Go)

Chạy PocketBase như một **Go framework** (`main.go` gọi `pocketbase.New()`) thay vì binary thuần, để có hook và cron. Frontend build ra tĩnh và đặt vào `pb_public/` → **một binary duy nhất phục vụ cả API lẫn web app**.

### 9.1 Hooks

| Hook | Việc làm |
|---|---|
| `OnRecordAfterCreateSuccess("purchases")` | Sinh bút toán đóng góp + nghĩa vụ; cập nhật cache trên `memberships`; đặt `water_state.level = full`; đẩy thông báo; ghi `activity_log` |
| `OnRecordUpdateRequest("purchases")` | Chặn sửa ngoài `editWindowMinutes` nếu không phải admin. Khi chuyển sang `void` → sinh bút toán nghịch đảo |
| `OnRecordAfterCreateSuccess("memberships")` | Đồng bộ `rooms.member_users`; đặt `rotation_order` cuối danh sách |
| `OnRecordAfterUpdateSuccess("memberships")` | Khi `status` đổi → tính lại hàng chờ, gửi thông báo nếu người tới lượt thay đổi |
| `OnRecordAfterUpdateSuccess("water_state")` | Khi `level` → `empty`: gửi push cho người tới lượt (tôn trọng giờ yên lặng) |
| Custom route `POST /api/rooms/:id/next` | Trả về hàng chờ đã tính + phần giải thích cho màn hình "Vì sao?" |
| Custom route `POST /api/rooms/:id/recalc` | Dựng lại toàn bộ cache từ sổ cái. Dùng khi nghi ngờ lệch dữ liệu |
| Custom route `POST /api/invites/:code/claim` | Nhận một thành viên ảo về tài khoản của mình |

### 9.2 Cron

| Lịch | Việc làm |
|---|---|
| Mỗi giờ | Tự xác nhận các `purchase` ở `pending` quá `autoConfirmHours` |
| Mỗi giờ | Áp dụng `absences` tới hạn (đổi `memberships.status`) |
| 08:00 hằng ngày | Nhắc lại nếu bình đã `empty` quá `reminderOverdueHours` |
| 09:00 hằng ngày | Nhắc dự đoán: nếu số ngày kể từ lần mở bình gần nhất ≥ *trung vị 5 chu kỳ gần nhất* − 1 → nhắc nhẹ người tới lượt |
| 03:00 Chủ nhật | Kiểm tra bất biến `SUM(delta_units) = 0` mỗi phòng; đối chiếu cache vs sổ cái; ghi cảnh báo nếu lệch |

### 9.3 Công thức dự đoán ngày hết nước

```
Lấy 5 chu kỳ gần nhất, mỗi chu kỳ = số ngày từ lúc mở bình đến lúc báo hết.
chu_kỳ_dự_kiến = TRUNG VỊ (median) các giá trị đó       // trung vị, không phải trung bình
                                                        // để 1 lần bất thường không làm lệch
ngày_hết_dự_kiến = ngày_mở_bình_hiện_tại + chu_kỳ_dự_kiến

Chỉ hiển thị khi đã có ≥ 3 chu kỳ. Trước đó hiện "chưa đủ dữ liệu".
Khi có thành viên vắng mặt / mới vào → giảm độ tin cậy, hiện dạng "khoảng X ngày nữa".
```

---

## 10. Thiết kế giao diện (Mantine)

### 10.1 Bố cục

`AppShell` với `header` (tên phòng + chuyển phòng + chuông thông báo) và điều hướng:

- **Mobile:** thanh dưới cố định 4 mục — Trang chủ · Lịch sử · Thành viên · Cài đặt.
  Mantine chưa có bottom nav sẵn → dựng bằng `Paper` cố định + `Group` + `UnstyledButton`, có `env(safe-area-inset-bottom)`.
- **Desktop:** `AppShell.Navbar` bên trái.

### 10.2 Màn hình

#### 1. Trang chủ — màn hình quan trọng nhất

Người dùng phải trả lời được câu hỏi của mình mà **không cần cuộn**.

```
┌────────────────────────────────────┐
│  Phòng 305 B3            🔔        │
├────────────────────────────────────┤
│                                    │
│      ┌──────────────────┐          │
│      │   💧  CÒN ÍT     │          │  ← SegmentedControl 3 mức
│      │  Đầy ▸ Còn ít ▸ Hết│         │     ai cũng bấm được
│      └──────────────────┘          │
│      Cường cập nhật 2 giờ trước    │
│                                    │
│   ╔════════════════════════════╗   │
│   ║   👤  TỚI LƯỢT BÌNH        ║   │  ← Card nổi bật
│   ║   Bình đang thiếu 1 bình   ║   │     Nếu là mình: đổi màu,
│   ║              [Vì sao?]     ║   │     đổi chữ thành "TỚI LƯỢT BẠN"
│   ╚════════════════════════════╝   │
│                                    │
│   ┌──────────────────────────────┐ │
│   │   ✓  TÔI VỪA MUA NƯỚC        │ │  ← Button size="xl" fullWidth
│   └──────────────────────────────┘ │
│   [ 👋 Huých Bình ]                │  ← chỉ hiện khi không phải lượt mình
│                                    │
│   Tiếp theo:  Cường → An → Bình    │  ← Avatar.Group + mũi tên
│   Dự kiến hết: khoảng 3 ngày nữa   │
│   Kho: 1 bình dự trữ · 2 vỏ chưa trả│
│                                    │
│   ─── Gần đây ───                  │
│   Cường mua 1 bình · hôm qua       │
│   An mua 1 bình · 5 ngày trước     │
└────────────────────────────────────┘
```

Component Mantine: `SegmentedControl`, `Card` + `ThemeIcon`, `Button size="xl"`, `Avatar.Group`, `Timeline`, `Badge`.

#### 2. Sheet "Ghi nhận lần mua"

`Drawer position="bottom"` trên mobile / `Modal` trên desktop.

- `Avatar.Group` chọn người được tính lượt (mặc định = tôi, chạm để đổi, chạm nhiều người = mua chung)
- `NumberInput` số lượng, mặc định 1
- Khối radio E1/E2/E3 — **chỉ hiện khi người ghi ≠ người tới lượt**
- `Spoiler` "Tùy chọn khác": `DateTimePicker` lùi ngày, `Switch` "mua dự trữ", `FileInput` ảnh, `Textarea` ghi chú
- Cảnh báo trùng (E18) hiện dưới dạng `Alert color="yellow"` ngay trong sheet

#### 3. Lịch sử

`Timeline` nhóm theo tháng. Mỗi mục: avatar, tên, số bình, ngày, huy hiệu trạng thái (`pending` = viền nét đứt, `void` = gạch ngang mờ, `disputed` = màu đỏ). Vuốt sang trái → Sửa / Hủy / Phản đối. Có `Select` lọc theo người và `Switch` "hiện cả bản ghi đã hủy".

#### 4. Thành viên

Danh sách với thanh cân bằng trực quan:

```
An      ████████░░  4 bình   đúng phần
Bình    █████░░░░░  2 bình   thiếu 1 bình   [Tới lượt]
Cường   ██████████  5 bình   dư 1 bình      (đang về quê)
Dung    ███░░░░░░░  1 bình   mới vào 12/07
```

Kéo thả (`@dnd-kit`) để đổi thứ tự vòng. Menu mỗi người: Đặt lịch vắng · Điều chỉnh lượt (admin) · Cho rời phòng.

#### 5. "Vì sao đến lượt X?"

`Modal` theo mẫu ở §4.6: biểu đồ cột số bình, các dòng lý do bằng tiếng Việt tự nhiên, link tới các bản ghi liên quan, nút "Báo sai".

#### 6. Thống kê

`BarChart` (Mantine Charts) số bình theo người và theo tháng. Các huy hiệu vui: *Người chăm nhất tháng*, *Chuỗi không quên dài nhất*, *Người hay mua hộ nhất*. Nút **Chia sẻ ảnh** → render canvas → chia sẻ vào nhóm chat.

#### 7. Cài đặt phòng

Tên phòng, mã mời (`CopyButton` + QR), nhãn đơn vị ("bình 20L"), thời gian tự xác nhận, giờ yên lặng, bật/tắt nhắc dự đoán, "Bắt đầu kỳ mới", xuất CSV, xóa phòng.

#### 8. Onboarding

3 bước, dùng `Stepper`: Tên phòng → Thêm thành viên (`TagsInput` nhập nhanh nhiều tên) → Chia sẻ mã. Xong trong dưới 60 giây.

### 10.3 Nguyên tắc UI

- **Một câu trả lời, một hành động chính** trên mỗi màn hình.
- Số phân số không bao giờ lộ ra ngoài — luôn quy đổi thành "thiếu / dư / đúng phần khoảng N bình".
- Mọi con số đều bấm được để xem nguồn gốc.
- Giọng điệu thân thiện, không phán xét: *"Bình đang thiếu 1 bình"* chứ không phải *"Bình nợ 1 bình"*; nút là *"Huých nhẹ"* chứ không phải *"Nhắc nợ"*.
- Hỗ trợ vùng chạm ≥ 44px, tương phản WCAG AA, chế độ tối theo hệ thống.

---

## 11. Thông báo

### 11.1 Các loại

| Loại | Gửi cho | Nội dung mẫu |
|---|---|---|
| `turn_assigned` | Người tới lượt | "Tới lượt bạn mua nước rồi 💧" |
| `water_empty` | Người tới lượt + cả phòng | "Bình nước hết rồi. Tới lượt Bình mua." |
| `purchase_recorded` | Cả phòng trừ người ghi | "Cường vừa mua 1 bình. Cảm ơn Cường!" |
| `needs_confirm` | Người được tính lượt (nếu người khác ghi hộ) | "An ghi nhận bạn đã mua 1 bình. Đúng không?" |
| `overdue` | Người tới lượt | "Phòng hết nước từ hôm qua rồi 😅" |
| `predicted` | Người tới lượt | "Bình nước sắp hết, tầm mai. Chuẩn bị nhé." |
| `nudge` | Người tới lượt | "An huých bạn một cái 👋" — vào hộp thư và đẩy push, **không** phải mở khay chia sẻ để người gửi tự dán vào nhóm chat |
| `dispute` | Admin | "Có bản ghi bị phản đối, cần bạn xem." |

### 11.2 Kênh gửi

1. **Web Push** (VAPID) — kênh chính. Backend dùng `webpush-go` trong hook.
2. **Hộp thư trong app** — luôn có, kể cả khi người dùng từ chối quyền push.
3. **Sao chép ra nhóm chat** — nút tạo sẵn đoạn văn bản gọn để dán vào Zalo/Messenger.

Kênh 1 và 2 đi cùng nhau: mọi thông báo **luôn** vào hộp thư, còn push chỉ là cách đánh thức người dùng khi họ không mở app. Từ chối quyền push thì vẫn thấy đủ trong hộp thư, không mất thông tin nào.

Kênh 3 **không phải** cách gửi thông báo — nó là đường lui cho những người chưa cài app, và chỉ dùng khi người nhận không có tài khoản trong hệ thống.

### 11.3 Lưu ý về nền tảng

- **iOS:** Web Push chỉ hoạt động khi PWA **đã được thêm vào màn hình chính** (Safari 16.4+). Onboarding phải có bước hướng dẫn "Thêm vào màn hình chính" cho người dùng iPhone, kèm minh họa.
- **Android/Chrome:** hoạt động bình thường sau khi cấp quyền.
- Không xin quyền thông báo ngay lúc mở app lần đầu. Xin **sau khi người dùng ghi nhận lần mua đầu tiên** — lúc đó họ đã hiểu giá trị và tỷ lệ đồng ý cao hơn nhiều.
- Tôn trọng giờ yên lặng ở phía backend, không phải phía client.

---

## 12. PWA & hoạt động offline

### 12.1 Cấu hình

- `vite-plugin-pwa` với `registerType: 'prompt'` → hiện `Notification` của Mantine khi có bản mới: *"Có phiên bản mới, tải lại?"*
- Manifest: `display: standalone`, icon maskable 192/512, `theme_color` theo màu chủ đạo, shortcut "Ghi nhận mua nước" vào thẳng sheet.
- Service worker: cache vỏ ứng dụng (app shell) theo chiến lược `CacheFirst`, gọi API theo `NetworkFirst` với dự phòng là cache.

### 12.2 Chiến lược dữ liệu

- **TanStack Query** + `persistQueryClient` lưu vào IndexedDB → mở app offline vẫn thấy trạng thái lần cuối.
- **PocketBase Realtime (SSE)** cho `purchases`, `water_state`, `memberships` → mọi người trong phòng thấy cập nhật tức thì.
- **Hàng đợi thao tác offline:** thao tác ghi được đưa vào hàng đợi trong IndexedDB, UI cập nhật lạc quan với nhãn *"chờ đồng bộ"*. Khi có mạng, gửi lại **theo đúng thứ tự**. Nếu server từ chối (ví dụ trùng bản ghi), hiện thông báo cho người dùng quyết định thay vì âm thầm bỏ qua.
- Mỗi thao tác ghi mang một `client_op_id` (UUID sinh ở client) → backend chống ghi trùng khi mạng chập chờn gửi lại nhiều lần.

---

## 13. Bảo mật & quyền

| Nguyên tắc | Cách thực hiện |
|---|---|
| Chỉ thành viên thấy dữ liệu phòng | API rule dựa trên `rooms.member_users` |
| Client không tự ghi sổ cái | `turn_ledger` create/update/delete rule = `null` |
| Không xóa cứng dữ liệu nghiệp vụ | Chỉ hủy mềm (`status = void`) + bút toán nghịch đảo |
| Mọi thao tác đều truy vết được | `activity_log` ghi actor, thời điểm, dữ liệu trước/sau |
| Mã mời không đoán được | 6 ký tự sinh ngẫu nhiên bằng crypto, có hạn dùng, đặt được số lần dùng tối đa |
| Chỉ admin làm việc nhạy cảm | Điều chỉnh lượt thủ công, xử lý phản đối, reset kỳ, xóa phòng |
| Riêng tư | Không thu thập vị trí, không danh bạ. Ảnh là tùy chọn |

---

## 14. Chỉ số thành công

| Chỉ số | Mục tiêu sau 1 tháng dùng thật |
|---|---|
| Tỷ lệ bình nước được ghi nhận | > 90% |
| Thời gian trung bình từ "báo hết" đến "đã mua" | < 12 giờ |
| Chênh lệch số bình giữa người mua nhiều nhất và ít nhất | ≤ 1 |
| Số lần bấm "Có gì đó không đúng" | < 1 lần/tháng/phòng |
| Tỷ lệ thành viên ảo được claim sau 2 tuần | > 60% |
| Phòng còn hoạt động sau 8 tuần | > 50% |

---

## 15. Lộ trình

### MVP — 2 đến 3 tuần

Đủ để một phòng thật dùng được và thấy giá trị.

- Xác thực bằng Google, tạo phòng, mã mời, thành viên ảo + claim
- Sổ cái lượt + thuật toán bù trừ + hàng chờ + màn hình "Vì sao?"
- Trang chủ, ghi nhận mua (gồm E1/E2/E3), lịch sử, danh sách thành viên
- PWA cài được, hoạt động offline ở mức đọc
- **Hộp thư trong app + Web Push cho `nudge`**, kèm giờ yên lặng
- Chưa có: thống kê, kho dự trữ

### v1.1 — thêm 2 tuần

- Các loại thông báo còn lại (`turn_assigned`, `purchase_recorded`, `needs_confirm`, `overdue`, `dispute`)
- Đặt lịch vắng mặt (E8/E10)
- Sửa / hủy / phản đối (E19/E20/E22)
- Hàng đợi ghi offline
- Thống kê cơ bản

### v1.2

- Kho bình dự trữ, bộ đếm vỏ (E6/E29)
- Nhắc dự đoán ngày hết
- Đổi lượt có xác nhận (E23)
- Tổng kết kỳ + chia sẻ ảnh bảng vàng
- Xuất CSV

### v2 — mở rộng

- Nhiều loại nước có trọng số khác nhau (E7)
- **Việc chung tổng quát**: đổ rác, quét nhà, mua giấy vệ sinh — cùng một cỗ máy sổ cái, chỉ khác nhãn. Đây là hướng mở rộng tự nhiên nhất và gần như không tốn thêm gì về kiến trúc
- Bot Zalo/Telegram cho người không muốn cài app
- Chế độ "xoay vòng cứng" cho phòng thích đơn giản

---

## 16. Rủi ro & câu hỏi mở

| Rủi ro | Mức độ | Cách giảm |
|---|---|---|
| **Người dùng quên ghi nhận** → app vô dụng | Cao | Ghi nhận 2 chạm; ai cũng ghi hộ được; nhắc khi bình chuyển sang "hết"; bất kỳ ai cũng sửa được |
| Thuật toán bị coi là "hộp đen" | Trung bình | Màn hình "Vì sao?" là tính năng P0, không phải tính năng phụ |
| Web Push trên iOS phức tạp | Trung bình | Hướng dẫn thêm vào màn hình chính; luôn có hộp thư trong app; nút sao chép ra nhóm chat |
| Phòng chỉ có 1 người cài app | Cao | Thành viên ảo là tính năng P0; claim sau vẫn giữ lịch sử |
| Quá nhiều tính năng làm app nặng nề | Trung bình | Mọi thứ ngoài "đến lượt ai" + "tôi đã mua" đều nằm sau một lớp chạm |
| Dữ liệu lệch do lỗi hook | Thấp | Sổ cái append-only + job kiểm tra bất biến hằng tuần + route `recalc` dựng lại từ sổ cái |

**Câu hỏi cần trả lời trước khi code:**

1. Có cần chế độ "xoay vòng cứng" ngay từ v1 cho các phòng thích đơn giản, hay để v2?
2. Cho phép thành viên thường sửa bản ghi của người khác không? (mặc định đề xuất: **không**, nhưng ai cũng phản đối được)
3. Có cần ảnh chứng minh không, hay chỉ làm tăng ma sát?
4. Đơn vị hiển thị nên là "bình" hay "lượt"? (đề xuất: **bình** — cụ thể và dễ hình dung hơn)

---

## Phụ lục A — Mã giả thuật toán

```ts
const UNIT = 720_720; // 1 lượt; BCNN(1..16)

/** Sinh bút toán cho một lần mua. Chạy trong hook backend, trong một transaction. */
function postPurchase(room: Room, p: Purchase): LedgerEntry[] {
  const entries: LedgerEntry[] = [];
  const total = UNIT * p.quantity;

  // (a) Đóng góp — chia đều nếu mua chung
  const credited = p.credited_to;              // mảng membership id
  const share = Math.floor(total / credited.length);
  let rem = total - share * credited.length;
  credited.forEach((m, i) => {
    entries.push({ membership: m, delta: share + (i < rem ? 1 : 0),
                   reason: 'contribution', purchase: p.id });
  });

  // (b) Nghĩa vụ — chia cho người đang uống nước TẠI THỜI ĐIỂM p.occurred_at
  const drinkers = activeDrinkersAt(room, p.occurred_at);   // loại unavailable, left
  const n = drinkers.length;
  if (n > 0) {
    const per = Math.floor(total / n);
    rem = total - per * n;                     // = 0 khi n ≤ 16
    const ranked = [...drinkers].sort(byBalanceAsc);
    ranked.forEach((m, i) => {
      entries.push({ membership: m.id, delta: -(per + (i < rem ? 1 : 0)),
                     reason: 'consumption', purchase: p.id });
    });
  }
  return entries;   // bất biến: tổng delta = 0
}

/** Chọn người tiếp theo. */
function nextBuyer(room: Room): Membership | null {
  // absences tới hạn đã được cron đổi thành status = 'unavailable' (§9.2)
  const c = room.memberships.filter(m => m.status === 'active');
  if (c.length === 0) return null;             // → cảnh báo cả phòng (E28)
  return c.sort((a, b) =>
      a.balance_units - b.balance_units                       // 1. ai nợ nhiều nhất
   || dateAsc(a.last_purchased_at, b.last_purchased_at)       // 2. ai lâu chưa mua
   || a.rotation_order - b.rotation_order                     // 3. thứ tự vòng
  )[0];
}

/** Hàng chờ dự đoán: mô phỏng trên bản sao trong bộ nhớ. */
function queue(room: Room, k = 3): Membership[] {
  const ghost = clone(room), out = [];
  for (let i = 0; i < k; i++) {
    const n = nextBuyer(ghost);
    if (!n) break;
    out.push(n);
    applySimulatedPurchase(ghost, n);
  }
  return out;
}

/** Hủy một lần mua: ghi nghịch đảo, không xóa gì. */
function voidPurchase(p: Purchase): LedgerEntry[] {
  return ledgerOf(p).map(e => ({ ...e, delta: -e.delta,
                                 reason: 'void_reversal', note: `hủy #${p.id}` }));
}
```

## Phụ lục B — Kết quả mô phỏng

Thuật toán đã được chạy qua 9 kịch bản trong `sim_rotation.py`. Các kết quả then chốt:

- Vòng cơ bản 3 người hội tụ đúng **An → Bình → Cường → An**.
- Kịch bản mua hộ tái hiện đúng bảng ở §4.4.
- Người `unavailable` không tích lũy nợ, quay lại là hòa.
- Thành viên mới vào giữa chừng hòa nhập trong 1 vòng, không bị thiệt cũng không được lợi.
- Mua chung, mua nhiều bình, hủy bản ghi đều giữ đúng bất biến **tổng = 0**.
- Chạy 40 bình với 4 người: mỗi người mua đúng **10 bình**, số dư cuối cùng của tất cả = **0** tuyệt đối, không trôi số.
