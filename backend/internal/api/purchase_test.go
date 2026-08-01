package api

import (
	"errors"
	"testing"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"

	"github.com/k1enttt/water-buying-rotation-app/backend/internal/ledger"
	_ "github.com/k1enttt/water-buying-rotation-app/backend/migrations"
)

// Test ở đây chạy trên database thật để kiểm phần mà unit test của ledger không
// với tới được: hook có ghi đủ bút toán không, cache trên memberships có khớp sổ
// cái không, và transaction có cuộn lại đúng khi ghi sổ cái hỏng không.

func newTestApp(t *testing.T) core.App {
	t.Helper()
	app := core.NewBaseApp(core.BaseAppConfig{DataDir: t.TempDir()})
	t.Cleanup(func() { _ = app.ResetBootstrapState() })
	if err := app.Bootstrap(); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	if err := app.RunAppMigrations(); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	RegisterHooks(app)
	return app
}

func seedUser(t *testing.T, app core.App, email string) *core.Record {
	t.Helper()
	col, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	u := core.NewRecord(col)
	u.Set("email", email)
	u.SetPassword("khong-dung-den-vi-da-tat-dang-nhap-mat-khau")
	if err := app.Save(u); err != nil {
		t.Fatalf("tạo tài khoản %s: %v", email, err)
	}
	return u
}

// seedRoom dựng phòng và thành viên bằng đường Go, bỏ qua API rule.
func seedRoom(t *testing.T, app core.App, names ...string) (string, []string) {
	t.Helper()
	owner := seedUser(t, app, "chu-phong@example.com")

	roomCol, err := app.FindCollectionByNameOrId("rooms")
	if err != nil {
		t.Fatal(err)
	}
	room := core.NewRecord(roomCol)
	room.Set("name", "Phòng thử")
	room.Set("code", "TEST01")
	room.Set("owner", owner.Id)
	room.Set("member_users", []string{owner.Id})
	room.Set("status", "active")
	if err := app.Save(room); err != nil {
		t.Fatalf("tạo phòng: %v", err)
	}

	memberCol, err := app.FindCollectionByNameOrId("memberships")
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 0, len(names))
	for i, n := range names {
		m := core.NewRecord(memberCol)
		m.Set("room", room.Id)
		m.Set("display_name", n)
		m.Set("role", "member")
		m.Set("status", "active")
		m.Set("rotation_order", i+1)
		m.Set("joined_at", time.Now().UTC())
		if err := app.Save(m); err != nil {
			t.Fatalf("tạo thành viên %s: %v", n, err)
		}
		ids = append(ids, m.Id)
	}
	return room.Id, ids
}

func buy(t *testing.T, app core.App, roomID, buyerID string, qty int) *core.Record {
	t.Helper()
	col, err := app.FindCollectionByNameOrId("purchases")
	if err != nil {
		t.Fatal(err)
	}
	p := core.NewRecord(col)
	p.Set("room", roomID)
	p.Set("credited_to", []string{buyerID})
	p.Set("quantity", qty)
	p.Set("occurred_at", time.Now().UTC())
	p.Set("created_by", buyerID)
	p.Set("status", "confirmed")
	if err := app.Save(p); err != nil {
		t.Fatalf("ghi nhận mua: %v", err)
	}
	return p
}

func ledgerSum(t *testing.T, app core.App, roomID string) int64 {
	t.Helper()
	records, err := app.FindRecordsByFilter("turn_ledger", "room = {:room}", "", 0, 0,
		dbx.Params{"room": roomID})
	if err != nil {
		t.Fatal(err)
	}
	var total int64
	for _, r := range records {
		total += int64(r.GetFloat("delta_units"))
	}
	return total
}

func countRecords(t *testing.T, app core.App, collection, roomID string) int {
	t.Helper()
	records, err := app.FindRecordsByFilter(collection, "room = {:room}", "", 0, 0,
		dbx.Params{"room": roomID})
	if err != nil {
		t.Fatal(err)
	}
	return len(records)
}

// ---------------------------------------------------------------------------

func TestHookGhiDuButToanVaGiuBatBien(t *testing.T) {
	app := newTestApp(t)
	roomID, ids := seedRoom(t, app, "An", "Bình", "Cường")

	buy(t, app, roomID, ids[0], 1)

	// 1 bút toán đóng góp + 3 bút toán nghĩa vụ.
	if got := countRecords(t, app, "turn_ledger", roomID); got != 4 {
		t.Errorf("sổ cái có %d dòng, muốn 4", got)
	}
	if got := ledgerSum(t, app, roomID); got != 0 {
		t.Errorf("tổng sổ cái = %d, muốn 0", got)
	}

	// Cache trên memberships phải khớp §4.4: An +2/3, Bình và Cường mỗi người −1/3.
	want := map[string]int64{
		ids[0]: 2 * ledger.Unit / 3,
		ids[1]: -ledger.Unit / 3,
		ids[2]: -ledger.Unit / 3,
	}
	for id, w := range want {
		m, err := app.FindRecordById("memberships", id)
		if err != nil {
			t.Fatal(err)
		}
		if got := int64(m.GetFloat("balance_units")); got != w {
			t.Errorf("balance_units của %s = %d, muốn %d", m.GetString("display_name"), got, w)
		}
	}

	an, _ := app.FindRecordById("memberships", ids[0])
	if got := an.GetInt("purchase_count"); got != 1 {
		t.Errorf("purchase_count của An = %d, muốn 1", got)
	}
	if an.GetDateTime("last_purchased_at").IsZero() {
		t.Error("last_purchased_at của An vẫn rỗng sau khi mua")
	}
	if got := countRecords(t, app, "activity_log", roomID); got != 1 {
		t.Errorf("activity_log có %d dòng, muốn 1", got)
	}
}

func TestHookCacheKhopSoCaiSauNhieuLanMua(t *testing.T) {
	app := newTestApp(t)
	roomID, ids := seedRoom(t, app, "An", "Bình", "Cường")

	// Mua theo đúng người tới lượt, sáu vòng — giống kịch bản 1 của sim_rotation.py.
	for i := 0; i < 6; i++ {
		records, err := roomMemberships(app, roomID)
		if err != nil {
			t.Fatal(err)
		}
		members := make([]ledger.Member, 0, len(records))
		for _, r := range records {
			members = append(members, ledger.Member{
				ID:            r.Id,
				Balance:       int64(r.GetFloat("balance_units")),
				LastPurchased: r.GetDateTime("last_purchased_at").Time(),
				RotationOrder: r.GetInt("rotation_order"),
				Status:        ledger.Status(r.GetString("status")),
			})
		}
		next := ledger.NextBuyer(members)
		if next == nil {
			t.Fatal("không ai đủ điều kiện mua")
		}
		buy(t, app, roomID, next.ID, 1)
		time.Sleep(time.Millisecond) // để last_purchased_at khác nhau giữa các lần
	}

	if got := ledgerSum(t, app, roomID); got != 0 {
		t.Errorf("tổng sổ cái = %d, muốn 0", got)
	}

	// Đối chiếu từng cache với tổng bút toán thật của người đó.
	for _, id := range ids {
		entries, err := app.FindRecordsByFilter("turn_ledger", "membership = {:m}", "", 0, 0,
			dbx.Params{"m": id})
		if err != nil {
			t.Fatal(err)
		}
		var fromLedger int64
		for _, e := range entries {
			fromLedger += int64(e.GetFloat("delta_units"))
		}
		m, _ := app.FindRecordById("memberships", id)
		if cached := int64(m.GetFloat("balance_units")); cached != fromLedger {
			t.Errorf("%s: cache = %d nhưng sổ cái = %d", m.GetString("display_name"), cached, fromLedger)
		}
		if got := m.GetInt("purchase_count"); got != 2 {
			t.Errorf("%s mua %d lần, muốn 2", m.GetString("display_name"), got)
		}
	}
}

func TestHookCuonLaiCaLanMuaKhiGhiSoCaiHong(t *testing.T) {
	app := newTestApp(t)
	roomID, ids := seedRoom(t, app, "An", "Bình")

	// Giả lập ghi sổ cái hỏng. Đây chính là lý do dùng OnRecordCreateExecute chứ
	// không phải OnRecordAfterCreateSuccess: bản ghi mua phải biến mất theo.
	app.OnRecordCreateExecute("turn_ledger").BindFunc(func(e *core.RecordEvent) error {
		return errors.New("ổ đĩa hỏng giả lập")
	})

	col, _ := app.FindCollectionByNameOrId("purchases")
	p := core.NewRecord(col)
	p.Set("room", roomID)
	p.Set("credited_to", []string{ids[0]})
	p.Set("quantity", 1)
	p.Set("occurred_at", time.Now().UTC())
	p.Set("created_by", ids[0])
	p.Set("status", "confirmed")

	if err := app.Save(p); err == nil {
		t.Fatal("ghi sổ cái hỏng mà lần mua vẫn lưu thành công")
	}

	if got := countRecords(t, app, "purchases", roomID); got != 0 {
		t.Errorf("còn %d bản ghi mua sau khi cuộn lại, muốn 0", got)
	}
	if got := countRecords(t, app, "turn_ledger", roomID); got != 0 {
		t.Errorf("còn %d bút toán sau khi cuộn lại, muốn 0", got)
	}
	m, _ := app.FindRecordById("memberships", ids[0])
	if got := int64(m.GetFloat("balance_units")); got != 0 {
		t.Errorf("cache của An = %d sau khi cuộn lại, muốn 0", got)
	}
}
