package api

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

func notificationsOf(t *testing.T, app core.App, membershipID string) []*core.Record {
	t.Helper()
	out, err := app.FindRecordsByFilter("notifications", "recipient = {:m}", "-created", 0, 0,
		dbx.Params{"m": membershipID})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// joinRoom cho một tài khoản nhận một thành viên ảo, trả về membership đã gắn.
func joinRoom(t *testing.T, app core.App, h http.Handler, code, membershipID string, user *core.Record) string {
	t.Helper()
	w, _ := do(t, h, "POST", "/api/invites/"+code+"/claim", tokenFor(t, user),
		`{"membershipId":"`+membershipID+`"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("nhận tên: HTTP %d — %s", w.Code, w.Body.String())
	}
	return membershipID
}

// ---------------------------------------------------------------------------

func TestHuychGuiThongBaoVaoHopThu(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	an := seedUser(t, app, "an@example.com")

	_, created := do(t, h, "POST", "/api/rooms", tokenFor(t, an),
		`{"name":"305 B3","memberNames":["An","Bình"]}`)
	roomID, code := created["id"].(string), created["code"].(string)
	members, _ := roomMemberships(app, roomID)

	binhUser := seedUser(t, app, "binh@example.com")
	binhID := joinRoom(t, app, h, code, members[1].Id, binhUser)

	w, out := do(t, h, "POST", "/api/rooms/"+roomID+"/nudge", tokenFor(t, an),
		`{"membershipId":"`+binhID+`","note":"Nhà hết nước rồi bạn ơi"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("huých: HTTP %d — %s", w.Code, w.Body.String())
	}
	if out["recipient"] != "Bình" {
		t.Errorf("người nhận = %v, muốn Bình", out["recipient"])
	}

	inbox := notificationsOf(t, app, binhID)
	if len(inbox) != 1 {
		t.Fatalf("hộp thư của Bình có %d thư, muốn 1", len(inbox))
	}
	n := inbox[0]
	if got := n.GetString("type"); got != "nudge" {
		t.Errorf("loại = %q, muốn nudge", got)
	}
	if got := n.GetString("title"); got != "An huých bạn 👋" {
		t.Errorf("tiêu đề = %q", got)
	}
	// Câu nhắn người huých tự viết phải tới nguyên vẹn.
	if got := n.GetString("body"); got != "Nhà hết nước rồi bạn ơi" {
		t.Errorf("nội dung = %q, muốn đúng câu người gửi viết", got)
	}
	if !n.GetDateTime("read_at").IsZero() {
		t.Error("thư mới phải ở trạng thái chưa đọc")
	}
}

func TestHuychDeTrongThiDungCauMacDinh(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	an := seedUser(t, app, "an@example.com")

	_, created := do(t, h, "POST", "/api/rooms", tokenFor(t, an),
		`{"name":"305 B3","memberNames":["An","Bình"]}`)
	roomID, code := created["id"].(string), created["code"].(string)
	members, _ := roomMemberships(app, roomID)
	binhID := joinRoom(t, app, h, code, members[1].Id, seedUser(t, app, "binh@example.com"))

	// An mua một bình để lượt chuyển sang Bình — nếu không thì chính An đang tới
	// lượt, và huých "người tới lượt" sẽ thành tự huých mình.
	buy(t, app, roomID, members[0].Id, 1)

	// Không truyền membershipId: phải tự huých đúng người đang tới lượt.
	w, _ := do(t, h, "POST", "/api/rooms/"+roomID+"/nudge", tokenFor(t, an), `{}`)
	if w.Code != http.StatusOK {
		t.Fatalf("huých: HTTP %d — %s", w.Code, w.Body.String())
	}
	inbox := notificationsOf(t, app, binhID)
	if len(inbox) != 1 {
		t.Fatalf("hộp thư của Bình có %d thư, muốn 1 — huých không chỉ định ai phải nhắm người tới lượt", len(inbox))
	}
	if got := inbox[0].GetString("body"); got != defaultNudgeNote {
		t.Errorf("nội dung = %q, muốn câu mặc định %q", got, defaultNudgeNote)
	}
}

func TestHuychNguoiChuaCaiAppBiChan(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	an := seedUser(t, app, "an@example.com")

	_, created := do(t, h, "POST", "/api/rooms", tokenFor(t, an),
		`{"name":"305 B3","memberNames":["An","Bình"]}`)
	roomID := created["id"].(string)
	members, _ := roomMemberships(app, roomID)

	// Bình vẫn là thành viên ảo, chưa ai nhận.
	w, _ := do(t, h, "POST", "/api/rooms/"+roomID+"/nudge", tokenFor(t, an),
		`{"membershipId":"`+members[1].Id+`"}`)
	if w.Code != http.StatusBadRequest {
		t.Errorf("huých thành viên ảo trả HTTP %d, muốn 400 — không có ai để báo", w.Code)
	}
	if n := notificationsOf(t, app, members[1].Id); len(n) != 0 {
		t.Errorf("đã tạo %d thư cho người không có tài khoản", len(n))
	}
}

func TestHuychChanTuHuychVaNguoiNgoaiPhong(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	an := seedUser(t, app, "an@example.com")

	_, created := do(t, h, "POST", "/api/rooms", tokenFor(t, an),
		`{"name":"305 B3","memberNames":["An","Bình"]}`)
	roomID := created["id"].(string)
	members, _ := roomMemberships(app, roomID)

	w, _ := do(t, h, "POST", "/api/rooms/"+roomID+"/nudge", tokenFor(t, an),
		`{"membershipId":"`+members[0].Id+`"}`)
	if w.Code != http.StatusBadRequest {
		t.Errorf("tự huých mình trả HTTP %d, muốn 400", w.Code)
	}

	outsider := seedUser(t, app, "nguoi-la@example.com")
	w, _ = do(t, h, "POST", "/api/rooms/"+roomID+"/nudge", tokenFor(t, outsider), `{}`)
	if w.Code != http.StatusForbidden {
		t.Errorf("người ngoài phòng huých trả HTTP %d, muốn 403", w.Code)
	}
}

func TestHopThuChiChinhChuDocDuoc(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	an := seedUser(t, app, "an@example.com")

	_, created := do(t, h, "POST", "/api/rooms", tokenFor(t, an),
		`{"name":"305 B3","memberNames":["An","Bình"]}`)
	roomID, code := created["id"].(string), created["code"].(string)
	members, _ := roomMemberships(app, roomID)
	binhUser := seedUser(t, app, "binh@example.com")
	joinRoom(t, app, h, code, members[1].Id, binhUser)

	if w, _ := do(t, h, "POST", "/api/rooms/"+roomID+"/nudge", tokenFor(t, an),
		`{"membershipId":"`+members[1].Id+`","note":"dậy đi"}`); w.Code != http.StatusOK {
		t.Fatalf("huých: HTTP %d — %s", w.Code, w.Body.String())
	}

	// Bình đọc được thư của mình.
	_, mine := do(t, h, "GET", "/api/collections/notifications/records", tokenFor(t, binhUser), "")
	if got := mine["totalItems"]; got != float64(1) {
		t.Errorf("Bình thấy %v thư, muốn 1", got)
	}

	// An ở CÙNG phòng nhưng không được đọc hộp thư của Bình.
	_, theirs := do(t, h, "GET", "/api/collections/notifications/records", tokenFor(t, an), "")
	if got := theirs["totalItems"]; got != float64(0) {
		t.Errorf("An thấy %v thư của người khác, muốn 0 — hộp thư là riêng tư", got)
	}
}

func TestGioYenLangHoanThongBao(t *testing.T) {
	cases := []struct {
		ten      string
		quiet    string
		gio      int
		phut     int
		muonHoan bool
	}{
		{"trong khoảng vắt qua nửa đêm, lúc 23h", `{"from":"22:00","to":"07:00"}`, 23, 0, true},
		{"trong khoảng vắt qua nửa đêm, lúc 3h sáng", `{"from":"22:00","to":"07:00"}`, 3, 0, true},
		{"ngoài khoảng, lúc 12h trưa", `{"from":"22:00","to":"07:00"}`, 12, 0, false},
		{"đúng mốc kết thúc thì hết yên lặng", `{"from":"22:00","to":"07:00"}`, 7, 0, false},
		{"đã tắt giờ yên lặng", `{"from":"22:00","to":"07:00","enabled":false}`, 23, 0, false},
		{"khoảng trong ngày, đang ở giữa", `{"from":"13:00","to":"14:00"}`, 13, 30, true},
		{"chưa cấu hình gì", ``, 23, 0, false},
	}

	app := newTestApp(t)
	for i, c := range cases {
		t.Run(c.ten, func(t *testing.T) {
			user := seedUser(t, app, fmt.Sprintf("quiet%d@example.com", i))
			if c.quiet != "" {
				user.Set("quiet_hours", []byte(c.quiet))
				if err := app.Save(user); err != nil {
					t.Fatal(err)
				}
			}
			now := time.Date(2026, 8, 1, c.gio, c.phut, 0, 0, time.UTC)
			until, quiet := quietUntil(user, now)
			if quiet != c.muonHoan {
				t.Fatalf("hoãn = %v, muốn %v", quiet, c.muonHoan)
			}
			if quiet && !until.After(now) {
				t.Errorf("mốc hết hoãn %v không sau thời điểm hiện tại %v", until, now)
			}
		})
	}
}
