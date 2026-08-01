package ledger

import (
	"strconv"
	"testing"
	"time"
)

// Chín kịch bản dưới đây port từ docs/sim_rotation.py. Sau mỗi bước, checkZero
// kiểm tra bất biến của toàn hệ thống: tổng mọi bút toán của một phòng = 0.

type room struct {
	t       *testing.T
	members []Member
	ledger  []Entry
	clock   time.Time
	bought  map[string]int
}

func newRoom(t *testing.T, names ...string) *room {
	t.Helper()
	r := &room{
		t:      t,
		clock:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		bought: map[string]int{},
	}
	for i, n := range names {
		r.members = append(r.members, Member{ID: n, RotationOrder: i + 1, Status: Active})
	}
	return r
}

func (r *room) join(name string) {
	r.members = append(r.members, Member{
		ID: name, RotationOrder: len(r.members) + 1, Status: Active,
	})
}

func (r *room) setStatus(id string, s Status) {
	for i := range r.members {
		if r.members[i].ID == id {
			r.members[i].Status = s
			return
		}
	}
	r.t.Fatalf("không có thành viên %q", id)
}

// buy ghi nhận một lần mua và trả về các bút toán đã sinh, để kịch bản hủy dùng lại.
func (r *room) buy(qty int, creditedTo ...string) []Entry {
	r.clock = r.clock.Add(time.Hour)
	e := PostPurchase(creditedTo, qty, r.members)
	r.post(e)
	for _, id := range creditedTo {
		r.bought[id]++
	}
	return e
}

// buyNext ghi nhận lần mua cho đúng người đang tới lượt, và trả về tên người đó.
func (r *room) buyNext() string {
	next := NextBuyer(r.members)
	if next == nil {
		r.t.Fatal("không ai đủ điều kiện mua")
	}
	r.buy(1, next.ID)
	return next.ID
}

func (r *room) post(entries []Entry) {
	r.ledger = append(r.ledger, entries...)
	Apply(r.members, entries, r.clock)
	r.checkZero()
}

func (r *room) checkZero() {
	r.t.Helper()
	if got := Sum(r.ledger); got != 0 {
		r.t.Fatalf("tổng sổ cái phải = 0, đang là %d", got)
	}
}

func (r *room) balance(id string) int64 {
	for _, m := range r.members {
		if m.ID == id {
			return m.Balance
		}
	}
	r.t.Fatalf("không có thành viên %q", id)
	return 0
}

func (r *room) next() string {
	if n := NextBuyer(r.members); n != nil {
		return n.ID
	}
	return ""
}

func (r *room) queue(k int) []string {
	out := []string{}
	for _, m := range Queue(r.members, k) {
		out = append(out, m.ID)
	}
	return out
}

func (r *room) wantBalances(want map[string]int64) {
	r.t.Helper()
	for id, w := range want {
		if got := r.balance(id); got != w {
			r.t.Errorf("balance(%s) = %s, muốn %s", id, turns(got), turns(w))
		}
	}
}

// turns đổi đơn vị nội bộ ra số lượt đọc được, chỉ dùng trong thông báo lỗi.
func turns(v int64) string {
	return strconv.FormatFloat(float64(v)/float64(Unit), 'f', 3, 64)
}

// ---------------------------------------------------------------------------

func TestS1_BasicRotationThreeMembers(t *testing.T) {
	r := newRoom(t, "an", "binh", "cuong")
	if got := r.next(); got != "an" {
		t.Fatalf("lượt đầu tiên = %q, muốn an", got)
	}
	want := []string{"an", "binh", "cuong", "an", "binh", "cuong"}
	for i, w := range want {
		if got := r.buyNext(); got != w {
			t.Fatalf("lần mua #%d do %q, muốn %q", i+1, got, w)
		}
	}
	r.wantBalances(map[string]int64{"an": 0, "binh": 0, "cuong": 0})
}

func TestS2_BuyOnBehalfWithDebt(t *testing.T) {
	// Tái hiện đúng bảng §4.4 của đặc tả.
	r := newRoom(t, "an", "binh", "cuong")

	r.buy(1, "an")
	r.wantBalances(map[string]int64{"an": 2 * Unit / 3, "binh": -Unit / 3, "cuong": -Unit / 3})
	if got := r.next(); got != "binh" {
		t.Fatalf("sau bình #1 tới lượt %q, muốn binh", got)
	}

	// Bình đi thực tập, Cường mua hộ và ghi nợ (E1).
	r.buy(1, "cuong")
	r.wantBalances(map[string]int64{"an": Unit / 3, "binh": -2 * Unit / 3, "cuong": Unit / 3})
	if got := r.next(); got != "binh" {
		t.Fatalf("mua hộ xong tới lượt %q, muốn binh — bù trừ phải nhận ra Cường đã ứng trước", got)
	}

	// Bình về, trả nợ lượt.
	r.buy(1, "binh")
	r.wantBalances(map[string]int64{"an": 0, "binh": 0, "cuong": 0})
	if got := r.next(); got != "an" {
		t.Fatalf("hòa cả phòng thì tới lượt %q, muốn an (lâu chưa mua nhất)", got)
	}

	r.buy(1, "an")
	if got := r.next(); got != "cuong" {
		t.Fatalf("tới lượt %q, muốn cuong — Bình và Cường thiếu bằng nhau nhưng Cường lâu chưa mua hơn", got)
	}
}

func TestS3_BuyOnBehalfCreditedToRequester(t *testing.T) {
	// E2: Bình bận nhờ Cường khiêng, lượt vẫn tính cho Bình. Người đi khiêng
	// không xuất hiện trong sổ cái — chỉ là ghi nhận xã giao.
	r := newRoom(t, "an", "binh", "cuong")
	r.buy(1, "an")
	r.buy(1, "binh") // fulfilled_by = cuong, không ảnh hưởng bút toán

	r.wantBalances(map[string]int64{"an": Unit / 3, "binh": Unit / 3, "cuong": -2 * Unit / 3})
	if got := r.next(); got != "cuong" {
		t.Fatalf("tới lượt %q, muốn cuong", got)
	}
}

func TestS4_LongAbsenceAccruesNoDebt(t *testing.T) {
	// E8: về quê, không uống nước ở phòng → không chịu nghĩa vụ, quay lại là hòa.
	r := newRoom(t, "an", "binh", "cuong")
	for i := 0; i < 3; i++ {
		r.buyNext()
	}
	r.wantBalances(map[string]int64{"an": 0, "binh": 0, "cuong": 0})

	r.setStatus("binh", Unavailable)
	for _, q := range r.queue(3) {
		if q == "binh" {
			t.Fatal("người vắng mặt không được nằm trong hàng chờ")
		}
	}
	for i := 0; i < 4; i++ {
		r.buyNext()
	}

	r.setStatus("binh", Active)
	if got := r.balance("binh"); got != 0 {
		t.Errorf("balance(binh) = %s sau khi vắng 4 bình, muốn 0 — vắng mặt không tích nợ", turns(got))
	}
}

func TestS5_BusyMemberAsksForHelpInsteadOfLeavingQueue(t *testing.T) {
	// Thay cho E9 đã bỏ: người ốm cứ để active, dùng E2 nhờ người khác khiêng.
	// Lượt vẫn tính cho họ nên họ không tích nợ, và cũng không uống nước chùa.
	r := newRoom(t, "an", "binh", "cuong")
	r.buy(1, "an")
	if got := r.next(); got != "binh" {
		t.Fatalf("tới lượt %q, muốn binh", got)
	}

	r.buy(1, "binh") // Cường khiêng giùm, lượt tính cho Bình
	r.wantBalances(map[string]int64{"an": Unit / 3, "binh": Unit / 3, "cuong": -2 * Unit / 3})
	if got := r.balance("binh"); got < 0 {
		t.Errorf("balance(binh) = %s, không được âm khi đã được ghi công", turns(got))
	}
}

func TestS6_NewMemberJoinsMidway(t *testing.T) {
	// E11: khởi tạo balance = 0, chỉ chịu nghĩa vụ từ các bình mua sau khi vào.
	r := newRoom(t, "an", "binh", "cuong")
	for i := 0; i < 6; i++ {
		r.buyNext()
	}
	r.wantBalances(map[string]int64{"an": 0, "binh": 0, "cuong": 0})

	r.join("dung")
	if got := r.balance("dung"); got != 0 {
		t.Fatalf("thành viên mới vào với balance %s, muốn 0", turns(got))
	}

	for i := 0; i < 4; i++ {
		r.buyNext()
	}
	r.wantBalances(map[string]int64{"an": 0, "binh": 0, "cuong": 0, "dung": 0})
	if r.bought["dung"] != 1 {
		t.Errorf("Dung mua %d bình trong vòng đầu, muốn 1", r.bought["dung"])
	}
}

func TestS7_LeavingWhileInDebt(t *testing.T) {
	// E12(a): xóa nợ, phần thiếu chia đều cho người ở lại.
	r := newRoom(t, "an", "binh", "cuong")
	r.buy(1, "an")
	r.buy(1, "an")
	r.buy(1, "cuong")
	r.wantBalances(map[string]int64{"an": Unit, "binh": -Unit, "cuong": 0})

	debt := r.balance("binh")
	r.setStatus("binh", Left)
	stayed := []string{"an", "cuong"}

	entries := []Entry{{"binh", -debt, LeaveWriteoff}}
	for i, d := range SplitExact(debt, len(stayed)) {
		entries = append(entries, Entry{stayed[i], d, LeaveWriteoff})
	}
	r.post(entries)

	r.wantBalances(map[string]int64{"binh": 0, "an": Unit / 2, "cuong": -Unit / 2})
	if got := r.next(); got != "cuong" {
		t.Fatalf("tới lượt %q, muốn cuong", got)
	}
}

func TestS8_SharedPurchaseMultipleBottlesAndVoid(t *testing.T) {
	r := newRoom(t, "an", "binh", "cuong")

	// E4: An và Bình cùng khiêng một bình → mỗi người nửa lượt.
	r.buy(1, "an", "binh")
	r.wantBalances(map[string]int64{"an": Unit / 6, "binh": Unit / 6, "cuong": -Unit / 3})

	// E5: Cường mua liền 2 bình.
	second := r.buy(2, "cuong")
	r.wantBalances(map[string]int64{"an": -Unit / 2, "binh": -Unit / 2, "cuong": Unit})

	// E20: hủy lần mua thứ hai → về đúng trạng thái trước đó, không xóa dòng nào.
	before := len(r.ledger)
	r.post(Void(second))
	r.wantBalances(map[string]int64{"an": Unit / 6, "binh": Unit / 6, "cuong": -Unit / 3})

	if want := before + len(second); len(r.ledger) != want {
		t.Errorf("sổ cái có %d dòng, muốn %d — hủy phải ghi thêm chứ không xóa", len(r.ledger), want)
	}
}

func TestS9_FourMembersFortyBottlesNoDrift(t *testing.T) {
	r := newRoom(t, "n1", "n2", "n3", "n4")
	for i := 0; i < 40; i++ {
		r.buyNext()
	}

	for _, m := range r.members {
		if r.bought[m.ID] != 10 {
			t.Errorf("%s mua %d bình, muốn đúng 10", m.ID, r.bought[m.ID])
		}
		if m.Balance != 0 {
			t.Errorf("balance(%s) = %d đơn vị, muốn 0 tuyệt đối", m.ID, m.Balance)
		}
	}
}

// ---------------------------------------------------------------------------

func TestWhyNextNoiDungTieuChiDaQuyetDinh(t *testing.T) {
	// Ba tiêu chí của §4.2, mỗi cái một tình huống nhận ra được.
	base := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)

	t.Run("thiếu nhiều nhất phòng", func(t *testing.T) {
		_, got := WhyNext([]Member{
			{ID: "a", Balance: 0, RotationOrder: 1, Status: Active},
			{ID: "b", Balance: -Unit, RotationOrder: 2, Status: Active},
		})
		if got != ByBalance {
			t.Errorf("tiêu chí = %q, muốn %q", got, ByBalance)
		}
	})

	t.Run("thiếu bằng nhau thì ai lâu chưa mua", func(t *testing.T) {
		who, got := WhyNext([]Member{
			{ID: "a", Balance: 0, LastPurchased: base, RotationOrder: 2, Status: Active},
			{ID: "b", Balance: 0, LastPurchased: base.Add(time.Hour), RotationOrder: 1, Status: Active},
		})
		if got != ByLastPurchased {
			t.Errorf("tiêu chí = %q, muốn %q", got, ByLastPurchased)
		}
		// Chọn theo lần mua chứ không theo thứ tự vòng, dù b đứng trước trong vòng.
		if who.ID != "a" {
			t.Errorf("chọn %q, muốn a", who.ID)
		}
	})

	t.Run("hòa cả hai thì theo thứ tự vòng", func(t *testing.T) {
		who, got := WhyNext([]Member{
			{ID: "a", Balance: 0, LastPurchased: base, RotationOrder: 2, Status: Active},
			{ID: "b", Balance: 0, LastPurchased: base, RotationOrder: 1, Status: Active},
		})
		if got != ByRotation {
			t.Errorf("tiêu chí = %q, muốn %q", got, ByRotation)
		}
		if who.ID != "b" {
			t.Errorf("chọn %q, muốn b", who.ID)
		}
	})

	t.Run("chỉ còn một người đủ điều kiện", func(t *testing.T) {
		_, got := WhyNext([]Member{
			{ID: "a", Status: Active},
			{ID: "b", Status: Unavailable},
		})
		if got != OnlyCandidate {
			t.Errorf("tiêu chí = %q, muốn %q", got, OnlyCandidate)
		}
	})

	t.Run("không ai đủ điều kiện", func(t *testing.T) {
		who, got := WhyNext([]Member{{ID: "a", Status: Unavailable}})
		if who != nil || got != "" {
			t.Errorf("muốn nil và tiêu chí rỗng, được %v / %q", who, got)
		}
	})
}

func TestShortfallDoiRaSoBinh(t *testing.T) {
	// Các mốc lấy thẳng từ bảng §4.4 và màn "Vì sao?" của mockup: An đúng phần,
	// Bình thiếu 1, Cường dư 1 — không bao giờ lộ số phân số ra giao diện.
	cases := []struct {
		name    string
		balance int64
		want    int
	}{
		{"đúng phần", 0, 0},
		{"thiếu 1/3 bình vẫn coi là đúng phần", -Unit / 3, 0},
		{"thiếu 2/3 bình làm tròn thành thiếu 1", -2 * Unit / 3, 1},
		{"thiếu đúng nửa bình làm tròn ra xa số 0", -Unit / 2, 1},
		{"thiếu 1 bình", -Unit, 1},
		{"thiếu 2 bình", -2 * Unit, 2},
		{"dư 2/3 bình làm tròn thành dư 1", 2 * Unit / 3, -1},
		{"dư 1 bình", Unit, -1},
		{"dư 1/3 bình vẫn coi là đúng phần", Unit / 3, 0},
	}
	for _, c := range cases {
		if got := Shortfall(c.balance); got != c.want {
			t.Errorf("%s: Shortfall(%s) = %d, muốn %d", c.name, turns(c.balance), got, c.want)
		}
	}
}

func TestSplitExactAlwaysMatchesTotal(t *testing.T) {
	// Phòng > 16 người mới sinh số dư. Dù dương hay âm, tổng phải khớp tuyệt đối.
	for _, total := range []int64{Unit, -Unit, 7 * Unit, -3 * Unit} {
		for n := 1; n <= 40; n++ {
			parts := SplitExact(total, n)
			var sum int64
			for _, p := range parts {
				sum += p
			}
			if sum != total {
				t.Fatalf("SplitExact(%d, %d) tổng = %d, muốn %d", total, n, sum, total)
			}
		}
	}
}

func TestNoEligibleBuyer(t *testing.T) {
	// E28: cả phòng vắng mặt → không có người tới lượt, hàng chờ rỗng.
	r := newRoom(t, "an", "binh")
	r.setStatus("an", Unavailable)
	r.setStatus("binh", Unavailable)

	if n := NextBuyer(r.members); n != nil {
		t.Errorf("NextBuyer = %q, muốn nil", n.ID)
	}
	if q := r.queue(3); len(q) != 0 {
		t.Errorf("hàng chờ = %v, muốn rỗng", q)
	}

	// Người vắng mặt vẫn tự mua được, và bút toán vẫn cân bằng.
	r.buy(1, "an")
	r.wantBalances(map[string]int64{"an": 0, "binh": 0})
}
