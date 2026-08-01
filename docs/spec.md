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
| M4 | Người tới lượt biết mình tới lượt | Thời gian từ lúc lượt chuyển sang một người đến lúc họ mở app |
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
| E6 | **Mua sớm** (bình chưa hết đã mua sẵn) | Lượt ghi nhận **ngay lúc mua**, không cần chờ bình cũ hết. App không đếm bình trong nhà nên không phân biệt "mua để dùng ngay" với "mua để dành" |
| E7 | **Nhiều loại nước** (bình 20L + thùng lavie nhỏ) | v1: chỉ 1 loại. v2: mỗi loại có `weight` riêng (bình 20L = 1.0 lượt, thùng nhỏ = 0.3 lượt) |

### 5.2 Nhóm: vắng mặt & thành viên

| # | Tình huống | Cách xử lý |
|---|---|---|
| E8 | **Vắng mặt dài ngày** (về quê, thực tập, nghỉ hè) — không uống nước ở phòng | Trạng thái **`unavailable`**: loại khỏi hàng chờ **và** không tính nghĩa vụ. Quay lại là hòa, không nợ gì |
| E9 | **Có mặt nhưng không đi mua được** (ốm, thi cử, gãy chân) | *Không có trạng thái riêng.* Người đó cứ để `active`, hệ thống vẫn xếp lượt, và họ dùng E2 để nhờ người khác khiêng giùm — lượt vẫn tính cho họ. Đánh dấu `unavailable` trong trường hợp này sẽ cho họ uống nước không phải đóng góp |
| E11 | **Thành viên mới vào giữa chừng** | Điểm cân bằng khởi tạo = 0, chỉ chịu nghĩa vụ từ các bình mua **sau khi** vào. Chèn cuối `rotation_order` |
| E12 | **Thành viên rời phòng khi đang nợ lượt** | Rời phòng **không đụng vào sổ cái**: phần thiếu ở nguyên đó, lịch sử ở nguyên đó, không ai mất dữ liệu. Hộp thoại xác nhận phải nói thẳng ba điều — sẽ không xem được phòng nữa trừ khi được mời lại; lịch sử ở lại phòng; và nếu đang thiếu thì nói rõ thiếu bao nhiêu. Người cuối cùng rời thì phòng được đóng lại.<br>Ba lựa chọn xử lý nợ (xóa / giữ / chuyển cho người thay) là việc của admin **sau đó**, bằng điều chỉnh lượt thủ công — không nhét vào luồng rời phòng, vì người đang muốn đi không nên bị chặn lại chờ admin quyết |
| E13 | **Thành viên chưa cài app** (thành viên ảo) | Admin tạo chỉ với tên. Sau này người đó cài app, quét mã mời và **"Nhận là tôi"** → gắn `user` vào `membership`, giữ nguyên toàn bộ lịch sử |
| E14 | **Khách ở nhờ** | *Không xử lý trong hệ thống.* Khách không được tạo thành viên; thành viên nào đón khách thì tự thu xếp với khách bên ngoài app |
| E16 | **Admin rời phòng** | **Không chặn.** Admin cuối cùng rời đi thì người vào phòng sớm nhất trong số còn lại được nâng quyền tự động — và phải là người **đã có tài khoản**, nâng quyền cho một thành viên ảo là để phòng không còn ai quản trị được. Bắt chuyển quyền trước khi rời nghe có vẻ chặt chẽ, nhưng nó biến "tôi chuyển nhà" thành một thủ tục có thể bế tắc nếu không ai chịu nhận |
| E17 | **Đổi thứ tự vòng** | Kéo thả để sắp lại thứ tự. Không ảnh hưởng điểm cân bằng, chỉ đổi tiêu chí phá hòa thứ 3.<br>⏳ **Còn dở trong sprint 1:** hiện là hai nút ↑↓, kéo thả làm nốt trong sprint này |

### 5.3 Nhóm: sai sót & tranh chấp

| # | Tình huống | Cách xử lý |
|---|---|---|
| E19 | **Ghi nhầm người mua** | Sửa trong 15 phút bởi người tạo; sau đó cần admin. Cơ chế: **hủy bản ghi cũ + tạo bản ghi mới**, không sửa đè |
| E20 | **Hủy một lần mua** | Không xóa dòng nào. Ghi các bút toán nghịch đảo, bản ghi chuyển `status = void` và vẫn hiện trong lịch sử với dấu gạch ngang |
| E21 | **Ghi muộn / ghi lùi ngày** | Chọn ngày giờ trong quá khứ. Nghĩa vụ được chia theo **danh sách người có mặt tại thời điểm đó** |
| E22 | **Tranh chấp "tôi không mua đâu"** | Ghi hộ người khác thì bản ghi vào `pending` và **người được ghi công được hỏi ngay**. Họ bấm "Đúng rồi" → `confirmed`; bấm "Không phải tôi" → `disputed`. Không trả lời thì sau `autoConfirmHours` hệ thống tự xác nhận — im lặng là đồng ý, vì đa số bản ghi ghi hộ là đúng và bắt xác nhận từng lần sẽ biến app thành việc vặt.<br>**Người ghi không tự xác nhận được, kể cả khi họ là admin.** Người tạo phòng gần như luôn là admin, cho phép ở đó là giết cả cơ chế.<br>Bất kỳ thành viên nào cũng bấm được **"Có gì đó không đúng"** trên một bản ghi bất kỳ → `disputed`, admin nhận thông báo, bút toán bị treo. Không đòi lý do: nút này là lối thoát nhanh, bắt gõ thêm một ô text là dựng rào ngay trên con đường trung thực |
| E23 | **Đổi lượt cho nhau** | A đề nghị đổi lượt với B → B nhận thông báo, phải **đồng ý** → sinh cặp bút toán `A +1, B −1` với lý do "đổi lượt". Không cho đổi đơn phương |
| E24 | **Nghi ngờ thuật toán sai** | Màn hình "Vì sao?" (§4.6) + xuất toàn bộ sổ cái ra CSV để cả phòng cùng soi |
| E25 | **Reset đầu học kỳ** | Chức năng "Bắt đầu kỳ mới": chốt sổ, lưu bản tổng kết kỳ cũ, đưa mọi điểm cân bằng về 0 |

### 5.4 Nhóm: vận hành & kỹ thuật

| # | Tình huống | Cách xử lý |
|---|---|---|
| E26 | **Mất mạng khi ghi nhận** | Hàng đợi offline: lưu thao tác vào IndexedDB, UI hiển thị lạc quan với nhãn "chờ đồng bộ", tự gửi lại khi có mạng |
| E27 | **Lượt chuyển sang bạn lúc 2 giờ sáng** | **Giờ yên lặng** (đề xuất 22:00–07:00): thông báo bị hoãn tới sáng. Đặt theo tài khoản chứ không theo phòng — đây là giờ ngủ của bạn, không phải luật của phòng |
| E28 | **Không ai đủ điều kiện mua** (tất cả đang vắng mặt) | Hiện cảnh báo cho cả phòng: *"Không ai đang rảnh để mua. Ai giúp được thì bấm Tôi mua bình này."* Người tình nguyện được ghi công bình thường |
| E30 | **Một người ở nhiều phòng** (phòng trọ + phòng lab) | Chuyển phòng nhanh ở thanh trên cùng. Thông báo có gắn tên phòng.<br>⚠️ **Bản hiện tại chưa làm:** mỗi tài khoản chỉ giữ một phòng. Luật này gác ở **cả hai lối vào** — không tạo được phòng thứ hai, và mở link mời sang phòng khác thì gặp màn hỏi lại (xem E34). Gỡ ràng buộc là điều kiện tiên quyết của E30 |
| E34 | **Đang ở phòng này, được mời sang phòng khác** | Màn "Bạn đã có phòng rồi" nói rõ vào phòng mới nghĩa là rời phòng cũ, kèm đúng những gì mất đi, rồi cho hai lựa chọn: **Chuyển sang** hoặc **Từ chối, ở lại**. Chọn chuyển thì rời phòng cũ và vào phòng mới nằm trong **cùng một transaction** — đứt mạng giữa chừng không được để người dùng vừa mất phòng cũ vừa chưa vào phòng mới |
| E33 | **Mở link phòng mình không thuộc** (bạn gửi nhầm, hoặc vừa bị cho ra khỏi phòng) | Đưa về màn Bắt đầu kèm một câu nói rõ vì sao. **Không được vẽ ra một phòng rỗng** — người dùng sẽ tưởng phòng bị mất dữ liệu. Câu cảnh báo chỉ hiện một lần, không dính lại sau khi tải lại trang |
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

### P2 — làm sau

- Đổi lượt cho nhau có xác nhận hai chiều.
- Tổng kết kỳ, chia sẻ ảnh "bảng vàng" ra nhóm chat.
- Ghi chú giá tham khảo, đổi đại lý.

---

## 7. Luồng nghiệp vụ chính

### 7.1 Vòng đời một lần mua

App **không theo dõi trong bình còn bao nhiêu nước**. Ai thấy hết thì đi mua, rồi ghi nhận — hệ thống chỉ lo phần chia lượt cho công bằng. Bỏ hẳn việc quản lý mực nước, kho bình dự trữ và vỏ bình: đó là thứ phải có người cập nhật thủ công, mà không ai chịu cập nhật thì số liệu sai còn tệ hơn không có.

```
                              GHI NHẬN LẦN MUA
                                     │
                     ┌───────────────┴───────────────┐
                     ▼                               ▼
              tính cho chính mình            tính cho người khác
                     │                               │
                     │                        (chờ người đó xác nhận)
                     │                               │
                     │              ┌────────────────┼───────────────┐
                     │              ▼                ▼               ▼
                     │         họ xác nhận    quá hạn, tự xác nhận  bị phản đối
                     │              │                │               │
                     └──────────────┴────────┬───────┘               ▼
                                             ▼                  admin xử lý
                                    BÚT TOÁN VÀO SỔ CÁI          (sửa/hủy)
                                             │
                                             ▼
                                    HÀNG CHỜ CẬP NHẬT
                                             │
                                    báo cho cả phòng
```

### 7.2 Ghi nhận một lần mua (luồng chính, 2 chạm)

1. Màn hình chính → nút lớn **"Tôi vừa mua nước"**.
2. Bottom sheet mở ra với mọi thứ đã điền sẵn thông minh:
   - Người được tính lượt: **mặc định = tôi**
   - Số lượng: **1**
   - Thời điểm: **bây giờ**
3. Chạm **Xong**. → Hoàn tất.

Các tùy chọn nâng cao (mua hộ, mua chung, lùi ngày, ghi chú) nằm sau một dòng **"Tùy chọn khác"** thu gọn — không cản đường luồng 2 chạm.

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
5. Nhận **mã phòng 6 ký tự**. Ba cách mời, gom vào một chỗ vì chúng phục vụ ba tình huống khác nhau chứ không phải ba nút giống nhau:
   - **Link** — dán vào nhóm chat. Đây là đường chính.
   - **QR** — hai máy đặt cạnh nhau, không chung nhóm chat nào.
   - **Mã 6 ký tự** — đọc bằng miệng khi hai đường trên đều không tiện.
6. Người khác mở link → đăng nhập → chọn **"Tôi là ai trong danh sách này?"** → gắn tài khoản vào thành viên ảo.

Cùng một khối mời đó xuất hiện ở cả bước cuối luồng tạo phòng lẫn màn Cài đặt — mời người thứ tư sau ba tháng cũng phải dễ như lúc mới lập phòng.

Bước 6 là chi tiết quan trọng: nó giữ nguyên lịch sử đã ghi hộ, và làm cho app hữu ích **ngay từ ngày đầu** dù chỉ một người cài.

Chưa đăng nhập mà mở link mời thì bị đưa qua màn đăng nhập rồi **quay lại đúng link đó**, không rơi về trang chủ — người được mời không phải đi tìm lại tin nhắn.

### 7.4 Xử lý phản đối

1. Bất kỳ ai bấm "Có gì đó không đúng" trên một bản ghi.
2. Bản ghi → `disputed`, bút toán bị treo (không tính vào điểm cân bằng).
3. Admin của phòng nhận thông báo.
4. Admin chọn **Giữ nguyên** (→ `confirmed`, bút toán được tính lại) hoặc **Hủy** (→ `void` kèm lý do). "Sửa" không phải một hành động riêng: E19 đã chốt là hủy bản ghi cũ rồi ghi bản mới, không sửa đè.

**Treo bút toán làm thế nào.** Không ghi bút toán đảo, mà **loại bút toán của bản ghi đang tranh chấp ra khỏi phép cộng điểm cân bằng**. Sổ cái vẫn append-only, không dòng nào bị xoá, tổng theo phòng vẫn = 0.

Hệ quả phải nhớ: điểm cân bằng lưu trên `memberships` bằng tổng những bút toán **chưa bị treo**, chứ không phải tổng mọi dòng trong sổ cái. Job đối chiếu cache ở §9.2 phải dùng đúng phép cộng đó.

Vì sao không treo bằng bút toán đảo: khi admin quyết **Hủy**, luồng hủy sẽ ghi bút toán đảo lần nữa và số bị trừ hai lần. Cái bẫy đó không có gì cảnh báo, và nó chỉ lộ ra ở đúng chuỗi phản-đối-rồi-hủy.

---

## 8. Mô hình dữ liệu PocketBase

### 8.1 Sơ đồ quan hệ

```
users (auth)
  └─< memberships >─ rooms
                       ├─< purchases ─< turn_ledger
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
| `quiet_hours` | json | `{ from: "22:00", to: "07:00", enabled: true }`. Thiếu `from`/`to` hoặc `enabled: false` = không có giờ yên lặng |
| `notification_prefs` | json | Công tắc từng loại thông báo, `{ purchaseRecorded: false }`. Thiếu khóa = bật |

#### `rooms`

| Field | Type | Ghi chú |
|---|---|---|
| `name` | text, required | |
| `code` | text, unique, 6 ký tự | Mã tham gia |
| `owner` | relation → users | |
| `member_users` | relation → users, multiple | **Denormalize** để viết API rule đơn giản và nhanh |
| `settings` | json | Xem §8.3 |
| `status` | select | `active` / `archived`. `archived` = người cuối cùng đã rời |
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
| `purchase_count` | number | Cache số lần mua, dùng cho màn hình "Vì sao?" |
| `last_purchased_at` | date | Cache, dùng cho tiêu chí phá hòa thứ 2 |
| `joined_at` / `left_at` | date | |

> Ba trường `balance_units`, `purchase_count`, `last_purchased_at` là **bản sao để đọc nhanh**. Nguồn sự thật luôn là `turn_ledger`. Có một job kiểm tra định kỳ đối chiếu cache với sổ cái (§9.3).

#### `purchases`

| Field | Type | Ghi chú |
|---|---|---|
| `room` | relation → rooms | |
| `credited_to` | relation → memberships, **multiple** | Nhiều = mua chung, chia đều lượt |
| `fulfilled_by` | relation → memberships, nullable | Người thực tế đi mua nếu khác |
| `quantity` | number, min 1 | Số bình |
| `occurred_at` | date | Cho phép lùi ngày |
| `note` | text | |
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

#### `notifications`

Hộp thư trong app. Mọi thông báo đều vào đây trước, push chỉ là cách đánh thức người dùng ở ngoài app (§11.2).

| Field | Type | Ghi chú |
|---|---|---|
| `room` | relation → rooms, cascade delete | |
| `recipient` | relation → memberships | Người nhận |
| `actor` | relation → memberships, nullable | Người gây ra, để hiện "An huých bạn" |
| `type` | select | Các loại ở §11.1 |
| `title` / `body` | text | Nội dung đã dựng sẵn ở backend, client chỉ hiển thị. Với `nudge`, `body` là câu nhắn người huých tự viết |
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
  "reminderOverdueHours": 24,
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

// memberships, purchases, activity_log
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
| `OnRecordCreateExecute("purchases")` | Sinh bút toán đóng góp + nghĩa vụ; cập nhật cache trên `memberships`; ghi `activity_log`. Phải là `*Execute` chứ không phải `*AfterCreateSuccess`: hook "after success" chạy sau khi transaction đã commit, ghi sổ cái hỏng là bất biến vỡ mà không có đường lùi |
| `OnRecordAfterCreateSuccess("purchases")` | Báo cho cả phòng biết vừa có người mua. Đặt ở đây chứ không trong transaction: gửi thông báo hỏng không được phép kéo theo lần mua |
| `OnRecordUpdateRequest("purchases")` | Chặn sửa ngoài `editWindowMinutes` nếu không phải admin. Khi chuyển sang `void` → sinh bút toán nghịch đảo |
| `OnRecordAfterCreateSuccess("memberships")` | Đồng bộ `rooms.member_users`; đặt `rotation_order` cuối danh sách |
| `OnRecordAfterUpdateSuccess("memberships")` | Khi `status` đổi → tính lại hàng chờ, gửi thông báo nếu người tới lượt thay đổi |
| Custom route `GET /api/rooms/:id/next` | Trả về hàng chờ đã tính + phần giải thích cho màn hình "Vì sao?" |
| Custom route `POST /api/rooms/:id/recalc` | Dựng lại toàn bộ cache từ sổ cái. Dùng khi nghi ngờ lệch dữ liệu |
| Custom route `POST /api/invites/:code/claim` | Nhận một thành viên ảo về tài khoản của mình |

### 9.2 Cron

| Lịch | Việc làm |
|---|---|
| Mỗi giờ | Tự xác nhận các `purchase` ở `pending` quá `autoConfirmHours` |
| 08:00 hằng ngày | Nhắc người tới lượt nếu đã tới lượt quá `reminderOverdueHours` mà chưa ai mua |
| Mỗi 5 phút | Đẩy những thông báo bị hoãn qua giờ yên lặng và nay đã tới hạn |
| 03:00 Chủ nhật | Kiểm tra bất biến `SUM(delta_units) = 0` mỗi phòng; đối chiếu cache vs sổ cái **trừ bút toán đang bị treo** (§7.4); ghi cảnh báo nếu lệch |

---

## 10. Thiết kế giao diện (Mantine)

### 10.1 Bố cục

`AppShell` với `header` (tên phòng + chuyển phòng + chuông thông báo) và điều hướng:

- **Mobile:** thanh dưới cố định 4 mục — Trang chủ · Lịch sử · Thành viên · Cài đặt.
  Mantine chưa có bottom nav sẵn → dựng bằng `Paper` cố định + `Group` + `UnstyledButton`, có `env(safe-area-inset-bottom)`.
- **Desktop:** `AppShell.Navbar` bên trái.

**Phòng nằm trong đường dẫn**, nên mọi link đều chia sẻ được và nút back của trình duyệt chạy đúng. Mở app ở đường dẫn gốc thì vào lại **phòng bạn mở gần nhất trên chính máy đó** — không phải phòng nào vừa có người sửa tên. Mốc này nhớ theo từng máy, và luôn được đối chiếu lại với danh sách phòng thật: đã rời phòng đó rồi thì rơi về phòng còn lại.

### 10.2 Màn hình

#### 0. Đăng nhập

Một nút **"Tiếp tục với Google"**, không có gì khác. Không mật khẩu, không email xác thực, không luồng quên mật khẩu (§7.3).

Mở link mời trong lúc chưa đăng nhập thì đi qua màn này rồi **quay lại đúng link đó**, không rơi về trang chủ — người được mời không phải đi tìm lại tin nhắn.

#### 1. Trang chủ — màn hình quan trọng nhất

Người dùng phải trả lời được câu hỏi của mình mà **không cần cuộn**.

```
┌────────────────────────────────────┐
│  Phòng 305 B3            🔔        │
├────────────────────────────────────┤
│                                    │
│   ┌────────────────────────────┐   │
│   │ ⚠ Bản ghi của Kiên đang treo│   │  ← chỉ admin, chỉ khi có
│   └────────────────────────────┘   │
│                                    │
│   ┌────────────────────────────┐   │
│   │ CHỜ BẠN XÁC NHẬN           │   │  ← chỉ khi có người ghi hộ bạn
│   │ Bình ghi bạn đã mua 2 bình │   │
│   │ [Đúng rồi] [Không phải tôi]│   │
│   └────────────────────────────┘   │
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
│                                    │
│   ─── Gần đây ───                  │
│   Cường mua 1 bình · hôm qua       │
│   An mua 1 bình · 5 ngày trước     │
└────────────────────────────────────┘
```

Component Mantine: `Card` + `ThemeIcon`, `Button size="xl"`, `Avatar.Group`, `Timeline`, `Badge`.

Hai khối trên cùng **chỉ hiện khi có việc**, và cố ý đứng trước cả câu trả lời "tới lượt ai":

- **Chờ bạn xác nhận** — có người ghi hộ bạn một lần mua. Im lặng ở đây cũng là một câu trả lời (sau vài giờ hệ thống tự tính là đúng), nên nó phải nằm chỗ dễ thấy nhất chứ không giấu trong hộp thư. Xem E22.
- **Nhắc bản ghi đang treo** — chỉ admin thấy, khi phòng còn bản ghi bị phản đối chưa xử. Nói rõ hậu quả: bản ghi treo không được tính vào điểm cân bằng nên thứ tự lượt đang thiếu phần đó. Xem §7.4.

#### 2. Sheet "Ghi nhận lần mua"

`Drawer position="bottom"` trên mobile / `Modal` trên desktop.

- `Avatar.Group` chọn người được tính lượt (mặc định = tôi, chạm để đổi, chạm nhiều người = mua chung)
- `NumberInput` số lượng, mặc định 1
- Ghi hộ người khác thì hiện một câu nói rõ ai được tính lượt và rằng người đó sẽ được hỏi xác nhận — **không** phải ba lựa chọn radio, mockup đã cắt khối đó
- `Spoiler` "Tùy chọn khác": `DateTimePicker` lùi ngày, `Textarea` ghi chú

#### 3. Lịch sử

`Timeline` nhóm theo tháng. Mỗi dòng: tên người được ghi công, số bình, thời điểm, và ai ghi hộ nếu người ghi khác người được tính lượt.

Trạng thái nói bằng chữ chứ không bằng kiểu viền — viền nét đứt không ai đoán ra nghĩa:

| Trạng thái | Dòng hiện thế nào |
|---|---|
| `pending` | Huy hiệu "chờ xác nhận" |
| `disputed` | Huy hiệu đỏ "bị phản đối", kèm dòng "đang treo, chờ admin xem" |
| `void` | Gạch ngang mờ, kèm lý do hủy |

Hành động nằm trong menu **⋯** ở cuối dòng. *(Sprint 2: thêm vuốt sang trái làm lối tắt — giữ menu ⋯ bên cạnh, vì vuốt là cử chỉ ẩn, ai không biết nó tồn tại thì vẫn phải có đường khác.)*

| Mục | Ai thấy |
|---|---|
| **Có gì đó không đúng** | Mọi thành viên, trên bản ghi chưa bị phản đối |
| **Giữ nguyên bản ghi** | Chỉ admin, và chỉ trên bản ghi đang bị phản đối (§7.4) |
| **Hủy bản ghi** | Mọi thành viên; server quyết cho phép hay không theo E19 |

**Không có mục "Sửa"** — E19 đã chốt cơ chế là hủy bản ghi cũ rồi ghi bản mới, không sửa đè.

Có `Chip.Group` lọc theo người và `Switch` "hiện cả bản ghi đã hủy". Cùng một dòng này dùng lại ở khối "Gần đây" của Trang chủ: ghi nhầm hay được phát hiện ngay lúc vừa bấm, lúc đó người dùng đang ở Trang chủ chứ không phải màn Lịch sử.

#### 4. Thành viên

Danh sách với thanh cân bằng trực quan:

```
An      ████████░░  4 bình   đúng phần
Bình    █████░░░░░  2 bình   thiếu 1 bình   [Tới lượt]
Cường   ██████████  5 bình   dư 1 bình      (đang về quê)
Dung    ███░░░░░░░  1 bình   mới vào 12/07
```

Đổi thứ tự vòng bằng kéo thả (E17) — ⏳ hiện tạm là hai nút ↑↓, kéo thả làm nốt trong sprint 1.

Mỗi người có công tắc **đang uống / đang vắng**: vắng thì loại khỏi hàng chờ và không tính nghĩa vụ, quay lại là hòa (E8). Bật tắt bằng tay, cả phòng ai cũng thấy.

⏳ **Chưa có:** điều chỉnh lượt thủ công cho admin, và cho một người rời phòng. Hiện chỉ tự rời được ở màn Cài đặt.

#### 4b. Hộp thư — chuông ở thanh trên cùng

Có mặt trên **mọi trang trong phòng**, kèm số thư chưa đọc. Chạm mở ra danh sách, chạm một thư là đánh dấu đã đọc.

Đây là nơi **không bao giờ mất thông tin**: mọi thông báo đều vào đây trước, kể cả khi người dùng từ chối quyền thông báo đẩy hoặc đang trong giờ yên lặng (§11.2). Hộp thư của ai người nấy đọc — cùng phòng cũng không xem được của nhau.

#### 5. "Vì sao đến lượt X?"

`Modal` theo mẫu ở §4.6: biểu đồ cột số bình, các dòng lý do bằng tiếng Việt tự nhiên, link tới các bản ghi liên quan, nút "Báo sai".

#### 6. Cài đặt

Màn này trộn hai thứ khác hẳn nhau — luật của phòng và cài đặt của riêng bạn — nên phải tách khối và **gọi tên rõ ràng**, không thì admin sẽ tưởng mình đang đặt giờ ngủ cho cả nhà.

| Khối | Ai sửa được | Nội dung |
|---|---|---|
| **Phòng** | chỉ admin | Tên phòng · mã mời (chạm để sao chép, kèm nút **Mời** mở khối QR + link ở §7.3) · gọi thứ phải mua là gì |
| **Luật chơi** | chỉ admin | Sửa hoặc hủy được trong bao lâu · thời gian tự xác nhận |
| **Thông báo của bạn** | chính bạn | Báo khi người khác mua nước · giờ yên lặng · trạng thái quyền thông báo trên máy này |
| **Phiên bản** | ai cũng được | Kiểm tra xem có bản mới không |
| **Rời phòng** | chính bạn | Rời khỏi phòng này |

Khối Phòng và Luật chơi có nút **Lưu**; hai khối cá nhân **lưu ngay khi gạt**, vì đó là lựa chọn của riêng người dùng, không ai phải duyệt.

**Thông báo của bạn.** Hai công tắc này theo *tài khoản*, không theo phòng — đổi ở đây là đổi cho mọi phòng bạn tham gia. Không hiện công tắc cho loại thông báo mà hệ thống chưa thật sự gửi: một công tắc bấm không chạy còn tệ hơn không có, vì người dùng bật xong rồi tin là đã bật.

Kèm một dòng nói thẳng máy này có đang nhận được thông báo đẩy không, và mỗi trạng thái chỉ đưa ra thứ thật sự làm được ở trạng thái đó:

| Tình trạng | App làm gì |
|---|---|
| Chưa từng hỏi, hoặc đã bấm "Để sau" | Nút **Bật thông báo trên máy này** |
| Đang bật | Một dòng xác nhận, không có nút nào |
| Người dùng đã bấm Chặn trên hộp thoại trình duyệt | Chỉ đường vào cài đặt trình duyệt — app **không mở lại được** hộp thoại đó, nên không vẽ nút giả vờ mở được |
| Trình duyệt không hỗ trợ | Nói rõ; trên iPhone kèm hướng dẫn Thêm vào Màn hình chính |

Ở cả bốn tình trạng, hai công tắc trên vẫn có tác dụng — chúng điều khiển hộp thư trong app, không chỉ điều khiển push.

**Phiên bản.** App tự dò bản mới **mỗi lần nạp lại trang**, không dò theo giờ. Người mở app suốt cả tuần không đóng sẽ không bao giờ thấy dải "Có phiên bản mới". Nút **Kiểm tra** lấp đúng chỗ đó: nó là cách chủ động duy nhất, dùng khi ai đó đang gặp lỗi và được bảo "cập nhật đi". Nút chỉ đánh thức việc dò, không tự nạp lại — quyết định nạp lại vẫn là của người dùng.

**Rời phòng.** Xem E12 và E16.

**Chưa có, xếp sprint 2:** Bắt đầu kỳ mới (chốt sổ, đưa điểm cân bằng về 0) · Xuất CSV · Xóa phòng. Màn Cài đặt hiện nói thẳng ba mục này chưa làm thay vì vẽ nút bấm không chạy — người dùng bật một công tắc rồi tin là đã bật còn tệ hơn không có công tắc.

#### 7. Onboarding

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

Bốn loại không đánh dấu ⏳ là những loại app **đang thật sự gửi**. Hai loại còn lại đã thiết kế nhưng chưa nối — ghi rõ ở đây để không ai đọc bảng này rồi tưởng app đã tự nhắc khi tới lượt.

| Loại | Gửi cho | Nội dung mẫu |
|---|---|---|
| `turn_assigned` | Người tới lượt | "Tới lượt bạn mua nước rồi 💧" — ⏳ **chưa gửi**, xếp sprint 2 |
| `purchase_recorded` | Cả phòng trừ người ghi | "Cường vừa mua 1 bình 20L" / "Cảm ơn Cường 💧". Ghi công theo `credited_to`, không theo `created_by`. Tắt được ở Cài đặt bằng `notification_prefs.purchaseRecorded` |
| `needs_confirm` | Người được tính lượt (nếu người khác ghi hộ) | "An ghi nhận bạn đã mua 1 bình. Đúng không?" |
| `overdue` | Người tới lượt | "Tới lượt bạn từ hôm qua rồi 😅" — ⏳ **chưa gửi**, xếp sprint 2 |
| `nudge` | Người tới lượt | "An huých bạn một cái 👋" — vào hộp thư và đẩy push, **không** phải mở khay chia sẻ để người gửi tự dán vào nhóm chat. Người huých **sửa được câu nhắn kèm** trước khi gửi; để trống thì dùng câu mặc định |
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
- **Giờ yên lặng và công tắc loại thông báo là hai thứ khác nhau.** Giờ yên lặng nghĩa là "để lát nữa": thư vẫn vào hộp thư ngay, chỉ hoãn push tới hết khoảng. Tắt công tắc nghĩa là "đừng báo": không ghi thư nào cả — nếu vẫn ghi thì chuông vẫn đỏ và công tắc trông như hỏng.

---

## 12. PWA & hoạt động offline

### 12.1 Cấu hình

- `vite-plugin-pwa` với `registerType: 'prompt'` → hiện dải *"Có phiên bản mới, tải lại?"*. Dải chỉ xuất hiện khi **nạp lại trang** hoặc khi người dùng bấm Kiểm tra ở Cài đặt — không có bộ đếm giờ nào tự dò. Chuyển tab trong app không tính là nạp lại trang.
- Manifest: `display: standalone`, icon maskable 192/512, `theme_color` theo màu chủ đạo, shortcut "Ghi nhận mua nước" vào thẳng sheet.
- Service worker: cache vỏ ứng dụng (app shell) theo chiến lược `CacheFirst`, gọi API theo `NetworkFirst` với dự phòng là cache.

### 12.2 Chiến lược dữ liệu

- **TanStack Query** + `persistQueryClient` lưu vào IndexedDB → mở app offline vẫn thấy trạng thái lần cuối.
- **PocketBase Realtime (SSE)** cho `purchases` và `memberships` → mọi người trong phòng thấy cập nhật tức thì.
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
- **Hộp thư trong app + Web Push** cho `nudge` và `purchase_recorded`, kèm giờ yên lặng và công tắc tắt từng loại
- Hủy bản ghi ghi nhầm (E20), xác nhận và phản đối ghi hộ (E22), rời phòng (E12/E16)
- Cài đặt: luật phòng, thông báo cá nhân, kiểm tra bản cập nhật
- **Còn dở trong sprint 1:** kéo thả sắp thứ tự vòng (E17) — hiện là hai nút ↑↓

### Sprint 2 — đang cân nhắc

- Báo khi tới lượt bạn (`turn_assigned`) và nhắc khi quá hạn (`overdue`)
- **Bắt đầu kỳ mới** — chốt sổ, đưa điểm cân bằng về 0
- **Xuất CSV** toàn bộ lịch sử
- **Xóa phòng**
- Vuốt sang trái ở màn Lịch sử làm lối tắt cho hành động
- Một tài khoản giữ nhiều phòng + bộ chuyển phòng (E30)
- Điều chỉnh lượt thủ công cho admin, gồm ba lựa chọn xử lý nợ khi có người rời phòng (E12)

### Sau nữa

- Đổi lượt có xác nhận hai chiều (E23)
- Hàng đợi ghi offline
- Tổng kết kỳ + chia sẻ ảnh bảng vàng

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

## Phụ lục A — Sơ đồ thuật toán

Bốn sơ đồ dưới đây mô tả toàn bộ phần tính lượt. Đọc được mà không cần biết lập trình — mọi con số kỹ thuật đã nằm ở §4.

> Bản cài đặt thật là `backend/internal/ledger`. Sơ đồ ở đây vẽ theo đúng mã đó; lệch nhau thì mã đúng, sơ đồ sai.

### A.1 Ghi nhận một lần mua

Mỗi lần mua sinh ra hai vế đối nhau: **cộng công** cho người bỏ tiền, **trừ nợ** cho người uống nước. Hai vế luôn bằng nhau, nên sổ cái của cả phòng cộng lại luôn bằng 0.

```mermaid
flowchart TD
    start(["Có người bấm Ghi nhận đã mua"]) --> given[/"Ai được ghi công, và mua mấy bình"/]
    given --> ok{"Có ít nhất một người<br>và ít nhất một bình?"}
    ok -- Không --> nope(["Không ghi gì cả"])
    ok -- Có --> credit["CỘNG CÔNG<br>chia đều số bình cho những người được ghi công"]
    credit --> drink{"Trong phòng còn ai<br>đang uống nước không?"}
    drink -- "Còn" --> debt["TRỪ NỢ<br>chia đều số bình cho những người đang uống nước"]
    drink -- "Không, cả phòng đang vắng" --> self["TRỪ NỢ vào chính người vừa mua"]
    debt --> out[/"Các dòng bút toán, ghi thêm vào sổ cái"/]
    self --> out
    out --> done(["Xong"])
```

Ba điều dễ bỏ sót ở sơ đồ này:

- **Cộng công không loại ai.** Người đang vắng mặt mà tạt về mua một bình vẫn được ghi công đủ. Chỉ vế trừ nợ mới bỏ qua người vắng.
- **Chia luôn chẵn.** Phòng từ 16 người trở xuống chia không bao giờ dư — xem §4.3. Phòng đông hơn thì phần lẻ được phát cho người đang thiếu nhiều nhất.
- **Nhánh "cả phòng đang vắng"** tồn tại để tổng sổ cái không bao giờ khác 0. Không có nhánh này, một lần mua lúc cả nhà đi vắng sẽ cộng mà không trừ.

### A.2 Chọn người tới lượt

```mermaid
flowchart TD
    start(["Cần biết đến lượt ai"]) --> filter["Lấy danh sách những người đang ở phòng,<br>bỏ người vắng mặt và người đã rời"]
    filter --> any{"Còn ai trong danh sách?"}
    any -- "Không còn ai" --> none(["Báo cả phòng: lúc này không ai đủ điều kiện mua"])
    any -- "Còn" --> sort["Xếp hàng theo ba tiêu chí, ưu tiên từ trên xuống:<br>1 — ai đang thiếu nhiều nhất<br>2 — ai lâu chưa mua nhất<br>3 — thứ tự vòng do phòng tự đặt"]
    sort --> pick["Lấy người đứng đầu hàng"]
    pick --> reason["Ghi lại tiêu chí nào đã tách họ<br>khỏi người đứng thứ hai"]
    reason --> out[/"Người tới lượt, kèm lý do được chọn"/]
    out --> done(["Xong"])
```

Ô "ghi lại tiêu chí" không thừa. Lý do đi ra cùng tên người, để màn **"Vì sao đến lượt X?"** (§4.6) đọc lại đúng thứ vừa xảy ra thay vì tự suy đoán — suy đoán lại là mở đường cho lời giải thích lệch khỏi kết quả thật. Bốn lý do có thể xảy ra:

| Người đứng đầu hơn người thứ hai ở đâu | Câu app nói với người dùng |
|---|---|
| Đang thiếu nhiều hơn | *đang thiếu nhiều nhất phòng* |
| Thiếu bằng nhau, nhưng lâu chưa mua hơn | *lâu nhất chưa tới lượt* |
| Hòa cả hai tiêu chí trên | *theo thứ tự vòng phòng tự đặt* |
| Không có người thứ hai để so | *không còn ai khác đủ điều kiện* |

### A.3 Hàng chờ dự đoán

Màn hình chính hiện "sắp tới lượt ai" cho vài người kế tiếp. Không ai mua thật cả — app chỉ diễn thử trên một bản nháp.

```mermaid
flowchart TD
    start(["Muốn biết ba người mua kế tiếp"]) --> copy["Chép ra một bản nháp của phòng,<br>số liệu thật không bị đụng tới"]
    copy --> enough{"Đã đủ ba người chưa?"}
    enough -- "Đủ rồi" --> out[/"Hàng chờ dự đoán"/]
    enough -- "Chưa" --> pick[["Chọn người tới lượt — xem A.2"]]
    pick --> found{"Có chọn được ai không?"}
    found -- "Không, hết người" --> out
    found -- "Có" --> add["Thêm tên họ vào hàng chờ"]
    add --> sim[["Trên bản nháp, coi như họ vừa mua một bình — xem A.1"]]
    sim --> enough
    out --> done(["Xong"])
```

Vòng lặp này chính là lý do hàng chờ không phải "A rồi B rồi C" cứng nhắc: mỗi bước mô phỏng làm số liệu đổi, nên bước sau có thể chọn ra người mà vòng tròn đơn giản không chọn.

### A.4 Hủy một lần mua

```mermaid
flowchart TD
    start(["Một lần mua bị hủy"]) --> read[/"Những dòng bút toán mà lần mua đó đã sinh ra"/]
    read --> flip["Với mỗi dòng, ghi thêm một dòng ngược dấu:<br>cộng thành trừ, trừ thành cộng"]
    flip --> keep["Dòng cũ giữ nguyên, không xóa dòng nào"]
    keep --> out[/"Các dòng nghịch đảo, ghi thêm vào sổ cái"/]
    out --> done(["Số dư trở lại như chưa từng có lần mua đó,<br>nhưng lịch sử vẫn kể lại được chuyện gì đã xảy ra"])
```

Sổ cái **chỉ ghi thêm, không sửa không xóa** (§5.3 E20). Nhờ vậy mọi con số đều truy ngược được về một sự kiện có thật, và một lần hủy nhầm cũng hủy ngược lại được.

## Phụ lục B — Kết quả mô phỏng

Thuật toán đã được chạy qua 9 kịch bản trong `sim_rotation.py`. Các kết quả then chốt:

- Vòng cơ bản 3 người hội tụ đúng **An → Bình → Cường → An**.
- Kịch bản mua hộ tái hiện đúng bảng ở §4.4.
- Người `unavailable` không tích lũy nợ, quay lại là hòa.
- Thành viên mới vào giữa chừng hòa nhập trong 1 vòng, không bị thiệt cũng không được lợi.
- Mua chung, mua nhiều bình, hủy bản ghi đều giữ đúng bất biến **tổng = 0**.
- Chạy 40 bình với 4 người: mỗi người mua đúng **10 bình**, số dư cuối cùng của tất cả = **0** tuyệt đối, không trôi số.
