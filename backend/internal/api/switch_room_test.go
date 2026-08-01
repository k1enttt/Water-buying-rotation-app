package api

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/pocketbase/pocketbase/core"
)

// makeRoom tạo một phòng do `owner` lập, trả về id và mã mời.
func makeRoom(t *testing.T, h http.Handler, owner *core.Record, name string, members ...string) (string, string) {
	t.Helper()
	list := ""
	for i, m := range members {
		if i > 0 {
			list += ","
		}
		list += fmt.Sprintf("%q", m)
	}
	_, created := do(t, h, "POST", "/api/rooms", tokenFor(t, owner),
		fmt.Sprintf(`{"name":%q,"memberNames":[%s]}`, name, list))
	return created["id"].(string), created["code"].(string)
}

func TestDaCoPhongThiLoiMoiBaoTruoc(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	an := seedUser(t, app, "an@example.com")
	binh := seedUser(t, app, "binh@example.com")

	oldID, _ := makeRoom(t, h, an, "402 A1", "An")
	_, newCode := makeRoom(t, h, binh, "305 B3", "Bình", "Ai đó")

	// An xem lời mời sang phòng của Bình: phải được báo trước là đang có phòng.
	_, preview := do(t, h, "GET", "/api/invites/"+newCode, tokenFor(t, an), "")
	cur, ok := preview["currentRoom"].(map[string]any)
	if !ok {
		t.Fatalf("lời mời không nói An đang ở phòng nào: %v", preview["currentRoom"])
	}
	if cur["id"] != oldID || cur["name"] != "402 A1" {
		t.Errorf("phòng đang ở = %v, muốn %q / 402 A1", cur, oldID)
	}
}

func TestVaoPhongThuHaiBiChanNeuChuaXacNhanRoiPhongCu(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	an := seedUser(t, app, "an@example.com")
	binh := seedUser(t, app, "binh@example.com")

	makeRoom(t, h, an, "402 A1", "An")
	_, newCode := makeRoom(t, h, binh, "305 B3", "Bình", "Ai đó")

	// Đây là lối vào thứ hai mà luật "mỗi người một phòng" từng bỏ sót: /create
	// chặn, còn link mời thì không.
	w, _ := do(t, h, "POST", "/api/invites/"+newCode+"/claim", tokenFor(t, an),
		`{"displayName":"An"}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("vào phòng thứ hai trả HTTP %d, muốn 400 — %s", w.Code, w.Body.String())
	}
	others, _ := otherMemberships(app, an.Id, "")
	if len(others) != 1 {
		t.Errorf("An đang ở %d phòng, muốn vẫn chỉ 1", len(others))
	}
}

func TestDoiPhongRoiPhongCuVaVaoPhongMoiNguyenTu(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	an := seedUser(t, app, "an@example.com")
	binh := seedUser(t, app, "binh@example.com")

	oldID, _ := makeRoom(t, h, an, "402 A1", "An", "Cường")
	newID, newCode := makeRoom(t, h, binh, "305 B3", "Bình", "Ai đó")

	w, _ := do(t, h, "POST", "/api/invites/"+newCode+"/claim", tokenFor(t, an),
		`{"displayName":"An","leaveCurrent":true}`)
	if w.Code != http.StatusOK {
		t.Fatalf("đổi phòng trả HTTP %d — %s", w.Code, w.Body.String())
	}

	// Phòng cũ: An đã rời, nhưng phòng vẫn sống vì còn Cường.
	if _, err := membershipOf(app, oldID, an.Id); err == nil {
		t.Error("An vẫn còn trong phòng cũ sau khi đổi")
	}
	old, _ := app.FindRecordById("rooms", oldID)
	if got := old.GetString("status"); got == "archived" {
		t.Error("phòng cũ bị đóng dù vẫn còn thành viên khác")
	}
	for _, u := range old.GetStringSlice("member_users") {
		if u == an.Id {
			t.Error("An vẫn nằm trong member_users của phòng cũ")
		}
	}

	// Phòng mới: đã vào được.
	if _, err := membershipOf(app, newID, an.Id); err != nil {
		t.Errorf("An chưa vào được phòng mới: %v", err)
	}
	if others, _ := otherMemberships(app, an.Id, newID); len(others) != 0 {
		t.Errorf("An còn ở %d phòng khác sau khi đổi, muốn 0", len(others))
	}
}

func TestDoiPhongKhiLaAdminCuoiCungThiNhuongQuyen(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	an := seedUser(t, app, "an@example.com")
	binh := seedUser(t, app, "binh@example.com")

	oldID, oldCode := makeRoom(t, h, an, "402 A1", "An", "Cường")
	// Cường nhận tên mình để phòng cũ còn một tài khoản thật.
	oldMembers, _ := roomMemberships(app, oldID)
	cuong := seedUser(t, app, "cuong@example.com")
	joinRoom(t, app, h, oldCode, oldMembers[1].Id, cuong)

	_, newCode := makeRoom(t, h, binh, "305 B3", "Bình", "Ai đó")
	if w, _ := do(t, h, "POST", "/api/invites/"+newCode+"/claim", tokenFor(t, an),
		`{"displayName":"An","leaveCurrent":true}`); w.Code != http.StatusOK {
		t.Fatalf("đổi phòng trả HTTP %d", w.Code)
	}

	// An là admin duy nhất của phòng cũ. Đổi phòng không được để phòng cũ mất
	// admin — luật E16 phải chạy cả trên đường này, không riêng route /leave.
	m, err := membershipOf(app, oldID, cuong.Id)
	if err != nil {
		t.Fatal(err)
	}
	if got := m.GetString("role"); got != "admin" {
		t.Errorf("Cường có vai trò %q, muốn admin — phòng cũ đang không còn ai quản trị", got)
	}
}
