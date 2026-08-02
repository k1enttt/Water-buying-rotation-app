package api

import (
	"net/http"
	"testing"

	"github.com/pocketbase/pocketbase/core"
)

// seedRoomWithMember dựng phòng "305 B3" do An làm trưởng phòng, Bình đã nhận
// tài khoản. Trả về id phòng và hai bản ghi membership theo thứ tự vòng.
func seedRoomWithMember(t *testing.T, app core.App, h http.Handler) (
	roomID string, an *core.Record, anUser *core.Record, binh *core.Record, binhUser *core.Record,
) {
	t.Helper()
	anUser = seedUser(t, app, "an@example.com")
	_, created := do(t, h, "POST", "/api/rooms", tokenFor(t, anUser),
		`{"name":"305 B3","memberNames":["An","Bình"]}`)
	roomID = created["id"].(string)
	code := created["code"].(string)

	members, err := roomMemberships(app, roomID)
	if err != nil {
		t.Fatal(err)
	}
	an, binh = members[0], members[1]

	binhUser = seedUser(t, app, "binh@example.com")
	joinRoom(t, app, h, code, binh.Id, binhUser)
	return roomID, an, anUser, binh, binhUser
}

func roleOf(t *testing.T, app core.App, membershipID string) string {
	t.Helper()
	m, err := app.FindRecordById("memberships", membershipID)
	if err != nil {
		t.Fatal(err)
	}
	return m.GetString("role")
}

func TestTransferAdminMovesAllThreeFields(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	roomID, an, anUser, binh, binhUser := seedRoomWithMember(t, app, h)

	w, _ := do(t, h, "POST", "/api/rooms/"+roomID+"/transfer", tokenFor(t, anUser),
		`{"membershipId":"`+binh.Id+`"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("chuyển quyền: HTTP %d — %s", w.Code, w.Body.String())
	}

	if got := roleOf(t, app, an.Id); got != "member" {
		t.Errorf("role của An = %q, muốn member", got)
	}
	if got := roleOf(t, app, binh.Id); got != "admin" {
		t.Errorf("role của Bình = %q, muốn admin", got)
	}

	// Cả ba chỗ phải đi cùng nhau. Bỏ sót owner là chuyển quyền giả: An vẫn xoá
	// được phòng và vẫn qua được cờ canEdit ở màn Cài đặt.
	room := roomOf(t, app, roomID)
	if got := room.GetString("owner"); got != binhUser.Id {
		t.Errorf("owner = %q, muốn %q", got, binhUser.Id)
	}
	admins := room.GetStringSlice("admin_users")
	if len(admins) != 1 || admins[0] != binhUser.Id {
		t.Errorf("admin_users = %v, muốn đúng một phần tử %q", admins, binhUser.Id)
	}
}

func TestTransferAdminRejectsNonAdmin(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	roomID, an, _, binh, binhUser := seedRoomWithMember(t, app, h)

	// Bình là thành viên thường, tự trao quyền cho chính mình.
	w, _ := do(t, h, "POST", "/api/rooms/"+roomID+"/transfer", tokenFor(t, binhUser),
		`{"membershipId":"`+binh.Id+`"}`)
	if w.Code != http.StatusForbidden {
		t.Fatalf("HTTP %d, muốn 403 — %s", w.Code, w.Body.String())
	}
	if got := roleOf(t, app, an.Id); got != "admin" {
		t.Errorf("role của An = %q, muốn giữ admin", got)
	}
	if got := roleOf(t, app, binh.Id); got != "member" {
		t.Errorf("role của Bình = %q, muốn giữ member", got)
	}
}

func TestTransferAdminRejectsSelf(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	roomID, an, anUser, _, _ := seedRoomWithMember(t, app, h)

	w, _ := do(t, h, "POST", "/api/rooms/"+roomID+"/transfer", tokenFor(t, anUser),
		`{"membershipId":"`+an.Id+`"}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("HTTP %d, muốn 400 — %s", w.Code, w.Body.String())
	}
	if got := roleOf(t, app, an.Id); got != "admin" {
		t.Errorf("role của An = %q, muốn giữ admin", got)
	}
}

func TestTransferAdminRejectsVirtualMember(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	anUser := seedUser(t, app, "an@example.com")
	_, created := do(t, h, "POST", "/api/rooms", tokenFor(t, anUser),
		`{"name":"305 B3","memberNames":["An","Cường"]}`)
	roomID := created["id"].(string)
	members, _ := roomMemberships(app, roomID)
	cuong := members[1] // chưa ai nhận tên này nên user rỗng

	w, _ := do(t, h, "POST", "/api/rooms/"+roomID+"/transfer", tokenFor(t, anUser),
		`{"membershipId":"`+cuong.Id+`"}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("HTTP %d, muốn 400 — %s", w.Code, w.Body.String())
	}
	// Trao cho thành viên ảo là trao vào chỗ trống: phòng mất trưởng phòng hẳn.
	if got := roleOf(t, app, members[0].Id); got != "admin" {
		t.Errorf("role của An = %q, muốn giữ admin", got)
	}
}

func TestTransferAdminRejectsLeftMember(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	roomID, an, anUser, binh, binhUser := seedRoomWithMember(t, app, h)

	if w, _ := do(t, h, "POST", "/api/rooms/"+roomID+"/leave", tokenFor(t, binhUser), `{}`); w.Code != http.StatusOK {
		t.Fatalf("Bình rời phòng: HTTP %d", w.Code)
	}

	w, _ := do(t, h, "POST", "/api/rooms/"+roomID+"/transfer", tokenFor(t, anUser),
		`{"membershipId":"`+binh.Id+`"}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("HTTP %d, muốn 400 — %s", w.Code, w.Body.String())
	}
	if got := roleOf(t, app, an.Id); got != "admin" {
		t.Errorf("role của An = %q, muốn giữ admin", got)
	}
}

// Canh cái lỗ mà migration 1785672000 vừa vá: trước đó UpdateRule của
// memberships là roomMemberRule, tức mọi thành viên phòng PATCH được mọi bản ghi
// trong phòng — kể cả tự đặt role="admin". Thiếu test này thì một migration sau
// lỡ tay mở lại rule mà không ai biết.
func TestMemberCannotWriteOtherMembership(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	_, an, _, binh, binhUser := seedRoomWithMember(t, app, h)

	for _, tc := range []struct {
		ten    string
		target string
		body   string
	}{
		{"tự phong mình làm admin", binh.Id, `{"role":"admin"}`},
		{"đổi tên người khác", an.Id, `{"display_name":"Ai đó"}`},
		{"ghi đè bộ đếm của người khác", an.Id, `{"purchase_count":99}`},
	} {
		t.Run(tc.ten, func(t *testing.T) {
			w, _ := do(t, h, "PATCH", "/api/collections/memberships/records/"+tc.target,
				tokenFor(t, binhUser), tc.body)
			if w.Code < 400 {
				t.Fatalf("HTTP %d — thành viên thường không được ghi vào memberships", w.Code)
			}
		})
	}

	if got := roleOf(t, app, binh.Id); got != "member" {
		t.Errorf("role của Bình = %q, muốn vẫn là member", got)
	}
	anRec, _ := app.FindRecordById("memberships", an.Id)
	if got := anRec.GetString("display_name"); got != "An" {
		t.Errorf("display_name của An = %q, muốn giữ nguyên", got)
	}
	if got := anRec.GetInt("purchase_count"); got == 99 {
		t.Error("purchase_count của An bị ghi đè")
	}
}
