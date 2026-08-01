package api

import (
	"crypto/rand"
	"fmt"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"

	"github.com/k1enttt/water-buying-rotation-app/backend/internal/ledger"
)

// Bảng chữ cái sinh mã phòng: bỏ 0/O/1/I/L để đọc qua điện thoại không nhầm.
const codeAlphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"

const roomCodeLength = 6

// newRoomCode sinh mã mời bằng crypto/rand (đặc tả §13: mã không được đoán ra).
func newRoomCode() (string, error) {
	buf := make([]byte, roomCodeLength)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	out := make([]byte, roomCodeLength)
	for i, b := range buf {
		out[i] = codeAlphabet[int(b)%len(codeAlphabet)]
	}
	return string(out), nil
}

// roomMemberships trả về mọi thành viên chưa rời phòng, theo thứ tự vòng.
// Người `unavailable` vẫn nằm trong danh sách — ledger tự lọc bằng IsActive().
func roomMemberships(app core.App, roomID string) ([]*core.Record, error) {
	return app.FindRecordsByFilter(
		"memberships",
		"room = {:room} && status != 'left'",
		"rotation_order",
		0, 0,
		dbx.Params{"room": roomID},
	)
}

// membershipOf tìm membership của một tài khoản trong một phòng. Đây cũng là
// phép kiểm tra quyền cho các route tự viết: API rule không tự áp cho chúng.
func membershipOf(app core.App, roomID, userID string) (*core.Record, error) {
	rec, err := app.FindFirstRecordByFilter(
		"memberships",
		"room = {:room} && user = {:user} && status != 'left'",
		dbx.Params{"room": roomID, "user": userID},
	)
	if err != nil {
		return nil, fmt.Errorf("tài khoản %s không thuộc phòng %s: %w", userID, roomID, err)
	}
	return rec, nil
}

// otherMemberships trả về những phòng khác mà một tài khoản đang ở.
//
// Mỗi người chỉ giữ một phòng (xem E30), nên gần như luôn trả về 0 hoặc 1 bản
// ghi. Trả về danh sách chứ không phải một bản ghi vì dữ liệu cũ có thể còn sót
// người ở hai phòng từ trước khi có luật này.
func otherMemberships(app core.App, userID, exceptRoomID string) ([]*core.Record, error) {
	return app.FindRecordsByFilter(
		"memberships",
		"user = {:user} && status != 'left' && room != {:room}",
		"joined_at",
		0, 0,
		dbx.Params{"user": userID, "room": exceptRoomID},
	)
}

// memberOf đổi một bản ghi membership sang kiểu thuần của gói ledger.
func memberOf(r *core.Record) ledger.Member {
	return ledger.Member{
		ID:            r.Id,
		Balance:       int64(r.GetFloat("balance_units")),
		LastPurchased: r.GetDateTime("last_purchased_at").Time(),
		RotationOrder: r.GetInt("rotation_order"),
		Status:        ledger.Status(r.GetString("status")),
	}
}

// nextBuyerOf trả về người tới lượt của phòng kèm tiêu chí đã chọn ra họ.
// nil khi không ai đủ điều kiện (§5.4 E28).
func nextBuyerOf(app core.App, roomID string) (*ledger.Member, ledger.Criterion, error) {
	records, err := roomMemberships(app, roomID)
	if err != nil {
		return nil, "", err
	}
	members := make([]ledger.Member, 0, len(records))
	for _, r := range records {
		members = append(members, memberOf(r))
	}
	next, criterion := ledger.WhyNext(members)
	return next, criterion, nil
}

func logActivity(app core.App, roomID, actorID, kind string, payload map[string]any) error {
	col, err := app.FindCollectionByNameOrId("activity_log")
	if err != nil {
		return err
	}
	rec := core.NewRecord(col)
	rec.Set("room", roomID)
	rec.Set("actor", actorID)
	rec.Set("type", kind)
	rec.Set("payload", payload)
	return app.Save(rec)
}
