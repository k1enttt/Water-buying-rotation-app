// Package api nối các bản ghi PocketBase với thuật toán trong internal/ledger.
package api

import (
	"fmt"
	"strings"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"

	"github.com/k1enttt/water-buying-rotation-app/backend/internal/ledger"
)

const (
	defaultEditWindow  = 15 * time.Minute
	defaultBottleLabel = "bình"
)

// RegisterHooks gắn mọi record hook của app.
func RegisterHooks(app core.App) {
	// Hai tầng hook, có chủ đích:
	//
	// *Request chỉ chạy cho request từ API nên biết ai đang gọi — đúng chỗ để
	// chặn giả mạo và kiểm tra quyền. Code chạy phía server tự lo lấy.
	//
	// *Execute chạy cho MỌI đường ghi, kể cả route tự viết, nên sổ cái không bao
	// giờ bị bỏ sót.
	app.OnRecordCreateRequest("purchases").BindFunc(stampAuthor)
	app.OnRecordUpdateRequest("purchases").BindFunc(guardStatusChange)
	app.OnRecordCreateExecute("purchases").BindFunc(postPurchase)
	app.OnRecordUpdateExecute("purchases").BindFunc(reversePurchase)
	app.OnRecordAfterCreateSuccess("purchases").BindFunc(announcePurchase)
	app.OnRecordAfterUpdateSuccess("purchases").BindFunc(announceDispute)
}

// stampAuthor ép created_by về đúng membership của người gọi trong phòng đó, và
// quyết định trạng thái ban đầu. Không tin giá trị client gửi lên.
func stampAuthor(e *core.RecordRequestEvent) error {
	if e.Auth == nil {
		return e.Next()
	}
	author, err := membershipOf(e.App, e.Record.GetString("room"), e.Auth.Id)
	if err != nil {
		return err
	}
	e.Record.Set("created_by", author.Id)

	// Tự mua cho mình thì không có gì để tranh cãi. Ghi hộ người khác thì người
	// đó phải được hỏi lại (đặc tả §5.3 E22, mockup màn 10 "chờ xác nhận").
	credited := e.Record.GetStringSlice("credited_to")
	if len(credited) == 1 && credited[0] == author.Id {
		e.Record.Set("status", "confirmed")
		e.Record.Set("confirmed_by", author.Id)
	} else {
		e.Record.Set("status", "pending")
		e.Record.Set("confirmed_by", nil)
	}
	return e.Next()
}

// guardStatusChange gác mọi lối đổi trạng thái của một lần mua.
//
// `purchases` dùng chung rule của phòng nên bất kỳ thành viên nào cũng PATCH
// được bản ghi. Vì vậy danh sách dưới đây phải liệt kê **đủ** những chuyển
// trạng thái hợp lệ; thứ gì không có tên trong đó thì bị từ chối, chứ không phải
// ngược lại. Chặn theo danh sách cấm là kiểu gác cổng luôn thiếu một cửa.
func guardStatusChange(e *core.RecordRequestEvent) error {
	if e.Auth == nil {
		return e.Next()
	}
	original := e.Record.Original()
	from, to := original.GetString("status"), e.Record.GetString("status")

	// Phải xét TRƯỚC nhánh không-đổi-gì bên dưới: hủy một bản ghi đã hủy là
	// from == to == "void", lọt qua đó là sinh thêm một bộ bút toán đảo nữa.
	if from == "void" {
		return e.BadRequestError("Bản ghi này đã được hủy rồi", nil)
	}
	if from == to {
		return e.Next()
	}

	roomID := original.GetString("room")
	me, err := membershipOf(e.App, roomID, e.Auth.Id)
	if err != nil {
		return e.ForbiddenError("Bạn không ở trong phòng này", nil)
	}
	isAdmin := me.GetString("role") == "admin"

	switch to {
	case "confirmed":
		if err := guardConfirm(e, original, me, isAdmin); err != nil {
			return err
		}
		e.Record.Set("confirmed_by", me.Id)
	case "disputed":
		// Ai cũng phản đối được (§5.3 E22) — người bị ghi nhầm chưa chắc là người
		// phát hiện ra. Không đòi lý do: nút này là lối thoát nhanh, bắt gõ một ô
		// text nữa là dựng rào ngay trên con đường trung thực.
		e.Record.Set("confirmed_by", nil)
	case "void":
		if err := guardVoid(e, original, me, isAdmin, roomID); err != nil {
			return err
		}
	default:
		return e.BadRequestError("Không đổi được sang trạng thái này", nil)
	}
	return e.Next()
}

// guardConfirm: người được ghi công xác nhận, hoặc admin phân xử một phản đối.
//
// Người tạo bản ghi KHÔNG tự xác nhận được — nếu được thì cả cơ chế này vô
// nghĩa, ghi hộ ai cũng tự đóng dấu là xong.
func guardConfirm(e *core.RecordRequestEvent, original, me *core.Record, isAdmin bool) error {
	// Gỡ một phản đối là việc phân xử, §7.4 giao cho admin. Kể cả khi admin chính
	// là người ghi bản ghi đang bị tranh chấp — phòng ba người thì người tạo phòng
	// thường cũng là admin, đòi một trọng tài trung lập ở quy mô này là đòi thứ
	// không tồn tại.
	if original.GetString("status") == "disputed" {
		if !isAdmin {
			return e.ForbiddenError("Bản ghi đang bị phản đối, chỉ admin của phòng gỡ được", nil)
		}
		return nil
	}

	// Còn ở bước chờ xác nhận thì người ghi KHÔNG tự đóng dấu được, admin cũng
	// không. Người tạo phòng gần như luôn là admin, cho phép ở đây là giết cả cơ
	// chế: ghi hộ ai xong tự bấm xác nhận là xong.
	if original.GetString("created_by") == me.Id {
		return e.ForbiddenError(
			"Bạn là người ghi nên không tự xác nhận được. Chờ người kia trả lời, "+
				"hoặc hết giờ thì hệ thống tự tính là đúng.", nil)
	}
	if isAdmin {
		return nil
	}
	for _, id := range original.GetStringSlice("credited_to") {
		if id == me.Id {
			return nil
		}
	}
	return e.ForbiddenError("Chỉ người được ghi công mới xác nhận được lần mua này", nil)
}

// guardVoid: người tạo được hủy trong cửa sổ sửa, quá hạn thì phải admin (§5.3
// E19). Bắt buộc có lý do — giữ lại dòng đã hủy chỉ có giá trị khi biết vì sao.
func guardVoid(e *core.RecordRequestEvent, original, me *core.Record, isAdmin bool, roomID string) error {
	if strings.TrimSpace(e.Record.GetString("void_reason")) == "" {
		return e.BadRequestError("Cần ghi lý do hủy", nil)
	}
	isAuthor := original.GetString("created_by") == me.Id
	inWindow := time.Since(original.GetDateTime("created").Time()) <= editWindow(e.App, roomID)
	if !isAdmin && !(isAuthor && inWindow) {
		return e.ForbiddenError("Quá hạn sửa rồi. Nhờ admin của phòng hủy giúp nhé.", nil)
	}
	return nil
}

// postPurchase sinh bút toán cho một lần mua, trong cùng transaction với chính
// bản ghi mua đó.
//
// Phải là OnRecordCreateExecute chứ không phải OnRecordAfterCreateSuccess như
// đặc tả §9.1 ghi: hook "after success" chỉ chạy sau khi transaction đã commit,
// nên nếu ghi sổ cái hỏng thì bản ghi mua đã nằm trong DB mà không có bút toán
// nào — bất biến "tổng = 0" vỡ và không có đường lùi.
func postPurchase(e *core.RecordEvent) error {
	return e.App.RunInTransaction(func(txApp core.App) error {
		prev := e.App
		e.App = txApp
		defer func() { e.App = prev }()

		if err := e.Next(); err != nil { // INSERT purchases
			return err
		}
		return writeLedger(txApp, e.Record)
	})
}

// announcePurchase báo cho cả phòng sau khi lần mua đã chắc chắn nằm trong DB.
//
// Cố ý dùng AfterCreateSuccess — ngược hẳn postPurchase ngay bên trên, và có lý
// do. Sổ cái phải nằm trong cùng transaction vì nó là bất biến. Thông báo thì
// không: gửi hỏng không được phép kéo theo lần mua, và createNotification có gọi
// Web Push ra ngoài mạng, giữ transaction mở suốt lúc chờ mạng là sai.
func announcePurchase(e *core.RecordEvent) error {
	if err := e.Next(); err != nil {
		return err
	}
	notifyPurchase(e.App, e.Record)
	// Ghi hộ người khác thì người đó phải được hỏi, không thì "chờ xác nhận" chỉ
	// là một cái nhãn không ai nhìn thấy (§5.3 E22).
	notifyNeedsConfirm(e.App, e.Record)
	return nil
}

// announceDispute báo cho admin khi một bản ghi bị phản đối (§7.4 bước 3).
func announceDispute(e *core.RecordEvent) error {
	if err := e.Next(); err != nil {
		return err
	}
	if e.Record.Original().GetString("status") != "disputed" &&
		e.Record.GetString("status") == "disputed" {
		notifyDispute(e.App, e.Record)
	}
	return nil
}

// reversePurchase xử lý phần sổ cái khi trạng thái một lần mua đổi.
//
// Hủy thì ghi bút toán nghịch đảo, không xoá dòng nào — bản ghi ở lại trong lịch
// sử với dấu gạch ngang (§5.3 E20).
//
// Phản đối và gỡ phản đối thì KHÔNG ghi thêm bút toán nào: "tạm treo" ở §7.4 làm
// bằng cách loại bút toán của bản ghi đang tranh chấp ra khỏi phép cộng điểm cân
// bằng (xem refreshCache). Nếu treo bằng cách ghi bút toán đảo thì lúc admin
// quyết hủy sẽ đảo lần thứ hai và số sai — một cái bẫy không có gì cảnh báo.
func reversePurchase(e *core.RecordEvent) error {
	from := e.Record.Original().GetString("status")
	to := e.Record.GetString("status")
	if from == to {
		return e.Next()
	}
	touchesLedger := to == "void" || to == "disputed" || from == "disputed"
	if !touchesLedger {
		return e.Next()
	}
	return e.App.RunInTransaction(func(txApp core.App) error {
		prev := e.App
		e.App = txApp
		defer func() { e.App = prev }()

		if err := e.Next(); err != nil {
			return err
		}
		if to == "void" {
			return reverseLedger(txApp, e.Record)
		}
		return refreshCache(txApp, membershipsTouchedBy(txApp, e.Record.Id))
	})
}

// membershipsTouchedBy trả về những thành viên có bút toán của một lần mua —
// đúng những người mà điểm cân bằng đổi khi lần mua đó bị treo hay được gỡ.
func membershipsTouchedBy(app core.App, purchaseID string) []string {
	rows, err := app.FindRecordsByFilter("turn_ledger", "purchase = {:p}", "", 0, 0,
		dbx.Params{"p": purchaseID})
	if err != nil {
		app.Logger().Warn("không đọc được bút toán của lần mua", "err", err, "purchase", purchaseID)
		return nil
	}
	seen := make(map[string]bool, len(rows))
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		id := r.GetString("membership")
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func writeLedger(app core.App, purchase *core.Record) error {
	roomID := purchase.GetString("room")
	records, err := roomMemberships(app, roomID)
	if err != nil {
		return err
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

	credited := purchase.GetStringSlice("credited_to")
	entries := ledger.PostPurchase(credited, purchase.GetInt("quantity"), members)
	if len(entries) == 0 {
		return fmt.Errorf("lần mua %s không sinh được bút toán nào", purchase.Id)
	}
	if err := saveEntries(app, purchase, entries); err != nil {
		return err
	}

	if err := logActivity(app, roomID, purchase.GetString("created_by"), "purchase_recorded", map[string]any{
		"purchase":   purchase.Id,
		"quantity":   purchase.GetInt("quantity"),
		"creditedTo": credited,
	}); err != nil {
		return err
	}
	return refreshCache(app, membershipIDsOf(entries))
}

func reverseLedger(app core.App, purchase *core.Record) error {
	// Chỉ lấy bút toán gốc, bỏ qua các bút toán đảo đã có — nếu không thì hủy
	// lần thứ hai sẽ đảo cả phần đã đảo.
	records, err := app.FindRecordsByFilter(
		"turn_ledger",
		"purchase = {:p} && (reason = 'contribution' || reason = 'consumption')",
		"", 0, 0,
		dbx.Params{"p": purchase.Id},
	)
	if err != nil {
		return err
	}
	if len(records) == 0 {
		return fmt.Errorf("lần mua %s không có bút toán nào để đảo", purchase.Id)
	}

	original := make([]ledger.Entry, 0, len(records))
	for _, r := range records {
		original = append(original, ledger.Entry{
			MembershipID: r.GetString("membership"),
			Delta:        int64(r.GetFloat("delta_units")),
			Reason:       ledger.Reason(r.GetString("reason")),
		})
	}

	entries := ledger.Void(original)
	if err := saveEntries(app, purchase, entries); err != nil {
		return err
	}

	if err := logActivity(app, purchase.GetString("room"), purchase.GetString("created_by"),
		"purchase_voided", map[string]any{
			"purchase": purchase.Id,
			"reason":   purchase.GetString("void_reason"),
		}); err != nil {
		return err
	}
	return refreshCache(app, membershipIDsOf(entries))
}

func saveEntries(app core.App, purchase *core.Record, entries []ledger.Entry) error {
	// Chốt chặn cuối trước khi ghi: thà từ chối cả thao tác còn hơn để sổ cái lệch.
	if sum := ledger.Sum(entries); sum != 0 {
		return fmt.Errorf("bút toán của lần mua %s không cân: tổng = %d", purchase.Id, sum)
	}
	col, err := app.FindCollectionByNameOrId("turn_ledger")
	if err != nil {
		return err
	}
	occurredAt := purchase.GetDateTime("occurred_at")
	for _, en := range entries {
		rec := core.NewRecord(col)
		rec.Set("room", purchase.GetString("room"))
		rec.Set("membership", en.MembershipID)
		rec.Set("delta_units", en.Delta)
		rec.Set("reason", string(en.Reason))
		rec.Set("purchase", purchase.Id)
		rec.Set("created_by", purchase.GetString("created_by"))
		rec.Set("occurred_at", occurredAt)
		if err := app.Save(rec); err != nil {
			return err
		}
	}
	return nil
}

// refreshCache dựng lại ba trường đọc nhanh trên memberships TỪ sổ cái, thay vì
// cộng trừ dần. Cả lúc ghi nhận lẫn lúc hủy đều đi qua đây nên cache không thể
// trôi khỏi nguồn sự thật, và không cần hai nhánh logic ngược nhau.
//
// last_purchased_at đặc biệt phải tính lại chứ không được xoá về rỗng khi hủy:
// tiêu chí phá hòa thứ 2 của NextBuyer xếp người lâu chưa mua lên trước, nên để
// rỗng là đẩy thẳng người vừa được hủy giúp lên đầu hàng chờ — ngược hẳn ý định.
//
// Bút toán của lần mua đang bị phản đối bị loại ra: đó là cách §7.4 "tạm treo".
// Nghĩa là điểm cân bằng KHÔNG còn bằng tổng mọi dòng trong sổ cái, mà bằng tổng
// những dòng chưa bị treo. Sổ cái vẫn append-only và tổng theo phòng vẫn = 0.
func refreshCache(app core.App, membershipIDs []string) error {
	for _, id := range membershipIDs {
		m, err := app.FindRecordById("memberships", id)
		if err != nil {
			continue // thành viên đã bị xoá thì bỏ qua
		}

		// purchase rỗng = bút toán không sinh ra từ một lần mua (điều chỉnh tay,
		// xoá nợ khi rời phòng). Không có gì để tranh chấp nên luôn được tính.
		entries, err := app.FindRecordsByFilter("turn_ledger",
			"membership = {:m} && (purchase = '' || purchase.status != 'disputed')", "", 0, 0,
			dbx.Params{"m": id})
		if err != nil {
			return err
		}
		var balance int64
		for _, e := range entries {
			balance += int64(e.GetFloat("delta_units"))
		}

		purchases, err := app.FindRecordsByFilter("purchases",
			"credited_to ~ {:m} && status != 'void' && status != 'disputed'", "-occurred_at", 0, 0,
			dbx.Params{"m": id})
		if err != nil {
			return err
		}

		m.Set("balance_units", balance)
		m.Set("purchase_count", len(purchases))
		if len(purchases) > 0 {
			m.Set("last_purchased_at", purchases[0].GetDateTime("occurred_at"))
		} else {
			m.Set("last_purchased_at", nil)
		}
		if err := app.Save(m); err != nil {
			return err
		}
	}
	return nil
}

func membershipIDsOf(entries []ledger.Entry) []string {
	seen := make(map[string]bool, len(entries))
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		if !seen[e.MembershipID] {
			seen[e.MembershipID] = true
			out = append(out, e.MembershipID)
		}
	}
	return out
}

func editWindow(app core.App, roomID string) time.Duration {
	room, err := app.FindRecordById("rooms", roomID)
	if err != nil {
		return defaultEditWindow
	}
	var settings struct {
		EditWindowMinutes *int `json:"editWindowMinutes"`
	}
	if err := room.UnmarshalJSONField("settings", &settings); err != nil || settings.EditWindowMinutes == nil {
		return defaultEditWindow
	}
	return time.Duration(*settings.EditWindowMinutes) * time.Minute
}

// bottleLabel là cách phòng gọi thứ phải mua ("bình 20L"), dùng trong câu thông báo.
func bottleLabel(app core.App, roomID string) string {
	room, err := app.FindRecordById("rooms", roomID)
	if err != nil {
		return defaultBottleLabel
	}
	var settings struct {
		BottleLabel string `json:"bottleLabel"`
	}
	if err := room.UnmarshalJSONField("settings", &settings); err != nil {
		return defaultBottleLabel
	}
	if label := strings.TrimSpace(settings.BottleLabel); label != "" {
		return label
	}
	return defaultBottleLabel
}
