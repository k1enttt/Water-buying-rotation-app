package api

import (
	"net/http"
	"testing"

	"github.com/pocketbase/pocketbase/core"
)

func roomOf(t *testing.T, app core.App, id string) *core.Record {
	t.Helper()
	r, err := app.FindRecordById("rooms", id)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestRoiPhongGiuNguyenSoCaiVaLichSu(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	an := seedUser(t, app, "an@example.com")

	_, created := do(t, h, "POST", "/api/rooms", tokenFor(t, an),
		`{"name":"305 B3","memberNames":["An","Bình"]}`)
	roomID, code := created["id"].(string), created["code"].(string)
	members, _ := roomMemberships(app, roomID)

	binhUser := seedUser(t, app, "binh@example.com")
	joinRoom(t, app, h, code, members[1].Id, binhUser)

	// Bình mua một bình rồi mới rời, để có sổ cái mà đối chiếu.
	buy(t, app, roomID, members[1].Id, 1)
	truoc := countRecords(t, app, "turn_ledger", roomID)

	w, out := do(t, h, "POST", "/api/rooms/"+roomID+"/leave", tokenFor(t, binhUser), `{}`)
	if w.Code != http.StatusOK {
		t.Fatalf("rời phòng: HTTP %d — %s", w.Code, w.Body.String())
	}
	if out["archived"] != false {
		t.Error("phòng còn An nên không được đóng băng")
	}

	// Sổ cái không đổi một dòng nào — rời phòng không phải thao tác kế toán.
	if got := countRecords(t, app, "turn_ledger", roomID); got != truoc {
		t.Errorf("sổ cái có %d dòng sau khi rời, muốn giữ nguyên %d", got, truoc)
	}
	if got := ledgerSum(t, app, roomID); got != 0 {
		t.Errorf("tổng sổ cái = %d, muốn 0", got)
	}

	binh, _ := app.FindRecordById("memberships", members[1].Id)
	if got := binh.GetString("status"); got != "left" {
		t.Errorf("status của Bình = %q, muốn left", got)
	}
	if binh.GetDateTime("left_at").IsZero() {
		t.Error("left_at chưa được ghi")
	}
	// Bản ghi membership ở lại nên lịch sử mua vẫn đối chiếu được tên.
	if got := binh.GetInt("purchase_count"); got != 1 {
		t.Errorf("purchase_count = %d, muốn 1 — lịch sử không được mất", got)
	}

	// Không còn thấy phòng nữa.
	room := roomOf(t, app, roomID)
	for _, u := range room.GetStringSlice("member_users") {
		if u == binhUser.Id {
			t.Error("Bình vẫn còn trong member_users sau khi rời")
		}
	}
	w, _ = do(t, h, "GET", "/api/rooms/"+roomID+"/next", tokenFor(t, binhUser), "")
	if w.Code != http.StatusForbidden {
		t.Errorf("người đã rời gọi /next nhận HTTP %d, muốn 403", w.Code)
	}
}

func TestAdminRoiPhongThiNguoiOLauNhatLenThay(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	an := seedUser(t, app, "an@example.com")

	_, created := do(t, h, "POST", "/api/rooms", tokenFor(t, an),
		`{"name":"305 B3","memberNames":["An","Bình"]}`)
	roomID, code := created["id"].(string), created["code"].(string)
	members, _ := roomMemberships(app, roomID)

	binhUser := seedUser(t, app, "binh@example.com")
	joinRoom(t, app, h, code, members[1].Id, binhUser)

	// An là admin duy nhất và cũng là chủ phòng.
	w, _ := do(t, h, "POST", "/api/rooms/"+roomID+"/leave", tokenFor(t, an), `{}`)
	if w.Code != http.StatusOK {
		t.Fatalf("admin rời phòng: HTTP %d — %s", w.Code, w.Body.String())
	}

	// Phòng không được để trống ghế admin (§5.2 E16).
	binh, _ := app.FindRecordById("memberships", members[1].Id)
	if got := binh.GetString("role"); got != "admin" {
		t.Errorf("role của Bình = %q, muốn admin — phòng mất admin phải có người lên thay", got)
	}
	room := roomOf(t, app, roomID)
	admins := room.GetStringSlice("admin_users")
	if len(admins) != 1 || admins[0] != binhUser.Id {
		t.Errorf("admin_users = %v, muốn đúng một mình Bình", admins)
	}

	// Và Bình sửa được cài đặt phòng bằng quyền mới.
	w, _ = do(t, h, "PATCH", "/api/collections/rooms/records/"+roomID, tokenFor(t, binhUser),
		`{"name":"305 B3 (Bình quản)"}`)
	if w.Code != http.StatusOK {
		t.Errorf("admin mới sửa phòng nhận HTTP %d, muốn 200", w.Code)
	}
}

func TestNguoiCuoiCungRoiThiPhongDongBang(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	an := seedUser(t, app, "an@example.com")

	// Phòng một mình An, không có thành viên ảo nào ở lại.
	_, created := do(t, h, "POST", "/api/rooms", tokenFor(t, an),
		`{"name":"Phòng một mình","memberNames":["An"]}`)
	roomID := created["id"].(string)

	w, out := do(t, h, "POST", "/api/rooms/"+roomID+"/leave", tokenFor(t, an), `{}`)
	if w.Code != http.StatusOK {
		t.Fatalf("rời phòng: HTTP %d — %s", w.Code, w.Body.String())
	}
	if out["archived"] != true {
		t.Error("người cuối cùng rời thì phòng phải được đóng băng")
	}
	if got := roomOf(t, app, roomID).GetString("status"); got != "archived" {
		t.Errorf("status phòng = %q, muốn archived — đừng để phòng lơ lửng ở active mà không ai vào được", got)
	}
}

func TestRoiPhongNguoiNgoaiBiChan(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	an := seedUser(t, app, "an@example.com")

	_, created := do(t, h, "POST", "/api/rooms", tokenFor(t, an),
		`{"name":"305 B3","memberNames":["An","Bình"]}`)
	roomID := created["id"].(string)

	outsider := seedUser(t, app, "nguoi-la@example.com")
	w, _ := do(t, h, "POST", "/api/rooms/"+roomID+"/leave", tokenFor(t, outsider), `{}`)
	if w.Code != http.StatusForbidden {
		t.Errorf("người ngoài rời phòng nhận HTTP %d, muốn 403", w.Code)
	}
}
