package api

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/pocketbase/pocketbase/core"
)

const (
	defaultNudgeNote = "Tới lượt bạn mua nước rồi 💧"
	maxNoteLength    = 300
)

type nudgeInput struct {
	// Để trống thì huých đúng người đang tới lượt.
	MembershipID string `json:"membershipId"`
	// Câu nhắn người huých tự viết. Để trống thì dùng câu mặc định.
	Note string `json:"note"`
}

// nudge gửi một cú huých tới người tới lượt: ghi vào hộp thư và đẩy push.
//
// Trước đây nút này chỉ mở khay chia sẻ để người gửi tự dán tin nhắn vào nhóm
// chat — nhãn hứa app sẽ báo cho người kia mà thực tế không báo ai cả.
func nudge(e *core.RequestEvent) error {
	roomID := e.Request.PathValue("id")
	me, err := membershipOf(e.App, roomID, e.Auth.Id)
	if err != nil {
		return e.ForbiddenError("Bạn không ở trong phòng này", nil)
	}

	var in nudgeInput
	if err := e.BindBody(&in); err != nil {
		return e.BadRequestError("Dữ liệu không đọc được", err)
	}

	target, err := nudgeTarget(e.App, roomID, in.MembershipID)
	if err != nil {
		return e.BadRequestError(err.Error(), nil)
	}
	if target.Id == me.Id {
		return e.BadRequestError("Không tự huých mình được", nil)
	}
	// Thành viên ảo chưa gắn tài khoản thì không có ai để báo. Nói thẳng ra thay
	// vì im lặng tạo một thông báo không ai đọc.
	if target.GetString("user") == "" {
		return e.BadRequestError(
			"Người này chưa cài app nên chưa nhận được thông báo. Nhắn giúp trong nhóm chat nhé.", nil)
	}

	note := strings.TrimSpace(in.Note)
	if note == "" {
		note = defaultNudgeNote
	}
	if len(note) > maxNoteLength {
		note = note[:maxNoteLength]
	}

	notification, err := createNotification(e.App, notificationInput{
		RoomID:      roomID,
		RecipientID: target.Id,
		ActorID:     me.Id,
		Type:        "nudge",
		Title:       fmt.Sprintf("%s huých bạn 👋", me.GetString("display_name")),
		Body:        note,
	})
	if err != nil {
		return err
	}

	return e.JSON(http.StatusOK, map[string]any{
		"delivered": notification.GetDateTime("deliver_after").IsZero(),
		"recipient": target.GetString("display_name"),
	})
}

func nudgeTarget(app core.App, roomID, membershipID string) (*core.Record, error) {
	if membershipID != "" {
		m, err := app.FindRecordById("memberships", membershipID)
		if err != nil || m.GetString("room") != roomID {
			return nil, fmt.Errorf("không có thành viên này trong phòng")
		}
		return m, nil
	}
	next, _, err := nextBuyerOf(app, roomID)
	if err != nil {
		return nil, err
	}
	if next == nil {
		return nil, fmt.Errorf("không ai đang tới lượt")
	}
	return app.FindRecordById("memberships", next.ID)
}

// notifyPurchase báo cho cả phòng biết vừa có người mua (§11.1
// `purchase_recorded`), trừ chính người ghi bản ghi.
//
// Không trả lỗi: báo hỏng thì lần mua vẫn phải đứng nguyên. Xem announcePurchase.
func notifyPurchase(app core.App, purchase *core.Record) {
	roomID := purchase.GetString("room")
	members, err := roomMemberships(app, roomID)
	if err != nil {
		app.Logger().Warn("không đọc được thành viên để báo lần mua", "err", err)
		return
	}

	names := make(map[string]string, len(members))
	for _, m := range members {
		names[m.Id] = m.GetString("display_name")
	}
	// Ghi công theo credited_to chứ không theo created_by: mua hộ thì người bỏ
	// tiền mới là người đáng được cảm ơn.
	buyers := make([]string, 0, 2)
	for _, id := range purchase.GetStringSlice("credited_to") {
		if n := names[id]; n != "" {
			buyers = append(buyers, n)
		}
	}
	if len(buyers) == 0 {
		return
	}

	who := strings.Join(buyers, " và ")
	title := fmt.Sprintf("%s vừa mua %d %s", who, purchase.GetInt("quantity"), bottleLabel(app, roomID))
	body := fmt.Sprintf("Cảm ơn %s 💧", who)

	author := purchase.GetString("created_by")
	for _, m := range members {
		userID := m.GetString("user")
		// Thành viên ảo chưa gắn tài khoản thì không có hộp thư nào để ghi vào.
		if m.Id == author || userID == "" {
			continue
		}
		user, err := app.FindRecordById("users", userID)
		if err != nil || !wantsPurchaseAlerts(user) {
			continue
		}
		if _, err := createNotification(app, notificationInput{
			RoomID:      roomID,
			RecipientID: m.Id,
			ActorID:     author,
			Type:        "purchase_recorded",
			Title:       title,
			Body:        body,
		}); err != nil {
			app.Logger().Warn("ghi thông báo lần mua hỏng", "err", err, "recipient", m.Id)
		}
	}
}

// notifyNeedsConfirm hỏi lại người được ghi công khi bản ghi do người khác tạo.
//
// Không có công tắc tắt loại này: nó không phải tin tức mà là một câu hỏi đang
// chờ bạn trả lời, và im lặng 12 giờ thì hệ thống tự coi là đồng ý.
func notifyNeedsConfirm(app core.App, purchase *core.Record) {
	if purchase.GetString("status") != "pending" {
		return
	}
	author, err := app.FindRecordById("memberships", purchase.GetString("created_by"))
	if err != nil {
		return
	}
	label := bottleLabel(app, purchase.GetString("room"))

	for _, id := range purchase.GetStringSlice("credited_to") {
		if id == author.Id {
			continue
		}
		m, err := app.FindRecordById("memberships", id)
		if err != nil || m.GetString("user") == "" {
			continue
		}
		if _, err := createNotification(app, notificationInput{
			RoomID:      purchase.GetString("room"),
			RecipientID: id,
			ActorID:     author.Id,
			Type:        "needs_confirm",
			Title: fmt.Sprintf("%s ghi nhận bạn đã mua %d %s",
				author.GetString("display_name"), purchase.GetInt("quantity"), label),
			Body: "Đúng không? Mở app để xác nhận. Không trả lời thì sau ít giờ hệ thống tự tính là đúng.",
		}); err != nil {
			app.Logger().Warn("ghi thư hỏi xác nhận hỏng", "err", err, "recipient", id)
		}
	}
}

// notifyDispute báo cho admin của phòng khi có bản ghi bị phản đối.
func notifyDispute(app core.App, purchase *core.Record) {
	roomID := purchase.GetString("room")
	members, err := roomMemberships(app, roomID)
	if err != nil {
		app.Logger().Warn("không đọc được thành viên để báo phản đối", "err", err)
		return
	}
	label := bottleLabel(app, roomID)
	title := "Có bản ghi bị phản đối"
	body := fmt.Sprintf("Một lần mua %d %s đang bị tranh chấp. Bạn xem giúp và quyết định nhé.",
		purchase.GetInt("quantity"), label)

	for _, m := range members {
		if m.GetString("role") != "admin" || m.GetString("user") == "" {
			continue
		}
		if _, err := createNotification(app, notificationInput{
			RoomID:      roomID,
			RecipientID: m.Id,
			Type:        "dispute",
			Title:       title,
			Body:        body,
		}); err != nil {
			app.Logger().Warn("ghi thư báo phản đối hỏng", "err", err, "recipient", m.Id)
		}
	}
}

// wantsPurchaseAlerts đọc công tắc trong users.notification_prefs. Thiếu khóa =
// bật: mặc định của một thông báo là được gửi, phải chủ động tắt.
//
// Tắt công tắc thì KHÔNG ghi hộp thư luôn, khác hẳn giờ yên lặng vốn chỉ hoãn.
// "Đừng báo" mà chuông vẫn đỏ thì công tắc trông như hỏng.
func wantsPurchaseAlerts(user *core.Record) bool {
	var prefs struct {
		PurchaseRecorded *bool `json:"purchaseRecorded"`
	}
	if err := user.UnmarshalJSONField("notification_prefs", &prefs); err != nil {
		return true
	}
	return prefs.PurchaseRecorded == nil || *prefs.PurchaseRecorded
}

type notificationInput struct {
	RoomID      string
	RecipientID string
	ActorID     string
	Type        string
	Title       string
	Body        string
}

// createNotification ghi vào hộp thư rồi đẩy push nếu người nhận có đăng ký.
//
// Hộp thư luôn được ghi, kể cả khi đang trong giờ yên lặng hay người dùng đã từ
// chối quyền push — mất push thì chỉ là không được đánh thức, chứ không được
// phép mất thông tin.
func createNotification(app core.App, in notificationInput) (*core.Record, error) {
	col, err := app.FindCollectionByNameOrId("notifications")
	if err != nil {
		return nil, err
	}
	rec := core.NewRecord(col)
	rec.Set("room", in.RoomID)
	rec.Set("recipient", in.RecipientID)
	rec.Set("actor", in.ActorID)
	rec.Set("type", in.Type)
	rec.Set("title", in.Title)
	rec.Set("body", in.Body)

	recipient, err := app.FindRecordById("memberships", in.RecipientID)
	if err != nil {
		return nil, err
	}
	var user *core.Record
	if uid := recipient.GetString("user"); uid != "" {
		user, _ = app.FindRecordById("users", uid)
	}

	// Giờ yên lặng xét ở backend chứ không ở client (§11.3): client có thể đang
	// tắt máy, và cùng một quy tắc không nên tồn tại ở hai nơi.
	if until, quiet := quietUntil(user, time.Now()); quiet {
		rec.Set("deliver_after", until)
	}
	if err := app.Save(rec); err != nil {
		return nil, err
	}

	if user != nil && rec.GetDateTime("deliver_after").IsZero() {
		pushToUser(app, user, rec)
	}
	return rec, nil
}

// quietUntil cho biết thời điểm hiện tại có rơi vào giờ yên lặng của người dùng
// không, và nếu có thì hoãn tới lúc nào.
func quietUntil(user *core.Record, now time.Time) (time.Time, bool) {
	if user == nil {
		return time.Time{}, false
	}
	var q struct {
		From    string `json:"from"`
		To      string `json:"to"`
		Enabled *bool  `json:"enabled"`
	}
	if err := user.UnmarshalJSONField("quiet_hours", &q); err != nil {
		return time.Time{}, false
	}
	if q.Enabled != nil && !*q.Enabled {
		return time.Time{}, false
	}
	from, okFrom := parseClock(q.From)
	to, okTo := parseClock(q.To)
	if !okFrom || !okTo {
		return time.Time{}, false
	}

	minutes := now.Hour()*60 + now.Minute()
	// Khoảng yên lặng thường vắt qua nửa đêm (22:00–07:00) nên phải xét hai chiều.
	inQuiet := from <= to && minutes >= from && minutes < to ||
		from > to && (minutes >= from || minutes < to)
	if !inQuiet {
		return time.Time{}, false
	}

	end := time.Date(now.Year(), now.Month(), now.Day(), to/60, to%60, 0, 0, now.Location())
	if !end.After(now) {
		end = end.AddDate(0, 0, 1)
	}
	return end, true
}

func parseClock(s string) (int, bool) {
	var h, m int
	if _, err := fmt.Sscanf(strings.TrimSpace(s), "%d:%d", &h, &m); err != nil {
		return 0, false
	}
	if h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}
