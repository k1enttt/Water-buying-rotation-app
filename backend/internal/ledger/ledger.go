// Package ledger cài đặt thuật toán "xoay vòng + bù trừ" mô tả ở §4 của đặc tả.
//
// Gói này thuần Go: không import PocketBase, không chạm database. Vào là danh
// sách thành viên, ra là danh sách bút toán. Nhờ vậy nó chạy test được mà không
// cần dựng server. Bản đối chiếu là docs/sim_rotation.py.
package ledger

import (
	"sort"
	"time"
)

// Unit là số nguyên biểu diễn 1 lượt. 720720 = BCNN(1..16) nên nghĩa vụ chia cho
// mọi phòng từ 1 đến 16 người đều chẵn tuyệt đối, không có số dư, không trôi số.
const Unit int64 = 720_720

type Status string

const (
	// Active: đang ở phòng. Vừa uống nước (chịu nghĩa vụ) vừa được xếp lượt.
	Active Status = "active"
	// Unavailable: vắng mặt dài ngày (§5.2 E8). Không uống nước ở phòng nên
	// không chịu nghĩa vụ, và không được xếp lượt. Quay lại là hòa.
	Unavailable Status = "unavailable"
	// Left: đã rời phòng.
	Left Status = "left"
)

type Reason string

const (
	Contribution  Reason = "contribution"
	Consumption   Reason = "consumption"
	VoidReversal  Reason = "void_reversal"
	Gift          Reason = "gift"
	Swap          Reason = "swap"
	LeaveWriteoff Reason = "leave_writeoff"
	AdminAdjust   Reason = "admin_adjust"
	TermReset     Reason = "term_reset"
)

// Member là ảnh chụp một thành viên đủ để tính lượt. Ba field Balance,
// LastPurchased và RotationOrder tương ứng đúng ba tiêu chí sắp xếp của
// NextBuyer (§4.2), theo thứ tự.
type Member struct {
	ID            string    // id bản ghi memberships, không phải users
	Balance       int64     // đơn vị Unit; âm = đang thiếu lượt
	LastPurchased time.Time // lần gần nhất được ghi công; zero = chưa mua lần nào
	RotationOrder int
	Status        Status
}

// IsActive vừa là điều kiện chịu nghĩa vụ, vừa là điều kiện được xếp lượt.
func (m Member) IsActive() bool { return m.Status == Active }

// Entry là một bút toán trong sổ cái. Sổ cái chỉ ghi thêm, không sửa không xóa.
type Entry struct {
	MembershipID string
	Delta        int64
	Reason       Reason
}

// Sum trả về tổng delta. Bất biến của toàn hệ thống: tổng mọi bút toán của một
// phòng luôn bằng 0.
func Sum(entries []Entry) int64 {
	var total int64
	for _, e := range entries {
		total += e.Delta
	}
	return total
}

// Shortfall đổi điểm cân bằng sang số bình, làm tròn để hiển thị cho người dùng.
// Dương = đang thiếu bấy nhiêu bình, 0 = đúng phần, âm = đã mua dư.
//
// Đặc tả §4.6 cấm hiện số phân số như −0.67 ra giao diện, nên quy tắc làm tròn
// nằm ở đây chứ không nằm ở frontend: chỉ có một chỗ quyết định "thiếu mấy bình".
// Làm tròn nửa ra xa số 0, tính hoàn toàn bằng số nguyên để khỏi mượn số thực.
func Shortfall(balance int64) int {
	owed, sign := -balance, 1
	if owed < 0 {
		owed, sign = -owed, -1
	}
	return sign * int((owed*2+Unit)/(Unit*2))
}

// SplitExact chia total thành n phần nguyên có tổng đúng bằng total. Phần dư
// (chỉ xuất hiện khi n > 16) được phát cho n phần tử đầu tiên, nên thứ tự của
// slice đầu vào quyết định ai nhận thêm.
func SplitExact(total int64, n int) []int64 {
	if n <= 0 {
		return nil
	}
	per := total / int64(n)
	rem := total - per*int64(n) // cùng dấu với total
	step := int64(1)
	if rem < 0 {
		step, rem = -1, -rem
	}
	out := make([]int64, n)
	for i := range out {
		out[i] = per
		if int64(i) < rem {
			out[i] += step
		}
	}
	return out
}

// PostPurchase sinh bút toán cho một lần mua qty bình được ghi công cho
// creditedTo. Tổng delta trả về luôn bằng 0.
//
// Vế đóng góp không lọc theo status: người đang vắng mặt tạt về phòng mua một
// bình vẫn được ghi công đầy đủ. Chỉ vế nghĩa vụ mới lọc IsActive().
func PostPurchase(creditedTo []string, qty int, members []Member) []Entry {
	if qty < 1 || len(creditedTo) == 0 {
		return nil
	}
	total := Unit * int64(qty)
	entries := make([]Entry, 0, len(creditedTo)+len(members))

	// (a) Đóng góp — chia đều nếu nhiều người cùng mua (§5.1 E4).
	for i, d := range SplitExact(total, len(creditedTo)) {
		entries = append(entries, Entry{creditedTo[i], d, Contribution})
	}

	// (b) Nghĩa vụ — chia cho những người đang uống nước, người thiếu nhiều
	// nhất đứng đầu để nhận phần dư (§4.3).
	drinkers := activeOf(members)
	if len(drinkers) == 0 {
		// ponytail: không ai đang uống thì người mua tự gánh, để bất biến
		// tổng = 0 không bao giờ vỡ. Trạng thái này chỉ xảy ra khi cả phòng
		// vắng mặt; nếu sau này cần ghi công cho bình dự trữ mua lúc đó, hãy
		// hoãn vế nghĩa vụ tới lúc bình được mở thay vì gánh ngay ở đây.
		drinkers = make([]Member, len(creditedTo))
		for i, id := range creditedTo {
			drinkers[i] = Member{ID: id}
		}
	}
	sort.SliceStable(drinkers, func(i, j int) bool {
		if drinkers[i].Balance != drinkers[j].Balance {
			return drinkers[i].Balance < drinkers[j].Balance
		}
		return drinkers[i].RotationOrder < drinkers[j].RotationOrder
	})
	for i, d := range SplitExact(-total, len(drinkers)) {
		entries = append(entries, Entry{drinkers[i].ID, d, Consumption})
	}
	return entries
}

// Criterion là tiêu chí đã quyết định người tới lượt.
type Criterion string

const (
	ByBalance       Criterion = "balance"        // thiếu nhiều nhất phòng
	ByLastPurchased Criterion = "last_purchased" // thiếu bằng nhau, lâu chưa mua hơn
	ByRotation      Criterion = "rotation"       // hòa cả hai, theo thứ tự vòng
	OnlyCandidate   Criterion = "only_candidate" // chỉ còn một người đủ điều kiện
)

// NextBuyer trả về người tới lượt, hoặc nil khi không ai đủ điều kiện (§5.4 E28).
func NextBuyer(members []Member) *Member {
	m, _ := WhyNext(members)
	return m
}

// WhyNext trả về người tới lượt kèm tiêu chí đã chọn ra họ.
//
// Màn "Vì sao đến lượt X" (§4.6) phải nói đúng thứ vừa xảy ra, nên nó hỏi ở đây
// chứ không suy đoán lại từ dữ liệu — suy đoán lại là mở đường cho lời giải
// thích lệch khỏi kết quả thật.
func WhyNext(members []Member) (*Member, Criterion) {
	c := activeOf(members)
	if len(c) == 0 {
		return nil, ""
	}
	sort.SliceStable(c, func(i, j int) bool {
		a, b := c[i], c[j]
		switch {
		case a.Balance != b.Balance:
			return a.Balance < b.Balance // 1. ai thiếu nhiều nhất đi trước
		case !a.LastPurchased.Equal(b.LastPurchased):
			return a.LastPurchased.Before(b.LastPurchased) // 2. ai lâu chưa mua
		default:
			return a.RotationOrder < b.RotationOrder // 3. thứ tự vòng
		}
	})
	if len(c) == 1 {
		return &c[0], OnlyCandidate
	}
	winner, runnerUp := c[0], c[1]
	switch {
	case winner.Balance != runnerUp.Balance:
		return &c[0], ByBalance
	case !winner.LastPurchased.Equal(runnerUp.LastPurchased):
		return &c[0], ByLastPurchased
	default:
		return &c[0], ByRotation
	}
}

// Queue dự đoán k người mua tiếp theo bằng cách mô phỏng trên một bản sao.
func Queue(members []Member, k int) []Member {
	ghost := make([]Member, len(members))
	copy(ghost, members)

	// Đồng hồ mô phỏng: mỗi lần mua giả định muộn hơn lần trước một giây, đủ để
	// tiêu chí "ai lâu chưa mua" xếp đúng thứ tự mà không cần đọc giờ thật.
	at := time.Time{}
	for _, m := range ghost {
		if m.LastPurchased.After(at) {
			at = m.LastPurchased
		}
	}

	out := make([]Member, 0, k)
	for i := 0; i < k; i++ {
		next := NextBuyer(ghost)
		if next == nil {
			break
		}
		out = append(out, *next)
		at = at.Add(time.Second)
		Apply(ghost, PostPurchase([]string{next.ID}, 1, ghost), at)
	}
	return out
}

// Void sinh bút toán nghịch đảo cho một lần mua đã ghi. Không xóa dòng nào
// (§5.3 E20).
func Void(entries []Entry) []Entry {
	out := make([]Entry, len(entries))
	for i, e := range entries {
		out[i] = Entry{e.MembershipID, -e.Delta, VoidReversal}
	}
	return out
}

// Apply cập nhật Balance của members theo entries, và đặt LastPurchased cho
// những người được ghi công. Sửa trực tiếp trên slice truyền vào.
func Apply(members []Member, entries []Entry, at time.Time) {
	idx := make(map[string]int, len(members))
	for i, m := range members {
		idx[m.ID] = i
	}
	for _, e := range entries {
		i, ok := idx[e.MembershipID]
		if !ok {
			continue
		}
		members[i].Balance += e.Delta
		if e.Reason == Contribution {
			members[i].LastPurchased = at
		}
	}
}

func activeOf(members []Member) []Member {
	out := make([]Member, 0, len(members))
	for _, m := range members {
		if m.IsActive() {
			out = append(out, m)
		}
	}
	return out
}
