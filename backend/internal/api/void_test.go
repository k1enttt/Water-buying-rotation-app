package api

import (
	"net/http"
	"testing"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"

	"github.com/k1enttt/water-buying-rotation-app/backend/internal/ledger"
)

func buyAt(t *testing.T, app core.App, roomID, buyerID string, at time.Time) *core.Record {
	t.Helper()
	col, err := app.FindCollectionByNameOrId("purchases")
	if err != nil {
		t.Fatal(err)
	}
	p := core.NewRecord(col)
	p.Set("room", roomID)
	p.Set("credited_to", []string{buyerID})
	p.Set("quantity", 1)
	p.Set("occurred_at", at)
	p.Set("created_by", buyerID)
	p.Set("status", "confirmed")
	if err := app.Save(p); err != nil {
		t.Fatalf("ghi nhận mua: %v", err)
	}
	return p
}

func voidPurchase(t *testing.T, app core.App, p *core.Record, reason string) {
	t.Helper()
	fresh, err := app.FindRecordById("purchases", p.Id)
	if err != nil {
		t.Fatal(err)
	}
	fresh.Set("status", "void")
	fresh.Set("void_reason", reason)
	if err := app.Save(fresh); err != nil {
		t.Fatalf("hủy lần mua: %v", err)
	}
}

func nextBuyerName(t *testing.T, app core.App, roomID string) string {
	t.Helper()
	records, err := roomMemberships(app, roomID)
	if err != nil {
		t.Fatal(err)
	}
	nameOf := map[string]string{}
	members := make([]ledger.Member, 0, len(records))
	for _, r := range records {
		nameOf[r.Id] = r.GetString("display_name")
		members = append(members, ledger.Member{
			ID:            r.Id,
			Balance:       int64(r.GetFloat("balance_units")),
			LastPurchased: r.GetDateTime("last_purchased_at").Time(),
			RotationOrder: r.GetInt("rotation_order"),
			Status:        ledger.Status(r.GetString("status")),
		})
	}
	if n := ledger.NextBuyer(members); n != nil {
		return nameOf[n.ID]
	}
	return ""
}

// ---------------------------------------------------------------------------

func TestHuyGhiButToanDaoVaKhongXoaDongNao(t *testing.T) {
	app := newTestApp(t)
	roomID, ids := seedRoom(t, app, "An", "Bình", "Cường")

	// An ghi nhầm là Cường mua.
	p := buy(t, app, roomID, ids[2], 1)
	if got := countRecords(t, app, "turn_ledger", roomID); got != 4 {
		t.Fatalf("sổ cái có %d dòng sau khi ghi, muốn 4", got)
	}

	voidPurchase(t, app, p, "ghi nhầm người mua")

	// 4 dòng gốc + 4 dòng đảo, không dòng nào biến mất.
	if got := countRecords(t, app, "turn_ledger", roomID); got != 8 {
		t.Errorf("sổ cái có %d dòng sau khi hủy, muốn 8 — hủy phải ghi thêm chứ không xoá", got)
	}
	if got := ledgerSum(t, app, roomID); got != 0 {
		t.Errorf("tổng sổ cái = %d, muốn 0", got)
	}
	if got := countRecords(t, app, "purchases", roomID); got != 1 {
		t.Errorf("còn %d bản ghi mua, muốn 1 — bản ghi ở lại lịch sử với dấu gạch ngang", got)
	}

	// Mọi điểm cân bằng về 0 như chưa từng có lần mua đó.
	for _, id := range ids {
		m, _ := app.FindRecordById("memberships", id)
		if got := int64(m.GetFloat("balance_units")); got != 0 {
			t.Errorf("balance của %s = %d sau khi hủy, muốn 0", m.GetString("display_name"), got)
		}
		if got := m.GetInt("purchase_count"); got != 0 {
			t.Errorf("purchase_count của %s = %d sau khi hủy, muốn 0", m.GetString("display_name"), got)
		}
	}
}

// Đây là cái bẫy chính của việc hủy. Nếu xoá last_purchased_at về rỗng thay vì
// tính lại, người vừa được hủy giúp sẽ bị coi là "chưa mua bao giờ" và tiêu chí
// phá hòa thứ 2 đẩy họ thẳng lên đầu hàng chờ — ngược hẳn ý định.
func TestHuyKhongDayNguoiDoLenDauHangCho(t *testing.T) {
	app := newTestApp(t)
	roomID, ids := seedRoom(t, app, "An", "Bình")
	an, binh := ids[0], ids[1]

	base := time.Date(2026, 7, 1, 8, 0, 0, 0, time.UTC)
	buyAt(t, app, roomID, an, base)                             // An mua
	buyAt(t, app, roomID, binh, base.Add(24*time.Hour))         // Bình mua
	nham := buyAt(t, app, roomID, binh, base.Add(48*time.Hour)) // Bình bị ghi nhầm thêm một lần

	voidPurchase(t, app, nham, "ghi trùng")

	// Hai người hòa nhau, nên thứ tự do "ai lâu chưa mua" quyết định: An mua
	// ngày 1, Bình mua ngày 2 → tới lượt An.
	anRec, _ := app.FindRecordById("memberships", an)
	binhRec, _ := app.FindRecordById("memberships", binh)
	if a, b := int64(anRec.GetFloat("balance_units")), int64(binhRec.GetFloat("balance_units")); a != b {
		t.Fatalf("hai người phải hòa sau khi hủy, đang là An=%d Bình=%d", a, b)
	}

	last := binhRec.GetDateTime("last_purchased_at")
	if last.IsZero() {
		t.Error("last_purchased_at của Bình bị xoá rỗng — phải lùi về lần mua trước đó, không phải bỏ trắng")
	}
	if want := base.Add(24 * time.Hour); !last.Time().Equal(want) {
		t.Errorf("last_purchased_at của Bình = %v, muốn %v (lần mua chưa bị hủy gần nhất)", last.Time(), want)
	}
	if got := binhRec.GetInt("purchase_count"); got != 1 {
		t.Errorf("purchase_count của Bình = %d, muốn 1", got)
	}

	if got := nextBuyerName(t, app, roomID); got != "An" {
		t.Errorf("tới lượt %q, muốn An — Bình vừa bị hủy không được nhảy lên đầu hàng chờ", got)
	}
}

func TestHuyRoiVanTinhDungKhiConLanMuaKhac(t *testing.T) {
	app := newTestApp(t)
	roomID, ids := seedRoom(t, app, "An", "Bình", "Cường")

	base := time.Date(2026, 7, 1, 8, 0, 0, 0, time.UTC)
	buyAt(t, app, roomID, ids[0], base)
	nham := buyAt(t, app, roomID, ids[1], base.Add(time.Hour))
	buyAt(t, app, roomID, ids[2], base.Add(2*time.Hour))

	voidPurchase(t, app, nham, "Bình không mua bình này")

	if got := ledgerSum(t, app, roomID); got != 0 {
		t.Errorf("tổng sổ cái = %d, muốn 0", got)
	}
	// Còn hai lần mua hợp lệ của An và Cường: mỗi người +1, nghĩa vụ 2/3 mỗi người.
	want := map[string]int64{
		ids[0]: ledger.Unit / 3,
		ids[1]: -2 * ledger.Unit / 3,
		ids[2]: ledger.Unit / 3,
	}
	for id, w := range want {
		m, _ := app.FindRecordById("memberships", id)
		if got := int64(m.GetFloat("balance_units")); got != w {
			t.Errorf("balance của %s = %d, muốn %d", m.GetString("display_name"), got, w)
		}
	}
	// Bình đang thiếu nhiều nhất nên tới lượt Bình.
	if got := nextBuyerName(t, app, roomID); got != "Bình" {
		t.Errorf("tới lượt %q, muốn Bình", got)
	}
}

func TestHuyHaiLanBiChan(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	owner := seedUser(t, app, "an@example.com")

	_, created := do(t, h, "POST", "/api/rooms", tokenFor(t, owner),
		`{"name":"305 B3","memberNames":["An","Bình"]}`)
	roomID := created["id"].(string)
	members, _ := roomMemberships(app, roomID)
	p := buy(t, app, roomID, members[0].Id, 1)

	token := tokenFor(t, owner)
	url := "/api/collections/purchases/records/" + p.Id

	w, _ := do(t, h, "PATCH", url, token, `{"status":"void","void_reason":"ghi nhầm"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("hủy lần đầu: HTTP %d — %s", w.Code, w.Body.String())
	}

	w, _ = do(t, h, "PATCH", url, token, `{"status":"void","void_reason":"hủy lại lần nữa"}`)
	if w.Code != http.StatusBadRequest {
		t.Errorf("hủy lần hai trả HTTP %d, muốn 400", w.Code)
	}

	// Quan trọng hơn mã lỗi: số không được lệch vì lần hủy thứ hai.
	if got := ledgerSum(t, app, roomID); got != 0 {
		t.Errorf("tổng sổ cái = %d sau khi thử hủy hai lần, muốn 0", got)
	}
	entries, _ := app.FindRecordsByFilter("turn_ledger", "purchase = {:p}", "", 0, 0,
		dbx.Params{"p": p.Id})
	if len(entries) != 6 {
		t.Errorf("lần mua có %d bút toán, muốn 6 (3 gốc + 3 đảo) — không được đảo hai lần", len(entries))
	}
}

func TestHuyBatBuocCoLyDo(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	owner := seedUser(t, app, "an@example.com")

	_, created := do(t, h, "POST", "/api/rooms", tokenFor(t, owner),
		`{"name":"305 B3","memberNames":["An","Bình"]}`)
	members, _ := roomMemberships(app, created["id"].(string))
	p := buy(t, app, created["id"].(string), members[0].Id, 1)

	w, _ := do(t, h, "PATCH", "/api/collections/purchases/records/"+p.Id, tokenFor(t, owner),
		`{"status":"void","void_reason":"   "}`)
	if w.Code != http.StatusBadRequest {
		t.Errorf("hủy không lý do trả HTTP %d, muốn 400 — giữ dòng lại chỉ có nghĩa khi biết vì sao", w.Code)
	}
}

// Cửa sổ sửa lấy từ rooms.settings.editWindowMinutes — màn Cài đặt cho admin đổi
// giá trị này, nên phải chắc nó thật sự được đọc chứ không chỉ nằm trong DB.
func TestHuyQuaHanThiChiAdminLamDuoc(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	owner := seedUser(t, app, "an@example.com")

	_, created := do(t, h, "POST", "/api/rooms", tokenFor(t, owner),
		`{"name":"305 B3","memberNames":["An","Bình"]}`)
	roomID, code := created["id"].(string), created["code"].(string)

	// Bình nhận tên mình, vào phòng với vai member.
	binhUser := seedUser(t, app, "binh@example.com")
	binhToken := tokenFor(t, binhUser)
	members, _ := roomMemberships(app, roomID)
	if w, _ := do(t, h, "POST", "/api/invites/"+code+"/claim", binhToken,
		`{"membershipId":"`+members[1].Id+`"}`); w.Code != http.StatusOK {
		t.Fatalf("nhận tên: HTTP %d", w.Code)
	}

	// Cửa sổ sửa = 0 phút, tức là ghi xong là hết hạn ngay.
	room, _ := app.FindRecordById("rooms", roomID)
	room.Set("settings", map[string]any{"editWindowMinutes": 0})
	if err := app.Save(room); err != nil {
		t.Fatal(err)
	}

	w, out := do(t, h, "POST", "/api/collections/purchases/records", binhToken,
		`{"room":"`+roomID+`","credited_to":["`+members[1].Id+`"],"quantity":1,"occurred_at":"2026-08-01 10:00:00.000Z"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("Bình ghi nhận mua: HTTP %d — %s", w.Code, w.Body.String())
	}
	purchaseID := out["id"].(string)
	url := "/api/collections/purchases/records/" + purchaseID

	// Bình là người tạo bản ghi nhưng đã quá cửa sổ và không phải admin.
	w, _ = do(t, h, "PATCH", url, binhToken, `{"status":"void","void_reason":"đổi ý"}`)
	if w.Code != http.StatusForbidden {
		t.Errorf("Bình hủy quá hạn nhận HTTP %d, muốn 403", w.Code)
	}

	// An là admin nên hủy được bất kể cửa sổ.
	w, _ = do(t, h, "PATCH", url, tokenFor(t, owner), `{"status":"void","void_reason":"admin dọn giúp"}`)
	if w.Code != http.StatusOK {
		t.Errorf("admin hủy nhận HTTP %d, muốn 200 — %s", w.Code, w.Body.String())
	}
	if got := ledgerSum(t, app, roomID); got != 0 {
		t.Errorf("tổng sổ cái = %d, muốn 0", got)
	}
}

func TestHuyNguoiNgoaiPhongBiChan(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	owner := seedUser(t, app, "an@example.com")

	_, created := do(t, h, "POST", "/api/rooms", tokenFor(t, owner),
		`{"name":"305 B3","memberNames":["An","Bình"]}`)
	members, _ := roomMemberships(app, created["id"].(string))
	p := buy(t, app, created["id"].(string), members[0].Id, 1)

	outsider := seedUser(t, app, "nguoi-la@example.com")
	w, _ := do(t, h, "PATCH", "/api/collections/purchases/records/"+p.Id, tokenFor(t, outsider),
		`{"status":"void","void_reason":"phá hoại"}`)
	if w.Code == http.StatusOK {
		t.Error("người ngoài phòng hủy được bản ghi của phòng khác")
	}
}
