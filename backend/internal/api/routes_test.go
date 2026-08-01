package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
)

// Test route đi qua đúng lớp HTTP thật, vì thứ cần kiểm ở đây là phân quyền:
// API rule của collection KHÔNG tự áp cho route tự viết, nên mỗi handler phải tự
// chặn người ngoài phòng. Bỏ sót một chỗ là lộ dữ liệu cả phòng.

func newTestServer(t *testing.T, app core.App) http.Handler {
	t.Helper()
	r, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	RegisterRoutes(&core.ServeEvent{App: app, Router: r})
	mux, err := r.BuildMux()
	if err != nil {
		t.Fatal(err)
	}
	return mux
}

func tokenFor(t *testing.T, user *core.Record) string {
	t.Helper()
	tok, err := user.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func do(t *testing.T, h http.Handler, method, url, token, body string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, url, nil)
	} else {
		r = httptest.NewRequest(method, url, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		r.Header.Set("Authorization", token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	out := map[string]any{}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w, out
}

// ---------------------------------------------------------------------------

func TestRouteTaoPhongVaTraMaSauKyTu(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	user := seedUser(t, app, "an@example.com")

	w, out := do(t, h, "POST", "/api/rooms", tokenFor(t, user),
		`{"name":"305 B3","unitLabel":"bình 20L","memberNames":["An","Bình","Cường"]}`)
	if w.Code != http.StatusOK {
		t.Fatalf("HTTP %d, muốn 200 — body: %s", w.Code, w.Body.String())
	}

	code, _ := out["code"].(string)
	if len(code) != roomCodeLength {
		t.Errorf("mã phòng %q dài %d ký tự, muốn %d", code, len(code), roomCodeLength)
	}
	for _, c := range code {
		if !strings.ContainsRune(codeAlphabet, c) {
			t.Errorf("mã phòng chứa ký tự %q ngoài bảng chữ cái", c)
		}
	}

	roomID, _ := out["id"].(string)
	members, err := roomMemberships(app, roomID)
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != 3 {
		t.Fatalf("phòng có %d thành viên, muốn 3", len(members))
	}
	// Người tạo là thành viên số 1, đã gắn tài khoản và là admin; hai người còn
	// lại là thành viên ảo chờ nhận.
	if members[0].GetString("user") != user.Id || members[0].GetString("role") != "admin" {
		t.Error("thành viên số 1 phải là người tạo và là admin")
	}
	for _, m := range members[1:] {
		if m.GetString("user") != "" {
			t.Errorf("%s phải là thành viên ảo chưa ai nhận", m.GetString("display_name"))
		}
	}
}

func TestRouteTaoPhongBoTenTrungVaTenRong(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	user := seedUser(t, app, "an@example.com")

	_, out := do(t, h, "POST", "/api/rooms", tokenFor(t, user),
		`{"name":"305 B3","memberNames":["An"," an ","","Bình"]}`)

	members, _ := roomMemberships(app, out["id"].(string))
	if len(members) != 2 {
		names := []string{}
		for _, m := range members {
			names = append(names, m.GetString("display_name"))
		}
		t.Errorf("phòng có %d thành viên (%v), muốn 2 — 'an' trùng 'An', chuỗi rỗng bị bỏ", len(members), names)
	}
}

func TestRouteNextChanNguoiNgoaiPhong(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	roomID, _ := seedRoom(t, app, "An", "Bình")
	outsider := seedUser(t, app, "nguoi-la@example.com")

	w, _ := do(t, h, "GET", "/api/rooms/"+roomID+"/next", tokenFor(t, outsider), "")
	if w.Code != http.StatusForbidden {
		t.Errorf("người ngoài phòng nhận HTTP %d, muốn 403", w.Code)
	}

	w, _ = do(t, h, "GET", "/api/rooms/"+roomID+"/next", "", "")
	if w.Code != http.StatusUnauthorized {
		t.Errorf("chưa đăng nhập nhận HTTP %d, muốn 401", w.Code)
	}
}

func TestRouteNextTraNguoiToiLuotVaSoBinhConThieu(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	user := seedUser(t, app, "an@example.com")

	_, created := do(t, h, "POST", "/api/rooms", tokenFor(t, user),
		`{"name":"305 B3","memberNames":["An","Bình","Cường"]}`)
	roomID := created["id"].(string)

	members, _ := roomMemberships(app, roomID)
	buy(t, app, roomID, members[0].Id, 1) // An mua bình đầu

	w, out := do(t, h, "GET", "/api/rooms/"+roomID+"/next", tokenFor(t, user), "")
	if w.Code != http.StatusOK {
		t.Fatalf("HTTP %d — body: %s", w.Code, w.Body.String())
	}

	next, _ := out["next"].(map[string]any)
	if next == nil {
		t.Fatal("next rỗng, muốn Bình")
	}
	if got := next["displayName"]; got != "Bình" {
		t.Errorf("tới lượt %v, muốn Bình", got)
	}
	// An là người gọi và không phải người tới lượt.
	if next["isYou"] != false {
		t.Error("isYou phải false vì An không phải người tới lượt")
	}
	// Bình đang ở −1/3 lượt, làm tròn ra 0 bình — không được lộ số phân số.
	if got := next["shortfallBottles"]; got != float64(0) {
		t.Errorf("shortfallBottles = %v, muốn 0", got)
	}
	if _, leaked := next["balance"]; leaked {
		t.Error("không được trả điểm cân bằng thô ra frontend (§4.6)")
	}

	queue, _ := out["queue"].([]any)
	if len(queue) != 3 {
		t.Errorf("hàng chờ có %d người, muốn 3", len(queue))
	}
}

func TestRouteMoiVaNhanTenGiuNguyenLichSu(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	owner := seedUser(t, app, "an@example.com")

	_, created := do(t, h, "POST", "/api/rooms", tokenFor(t, owner),
		`{"name":"305 B3","memberNames":["An","Bình","Cường"]}`)
	roomID, code := created["id"].(string), created["code"].(string)

	// An ghi hộ hai bình cho Bình khi Bình chưa cài app.
	members, _ := roomMemberships(app, roomID)
	binh := members[1]
	buy(t, app, roomID, binh.Id, 1)
	buy(t, app, roomID, binh.Id, 1)

	binhUser := seedUser(t, app, "binh@example.com")
	binhToken := tokenFor(t, binhUser)

	w, preview := do(t, h, "GET", "/api/invites/"+code, binhToken, "")
	if w.Code != http.StatusOK {
		t.Fatalf("xem trước lời mời: HTTP %d — %s", w.Code, w.Body.String())
	}
	if preview["roomName"] != "305 B3" {
		t.Errorf("roomName = %v, muốn 305 B3", preview["roomName"])
	}
	list, _ := preview["members"].([]any)
	if len(list) != 3 {
		t.Fatalf("xem trước có %d thành viên, muốn 3", len(list))
	}
	first, _ := list[0].(map[string]any)
	if first["claimed"] != true {
		t.Error("An đã có tài khoản nên phải bị đánh dấu claimed")
	}
	second, _ := list[1].(map[string]any)
	if second["purchaseCount"] != float64(2) {
		t.Errorf("Bình có purchaseCount = %v, muốn 2 — lịch sử ghi hộ phải hiện ra", second["purchaseCount"])
	}

	// Nhận đúng tên mình.
	w, claimed := do(t, h, "POST", "/api/invites/"+code+"/claim", binhToken,
		`{"membershipId":"`+binh.Id+`"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("nhận tên: HTTP %d — %s", w.Code, w.Body.String())
	}
	if claimed["membershipId"] != binh.Id {
		t.Error("phải nhận đúng membership cũ chứ không tạo mới")
	}

	// Lịch sử giữ nguyên: vẫn đúng hai lần mua, không mất bút toán nào.
	fresh, _ := app.FindRecordById("memberships", binh.Id)
	if fresh.GetString("user") != binhUser.Id {
		t.Error("membership chưa gắn vào tài khoản Bình")
	}
	if got := fresh.GetInt("purchase_count"); got != 2 {
		t.Errorf("purchase_count sau khi nhận = %d, muốn 2", got)
	}

	// Nhận xong thì đọc được phòng qua route thường.
	w, _ = do(t, h, "GET", "/api/rooms/"+roomID+"/next", binhToken, "")
	if w.Code != http.StatusOK {
		t.Errorf("sau khi nhận tên vẫn nhận HTTP %d ở /next", w.Code)
	}
}

func TestRouteKhongNhanDuocTenNguoiKhacDaLay(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	owner := seedUser(t, app, "an@example.com")

	_, created := do(t, h, "POST", "/api/rooms", tokenFor(t, owner),
		`{"name":"305 B3","memberNames":["An","Bình"]}`)
	code := created["code"].(string)
	members, _ := roomMemberships(app, created["id"].(string))

	other := seedUser(t, app, "nguoi-khac@example.com")
	w, _ := do(t, h, "POST", "/api/invites/"+code+"/claim", tokenFor(t, other),
		`{"membershipId":"`+members[0].Id+`"}`)
	if w.Code != http.StatusBadRequest {
		t.Errorf("nhận tên đã có chủ trả HTTP %d, muốn 400", w.Code)
	}
}

func TestRouteMaPhongSaiTra404(t *testing.T) {
	app := newTestApp(t)
	h := newTestServer(t, app)
	user := seedUser(t, app, "an@example.com")

	// Màn 02 dựa đúng vào 404 này để hiện lỗi ngay dưới ô nhập mà không chuyển màn.
	w, _ := do(t, h, "GET", "/api/invites/KHONGCO", tokenFor(t, user), "")
	if w.Code != http.StatusNotFound {
		t.Errorf("mã sai trả HTTP %d, muốn 404", w.Code)
	}
}

func TestMaPhongKhongTrungNhau(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 2000; i++ {
		c, err := newRoomCode()
		if err != nil {
			t.Fatal(err)
		}
		if seen[c] {
			t.Fatalf("mã %q sinh trùng sau %d lần", c, i)
		}
		seen[c] = true
	}
}
