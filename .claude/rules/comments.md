# Quy tắc viết comment

Ranh giới: **mã nói làm GÌ, comment nói VÌ SAO.**

Ngôn ngữ comment là tiếng Việt — xem [`naming-conventions.md`](naming-conventions.md).

## Phép thử trước khi viết

Comment chỉ đáng tồn tại nếu trả lời được **ít nhất một** câu:

1. Vì sao chọn cách này thay vì cách hiển nhiên hơn?
2. Sửa dòng này thì hỏng cái gì **mà người sửa không nhìn thấy ngay**?
3. Ràng buộc nào ở ngoài file này bắt phải viết như vậy?

Không câu nào trả lời được thì xoá comment đi. Mã đã nói phần còn lại.

Câu 2 là chỗ hay bị nới rộng. Hỏng **thẩm mỹ** thì im lặng — người sửa mở app
lên là thấy. Hỏng **tương phản, dữ liệu, hay một file khác** thì viết.

## Năm thứ không viết

### 1. Kể lại thay đổi

Người đọc mã cần biết luật hiện hành, không cần biết đường đi tới đó. Lịch sử đã
nằm trong git.

| Không | Thay bằng |
|---|---|
| `// Trước đây vẽ bằng variant="subtle" nên ra chữ gần như đen` | `// Nút chữ không viền không có tín hiệu nào cho biết bấm được` |
| `// Server chặn từ migration 1785672000` | `// Rule ở server mới là chỗ chặn thật` |
| `// Nay hỏi thẳng thay vì tường thuật` | `// Câu hỏi trực tiếp trả lời được ngay; câu kể thì người đọc phải tự dịch` |

Không nhắc số hiệu migration, mã commit, hay tên phương án trong comment mã nguồn.

### 2. Nói miệng thay cho ràng buộc

Câu thoại thì đọc hiểu ý, nhưng không nói ra điều gì kiểm chứng được — người sửa
sau không biết được phép bỏ hay không.

| Không | Thay bằng |
|---|---|
| `// nhiều admin thì không trả lời được câu "muốn đổi luật thì nhắn ai"` | `// Giao diện hiển thị một tên duy nhất, nên nhiều admin là hiển thị sai` |
| `// nút xám nói "bạn làm được, chỉ là chưa"` | `// Nút mờ ngụ ý thao tác sẽ mở ra trong điều kiện nào đó` |
| `// biến ngõ cụt thành bước tiếp theo` | `// Nêu tên người có quyền, để người đọc biết liên hệ ai` |

### 3. Chép lại điều mã đã nói

| Không | Vì sao |
|---|---|
| `// Lặp qua danh sách thành viên` trên một vòng `for` | Vòng lặp đã tự nói |
| `// Trả về true nếu hợp lệ` trên `func isValid() bool` | Tên hàm đã tự nói |
| `// Đặt role thành admin` trên `m.Set("role", "admin")` | Dòng mã đã tự nói |

### 4. Mô tả hay biện minh cho thiết kế giao diện

Vì sao nút này nổi bật, vì sao thẻ kia đặt trên cùng, vì sao chữ to hơn — đó là
nội dung của `docs/`. Người sửa mã không phá được một ý đồ thiết kế mà họ nhìn
thấy; họ chỉ phá được thứ vô hình.

| Không | Thay bằng |
|---|---|
| `// Huých gửi thông báo đẩy thật, nên nó là hành động chính của thẻ` | Bỏ hẳn |
| `// Thẻ này là thứ duy nhất được tô đặc, theo quy ước ở design-tokens.md` | Bỏ hẳn |
| `// Giọt nước tràn mép phải để góc đó khỏi trống` | `// opacity bị chặn trên: trắng 14% cho #3e5ffc, chữ trắng ở đó còn 4.9:1` |

### 5. Phát biểu lại một quy ước có nơi định nghĩa

Chép lại là tạo bản sao thứ hai, và nó sẽ lệch khi quy ước đổi. Trỏ về nguồn.

| Không | Thay bằng |
|---|---|
| `// Tô đặc nghĩa là "việc của bạn ngay bây giờ", tô nhạt là thông tin nền` | `// Tô nhạt theo quy ước ở docs/design-tokens.md` |
| Chép lại luật phân quyền của backend vào client | `// Quyền do server quyết, client cứ gửi rồi hiện lỗi của server` |

## Bốn thứ nên viết

**Con số đo được, kèm đơn vị.** `// #ffc94b với chữ trắng chỉ đạt 1.5:1, dưới
chuẩn AA` đáng giá hơn `// màu này khó đọc`.

**Hệ quả nếu làm sai.** `// Tách ra hai transaction thì đứt ở giữa là phòng mất
trưởng phòng vĩnh viễn.`

**Ràng buộc từ bên ngoài** — trình duyệt, thư viện, đặc tả, phần cứng:
`// iOS xét theo pixel tính toán, không theo cỡ chữ gốc của trình duyệt.`

**Mục đích vô hình của một khai báo.** Khai báo nói *cái gì*, không nói *để làm
gì*. Đây là chỗ frontend cần comment nhiều hơn backend, vì CSS và JSX đều là
ngôn ngữ khai báo.

| Không cần | Cần |
|---|---|
| `color: red` | `overflow: hidden` — dùng để cắt hoạ tiết tràn mép, không phải chống tràn nội dung |
| `fontWeight: 700` | `pos="relative"` — mốc neo cho phần tử đặt tuyệt đối bên trong |

Phép thử: xoá dòng này đi thì người sửa có biết mình vừa làm hỏng gì không.

## Súc tích không được đánh đổi bằng đúng

Rút gọn hay cắt nhầm mệnh đề mang logic, biến lời biện minh thành khẳng định sai:

| Sai | Vì sao |
|---|---|
| `// Đứt giữa transaction là phòng mất trưởng phòng vĩnh viễn.` đặt **trong** `RunInTransaction` | Transaction đứt thì rollback. Câu này khẳng định ngược điều mã bảo đảm |
| `// Tách ra hai transaction thì đứt ở giữa là phòng mất trưởng phòng vĩnh viễn.` | Giữ mệnh đề điều kiện nên vẫn đúng |

Comment giải thích *vì sao chọn cách này* thì đặt **trên** đoạn mã đó, không đặt
bên trong. Nằm trong thì nó đọc thành mô tả hành vi hiện có.

Viết xong đọc lại một lượt, tự hỏi: câu này có còn đúng ở đúng chỗ nó đứng không?

## Ai là người đọc

Theo [Google TypeScript Style Guide](https://google.github.io/styleguide/tsguide.html):

- `/** JSDoc */` — cho **người dùng** đoạn mã: hàm này làm gì, cần gì, trả gì.
- `// dòng đơn` — cho **người sửa** đoạn mã: vì sao nó viết như vậy.

Comment không thuộc nhóm nào trong hai nhóm đó thì nó đang nói với người không
tồn tại. Mô tả thiết kế giao diện rơi đúng vào chỗ này.

## Hình thức

- Xuống dòng ở cột 80 cho cả `.go` lẫn `.ts`/`.tsx`.
- Doc comment của hàm exported mở đầu bằng chính tên hàm (bắt buộc với Go).
- Comment dài hơn đoạn mã nó giải thích là dấu hiệu nên sửa mã, không phải viết
  thêm.
- Đánh dấu chỗ cố ý làm tắt bằng tiền tố `ponytail:`, nêu rõ trần của nó và
  hướng nâng cấp.

## Trường hợp comment là thứ đáng giữ nhất

Chỗ mã trông như sai nhưng đúng. Đó là lúc comment cứu người đọc khỏi "sửa lại
cho đúng" rồi làm hỏng:

```go
// key theo vị trí chứ không theo membershipId: ledger.Queue mô phỏng từng lượt
// một, nên người đang thiếu nhiều có thể được chọn hai lần trong ba lượt tới.
```
