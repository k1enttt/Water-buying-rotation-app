// Package api nối các bản ghi PocketBase với thuật toán trong internal/ledger.
package api

import (
	"fmt"

	"github.com/pocketbase/pocketbase/core"

	"github.com/k1enttt/water-buying-rotation-app/backend/internal/ledger"
)

// RegisterHooks gắn mọi record hook của app.
func RegisterHooks(app core.App) {
	// Hai hook khác tầng, có chủ đích:
	//
	// OnRecordCreateRequest chỉ chạy cho request từ API nên biết ai đang gọi —
	// đúng chỗ để chặn giả mạo created_by. Code chạy phía server tự đặt lấy.
	//
	// OnRecordCreateExecute chạy cho MỌI đường ghi, kể cả route tự viết, nên sổ
	// cái không bao giờ bị bỏ sót.
	app.OnRecordCreateRequest("purchases").BindFunc(stampAuthor)
	app.OnRecordCreateExecute("purchases").BindFunc(postPurchase)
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

func writeLedger(app core.App, purchase *core.Record) error {
	roomID := purchase.GetString("room")
	records, err := roomMemberships(app, roomID)
	if err != nil {
		return err
	}

	members := make([]ledger.Member, 0, len(records))
	byID := make(map[string]*core.Record, len(records))
	for _, r := range records {
		members = append(members, ledger.Member{
			ID:            r.Id,
			Balance:       int64(r.GetFloat("balance_units")),
			LastPurchased: r.GetDateTime("last_purchased_at").Time(),
			RotationOrder: r.GetInt("rotation_order"),
			Status:        ledger.Status(r.GetString("status")),
		})
		byID[r.Id] = r
	}

	credited := purchase.GetStringSlice("credited_to")
	entries := ledger.PostPurchase(credited, purchase.GetInt("quantity"), members)
	if len(entries) == 0 {
		return fmt.Errorf("lần mua %s không sinh được bút toán nào", purchase.Id)
	}
	// Chốt chặn cuối trước khi ghi: thà từ chối cả lần mua còn hơn để sổ cái lệch.
	if sum := ledger.Sum(entries); sum != 0 {
		return fmt.Errorf("bút toán của lần mua %s không cân: tổng = %d", purchase.Id, sum)
	}

	ledgerCol, err := app.FindCollectionByNameOrId("turn_ledger")
	if err != nil {
		return err
	}
	occurredAt := purchase.GetDateTime("occurred_at")
	for _, en := range entries {
		rec := core.NewRecord(ledgerCol)
		rec.Set("room", roomID)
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

	// Cập nhật bản sao đọc nhanh trên memberships. Nguồn sự thật vẫn là sổ cái —
	// ba trường này chỉ để khỏi phải cộng lại toàn bộ bút toán mỗi lần đọc.
	ledger.Apply(members, entries, occurredAt.Time())
	touched := make(map[string]bool, len(entries))
	for _, en := range entries {
		touched[en.MembershipID] = true
	}
	isCredited := make(map[string]bool, len(credited))
	for _, id := range credited {
		isCredited[id] = true
	}
	for _, m := range members {
		if !touched[m.ID] {
			continue
		}
		r := byID[m.ID]
		r.Set("balance_units", m.Balance)
		if isCredited[m.ID] {
			r.Set("last_purchased_at", occurredAt)
			r.Set("purchase_count", r.GetInt("purchase_count")+1)
		}
		if err := app.Save(r); err != nil {
			return err
		}
	}

	return logActivity(app, roomID, purchase.GetString("created_by"), "purchase_recorded", map[string]any{
		"purchase":   purchase.Id,
		"quantity":   purchase.GetInt("quantity"),
		"creditedTo": credited,
	})
}
