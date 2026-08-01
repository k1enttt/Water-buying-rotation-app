# Thiết kế setup — Tới Lượt

**Ngày:** 01/08/2026
**Đặc tả sản phẩm:** [`docs/dactaappnuoc.md`](../../dactaappnuoc.md)

Tài liệu này chỉ ghi các quyết định **kỹ thuật** không nằm trong đặc tả sản phẩm. Mọi thứ về nghiệp vụ — thuật toán, edge case, màn hình, mô hình dữ liệu — đọc ở `dactaappnuoc.md`.

## Công cụ

| | Phiên bản | Đường cài | Lý do |
|---|---|---|---|
| Go | 1.26.5 | tarball → `~/.local/go` | PocketBase v0.39 yêu cầu Go ≥ 1.25; gói `apt` chỉ có 1.22 |
| Bun | 1.3.14 | `bun.sh/install` → `~/.bun` | package manager + script runner cho frontend |
| PocketBase | v0.39.10 | Go module | chạy dạng framework, không dùng binary thuần |
| Mantine | 9.5.0 | bun | |

Cả Go lẫn Bun cài vào thư mục người dùng, không cần `sudo`.

## Bố cục repo

```
backend/
  main.go              pocketbase.New() + đăng ký migrations, hook, route.
                       Build ra một binary phục vụ cả API lẫn web app.

  internal/ledger/     Thuật toán xoay vòng + bù trừ. Thuần Go, không import
                       pocketbase, không chạm DB.
    ledger.go          Vào: []Member. Ra: []Entry. Hàm thuần, không side-effect.
    ledger_test.go     9 kịch bản port từ docs/sim_rotation.py.

  migrations/          Schema dưới dạng code: 8 collection + API rule §8.4.
                       Chạy tự động lúc khởi động, versioned trong git.

  pb_data/             SQLite + file upload. Gitignore — dữ liệu chạy thật.
  pb_public/           Frontend đã build. Gitignore — sản phẩm build.

frontend/              Vite + React + TS + Mantine.
                       build.outDir trỏ sang ../backend/pb_public.

docs/
  dactaappnuoc.md      Đặc tả sản phẩm.
  sim_rotation.py      Bản mô phỏng Python gốc — bản đối chiếu khi nghi test Go sai.
```

### Vì sao tách `internal/ledger`

Phần dễ sai nhất của app là logic chia lượt, mà nó **không cần database để kiểm tra**. Tách khỏi hook thì `go test ./internal/ledger` chạy trong một phần giây: không dựng server, không seed dữ liệu, không dọn state.

Hook trong `main.go` chỉ còn ba việc: đọc thành viên từ DB → gọi hàm thuần → ghi bút toán trong một transaction.

## API của ledger core

```go
const Unit = 720_720 // BCNN(1..16) — xem §4.3

type Status string // active | unavailable | left

type Member struct {
    ID            string    // id bản ghi memberships, không phải users
    Balance       int64     // đơn vị Unit; âm = đang thiếu
    LastPurchased time.Time // lần gần nhất được ghi công
    RotationOrder int       // thứ tự vòng do phòng tự đặt
    Status        Status
}

// IsActive vừa là điều kiện chịu nghĩa vụ, vừa là điều kiện xếp lượt.
func (m Member) IsActive() bool

func PostPurchase(creditedTo []string, qty int, members []Member) []Entry
func NextBuyer(members []Member) *Member  // nil = không ai đủ điều kiện (E28)
func Queue(members []Member, k int) []Member
func Void(entries []Entry) []Entry
```

Ba field `Balance`, `LastPurchased`, `RotationOrder` tương ứng đúng ba tiêu chí sắp xếp trong `NextBuyer` (§4.2), theo thứ tự.

`Balance` là **cache** của `SUM(turn_ledger.delta_units)`. Nguồn sự thật luôn là `turn_ledger`; route `recalc` (§9.1) dựng lại cache từ sổ cái.

Trong `PostPurchase`, **vế đóng góp không lọc theo status** — người đang `unavailable` tạt về phòng mua một bình vẫn được ghi công đầy đủ. Chỉ vế nghĩa vụ mới lọc `IsActive()`.

## Xác thực

**Google OAuth2, không có mật khẩu.** Dùng auth có sẵn của PocketBase — collection `users` đã tồn tại và mọi API rule đều dựa vào `@request.auth.id`, nên cắm IdP ngoài chỉ tạo thêm việc đồng bộ ngược.

Bỏ mật khẩu cắt luôn SMTP, luồng quên mật khẩu và email xác thực. Đổi lại phải có OAuth client trên Google Cloud trước khi đăng nhập được dòng nào, và người không có tài khoản Google chỉ tham gia được dưới dạng thành viên ảo (E13).

Cấu hình chia hai chỗ vì lý do bảo mật:

| Nằm ở đâu | Gì |
|---|---|
| Migration (trong git) | `PasswordAuth.Enabled = false`, `OAuth2.Enabled = true`, ánh xạ `name`/`avatar` từ hồ sơ Google |
| Biến môi trường | `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` |

`OAuth2ProviderConfig.Validate()` bắt buộc client id và secret khác rỗng, nên provider không đăng ký được từ migration. Nạp từ biến môi trường lúc khởi động: xoay secret chỉ cần đổi env rồi khởi động lại, không cần migration mới, và secret không bao giờ vào git.

Redirect URI cần đăng ký với Google:

```
http://127.0.0.1:8090/api/oauth2-redirect     # dev
https://<tên-miền>/api/oauth2-redirect        # thật
```

## Ngoài phạm vi phiên setup

PWA / service worker · `@dnd-kit` · Mantine Charts · hook backend · custom route · cron · CI.

Thêm khi có UI thật để phục vụ chúng.
