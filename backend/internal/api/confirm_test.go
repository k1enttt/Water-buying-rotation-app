package api

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

// room3 dựng một phòng ba người, hai người đầu đã có tài khoản. Trả về id phòng,
// danh sách membership theo thứ tự vòng, và hai tài khoản.
func room3(t *testing.T, app core.App, h http.Handler) (string, []*core.Record, *core.Record, *core.Record) {
	t.Helper()
	an := seedUser(t, app, "an@example.com")
	_, created := do(t, h, "POST", "/api/rooms", tokenFor(t, an),
		`{"name":"305 B3","unitLabel":"bình 20L","memberNames":["An","Bình","Cường"]}`)
	roomID, code := created["id"].(string), created["code"].(string)

	members, _ := roomMemberships(app, roomID)
	binh := seedUser(t, app, "binh@example.com")
	joinRoom(t, app, h, code, members[1].Id, binh)

	members, _ = roomMemberships(app, roomID)
	return roomID, members, an, binh
}

// buyFor ghi nhận một lần mua qua API, tính lượt cho người khác người bấm nút.
func buyFor(t *testing.T, h http.Handler, roomID, creditedID, token string) string {
	t.Helper()
	w, body := do(t, h, "POST", "/api/collections/purchases/records", token,
		fmt.Sprintf(`{"room":%q,"credited_to":[%q],"quantity":1,"occurred_at":%q}`,
			roomID, creditedID, time.Now().UTC().Format(time.RFC3339)))
	if w.Code != http.StatusOK {
		t.Fatalf("ghi nhận mua: HTTP %d — %s", w.Code, w.Body.String())
	}
	return body["id"].(string)
}

func statusOf(t *testing.T, app core.App, purchaseID string) string {
	t.Helper()
	p, err := app.FindRecordById("purchases", purchaseID)
	if err != nil {
		t.Fatal(err)
	}
	return p.GetString("status")
}

func balanceOf(t *testing.T, app core.App, membershipID string) int64 {
	t.Helper()
	m, err := app.FindRecordById("memberships", membershipID)
	if err != nil {
		t.Fatal(err)
	}
	return int64(m.GetFloat("balance_units"))
}

func patchStatus(t *testing.T, h http.Handler, purchaseID, token, body string) *http.Response {
	t.Helper()
	w, _ := do(t, h, "PATCH", "/api/collections/purchases/records/"+purchaseID, token, body)
	return w.Result()
}

func TestGhiHoThiHoiNguoiDuocGhiCong(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	roomID, members, an, _ := room3(t, app, h)

	id := buyFor(t, h, roomID, members[1].Id, tokenFor(t, an))

	if got := statusOf(t, app, id); got != "pending" {
		t.Errorf("trạng thái = %q, muốn pending", got)
	}
	inbox := ofType(notificationsOf(t, app, members[1].Id), "needs_confirm")
	if len(inbox) != 1 {
		t.Fatalf("Bình nhận %d thư hỏi xác nhận, muốn 1", len(inbox))
	}
	if got, want := inbox[0].GetString("title"), "An ghi nhận bạn đã mua 1 bình 20L"; got != want {
		t.Errorf("tiêu đề = %q, muốn %q", got, want)
	}
	// Tự mua cho mình thì không có gì để hỏi.
	selfID := buyFor(t, h, roomID, members[0].Id, tokenFor(t, an))
	if got := statusOf(t, app, selfID); got != "confirmed" {
		t.Errorf("tự mua cho mình có trạng thái %q, muốn confirmed", got)
	}
}

func TestChiNguoiDuocGhiCongMoiXacNhan(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	roomID, members, an, binh := room3(t, app, h)

	id := buyFor(t, h, roomID, members[1].Id, tokenFor(t, an))

	// An là người ghi. Tự đóng dấu được thì cả cơ chế xác nhận là vô nghĩa.
	if res := patchStatus(t, h, id, tokenFor(t, an), `{"status":"confirmed"}`); res.StatusCode != http.StatusForbidden {
		t.Errorf("người ghi tự xác nhận trả HTTP %d, muốn 403", res.StatusCode)
	}
	if res := patchStatus(t, h, id, tokenFor(t, binh), `{"status":"confirmed"}`); res.StatusCode != http.StatusOK {
		t.Fatalf("Bình xác nhận trả HTTP %d, muốn 200", res.StatusCode)
	}
	p, _ := app.FindRecordById("purchases", id)
	if p.GetString("status") != "confirmed" {
		t.Errorf("trạng thái = %q, muốn confirmed", p.GetString("status"))
	}
	if p.GetString("confirmed_by") != members[1].Id {
		t.Errorf("confirmed_by = %q, muốn membership của Bình", p.GetString("confirmed_by"))
	}
}

func TestPhanDoiTreoButToanVaGoRaThiTraLai(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	roomID, members, an, binh := room3(t, app, h)

	id := buyFor(t, h, roomID, members[1].Id, tokenFor(t, an))
	posted := balanceOf(t, app, members[1].Id)
	if posted <= 0 {
		t.Fatalf("điểm cân bằng của Bình sau khi được ghi công = %d, muốn dương", posted)
	}

	// Phản đối: bút toán bị treo, điểm cân bằng quay về như chưa có lần mua này.
	if res := patchStatus(t, h, id, tokenFor(t, binh), `{"status":"disputed"}`); res.StatusCode != http.StatusOK {
		t.Fatalf("phản đối trả HTTP %d, muốn 200", res.StatusCode)
	}
	if got := balanceOf(t, app, members[1].Id); got != 0 {
		t.Errorf("bị treo rồi mà điểm cân bằng của Bình = %d, muốn 0", got)
	}

	// Sổ cái vẫn append-only: treo không được xoá dòng nào.
	rows, err := app.FindRecordsByFilter("turn_ledger", "purchase = {:p}", "", 0, 0,
		dbx.Params{"p": id})
	if err != nil {
		t.Fatal(err)
	}
	// 1 dòng đóng góp cho Bình + 3 dòng nghĩa vụ cho ba thành viên.
	if len(rows) != 4 {
		t.Errorf("còn %d bút toán của lần mua bị treo, muốn giữ nguyên 4", len(rows))
	}
	if sum := ledgerSum(t, app, roomID); sum != 0 {
		t.Errorf("tổng sổ cái phòng = %d, muốn 0 kể cả khi có bản ghi bị treo", sum)
	}

	// Admin gỡ phản đối: điểm cân bằng phải trở lại đúng như trước.
	if res := patchStatus(t, h, id, tokenFor(t, an), `{"status":"confirmed"}`); res.StatusCode != http.StatusOK {
		t.Fatalf("admin gỡ phản đối trả HTTP %d, muốn 200", res.StatusCode)
	}
	if got := balanceOf(t, app, members[1].Id); got != posted {
		t.Errorf("gỡ treo xong điểm cân bằng = %d, muốn về lại %d", got, posted)
	}
}

func TestPhanDoiRoiHuyThiKhongDaoHaiLan(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	roomID, members, an, binh := room3(t, app, h)

	id := buyFor(t, h, roomID, members[1].Id, tokenFor(t, an))
	if res := patchStatus(t, h, id, tokenFor(t, binh), `{"status":"disputed"}`); res.StatusCode != http.StatusOK {
		t.Fatalf("phản đối trả HTTP %d", res.StatusCode)
	}
	// An là admin, hủy được kể cả ngoài cửa sổ sửa.
	if res := patchStatus(t, h, id, tokenFor(t, an),
		`{"status":"void","void_reason":"ghi nhầm người"}`); res.StatusCode != http.StatusOK {
		t.Fatalf("hủy sau phản đối trả HTTP %d", res.StatusCode)
	}

	// Đây là cái bẫy: nếu treo bằng cách ghi bút toán đảo thì tới đây sẽ đảo lần
	// hai và Bình bị trừ oan.
	for _, m := range members {
		if got := balanceOf(t, app, m.Id); got != 0 {
			t.Errorf("%s có điểm cân bằng %d sau khi hủy, muốn 0",
				m.GetString("display_name"), got)
		}
	}
	if sum := ledgerSum(t, app, roomID); sum != 0 {
		t.Errorf("tổng sổ cái = %d, muốn 0", sum)
	}
}

func TestPhanDoiBaoChoAdmin(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	roomID, members, an, binh := room3(t, app, h)

	id := buyFor(t, h, roomID, members[1].Id, tokenFor(t, an))
	if res := patchStatus(t, h, id, tokenFor(t, binh), `{"status":"disputed"}`); res.StatusCode != http.StatusOK {
		t.Fatalf("phản đối trả HTTP %d", res.StatusCode)
	}
	if n := ofType(notificationsOf(t, app, members[0].Id), "dispute"); len(n) != 1 {
		t.Errorf("admin nhận %d thư báo phản đối, muốn 1", len(n))
	}
}

func TestNguoiThuongKhongGoDuocPhanDoi(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	roomID, members, an, binh := room3(t, app, h)

	id := buyFor(t, h, roomID, members[1].Id, tokenFor(t, an))
	if res := patchStatus(t, h, id, tokenFor(t, binh), `{"status":"disputed"}`); res.StatusCode != http.StatusOK {
		t.Fatalf("phản đối trả HTTP %d", res.StatusCode)
	}
	// Bình được ghi công, nhưng gỡ phản đối là việc của admin (§7.4).
	if res := patchStatus(t, h, id, tokenFor(t, binh), `{"status":"confirmed"}`); res.StatusCode != http.StatusForbidden {
		t.Errorf("người thường gỡ phản đối trả HTTP %d, muốn 403", res.StatusCode)
	}
}

func TestTuXacNhanKhiQuaHan(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	roomID, members, an, _ := room3(t, app, h)

	id := buyFor(t, h, roomID, members[1].Id, tokenFor(t, an))

	// Chưa quá hạn thì cron không được đụng vào.
	if err := autoConfirmPurchases(app); err != nil {
		t.Fatal(err)
	}
	if got := statusOf(t, app, id); got != "pending" {
		t.Fatalf("mới ghi xong đã thành %q, muốn còn pending", got)
	}

	// Lùi `created` về quá 12 giờ. Không dùng app.Save vì `created` là autodate.
	if _, err := app.DB().NewQuery("UPDATE purchases SET created = {:t} WHERE id = {:id}").
		Bind(dbx.Params{"t": time.Now().Add(-13 * time.Hour).UTC().Format("2006-01-02 15:04:05.000Z"), "id": id}).
		Execute(); err != nil {
		t.Fatal(err)
	}
	if err := autoConfirmPurchases(app); err != nil {
		t.Fatal(err)
	}
	p, _ := app.FindRecordById("purchases", id)
	if p.GetString("status") != "confirmed" {
		t.Errorf("quá hạn rồi mà trạng thái = %q, muốn confirmed", p.GetString("status"))
	}
	if p.GetString("confirmed_by") != "" {
		t.Error("tự xác nhận mà vẫn ghi tên người xác nhận — không ai bấm cả")
	}
}

// Bộ lọc treo bút toán có một nhánh chưa mã nào chạy qua: dòng không thuộc lần
// mua nào (điều chỉnh tay, xoá nợ khi rời phòng). Viết sai vế đó thì những dòng
// ấy biến mất khỏi điểm cân bằng mà không có gì báo.
func TestButToanKhongThuocLanMuaVanDuocTinh(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	roomID, members, _, _ := room3(t, app, h)

	col, err := app.FindCollectionByNameOrId("turn_ledger")
	if err != nil {
		t.Fatal(err)
	}
	rec := core.NewRecord(col)
	rec.Set("room", roomID)
	rec.Set("membership", members[0].Id)
	rec.Set("delta_units", 720_720)
	rec.Set("reason", "admin_adjust")
	rec.Set("occurred_at", time.Now().UTC())
	if err := app.Save(rec); err != nil {
		t.Fatal(err)
	}

	if err := refreshCache(app, []string{members[0].Id}); err != nil {
		t.Fatal(err)
	}
	if got := balanceOf(t, app, members[0].Id); got != 720_720 {
		t.Errorf("điểm cân bằng = %d, muốn 720720 — bút toán không gắn lần mua nào "+
			"thì không có gì để tranh chấp, luôn phải được tính", got)
	}
}

func TestPhanDoiKhongTinhVaoSoLanMua(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	roomID, members, an, binh := room3(t, app, h)

	id := buyFor(t, h, roomID, members[1].Id, tokenFor(t, an))
	if res := patchStatus(t, h, id, tokenFor(t, binh), `{"status":"disputed"}`); res.StatusCode != http.StatusOK {
		t.Fatalf("phản đối trả HTTP %d", res.StatusCode)
	}
	m, _ := app.FindRecordById("memberships", members[1].Id)
	if got := m.GetInt("purchase_count"); got != 0 {
		t.Errorf("số lần mua của Bình = %d, muốn 0 khi bản ghi đang bị treo", got)
	}
	if !m.GetDateTime("last_purchased_at").IsZero() {
		t.Error("lần mua gần nhất vẫn trỏ vào bản ghi đang bị treo")
	}
}
