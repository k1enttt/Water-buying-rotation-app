package api

import (
	"time"

	"github.com/pocketbase/pocketbase/core"
)

const defaultAutoConfirmHours = 12

// autoConfirmPurchases chốt những bản ghi `pending` đã quá hạn chờ (§5.3 E22).
//
// Im lặng được hiểu là đồng ý, và phải như vậy: đa số bản ghi ghi hộ là đúng,
// bắt mọi người bấm xác nhận từng lần sẽ biến app thành một việc vặt phải làm.
// Ai thấy sai thì có nút phản đối, và cửa đó không đóng lại sau khi tự xác nhận.
func autoConfirmPurchases(app core.App) error {
	pending, err := app.FindRecordsByFilter("purchases", "status = 'pending'", "created", 500, 0)
	if err != nil {
		return err
	}
	now := time.Now()
	for _, p := range pending {
		if now.Sub(p.GetDateTime("created").Time()) < autoConfirmWindow(app, p.GetString("room")) {
			continue
		}
		p.Set("status", "confirmed")
		// confirmed_by để rỗng: không có người nào xác nhận cả, hết giờ thì thôi.
		// Điền bừa một cái tên vào đây là ghi vào lịch sử một việc không ai làm.
		if err := app.Save(p); err != nil {
			app.Logger().Warn("tự xác nhận lần mua hỏng", "err", err, "purchase", p.Id)
		}
	}
	return nil
}

func autoConfirmWindow(app core.App, roomID string) time.Duration {
	room, err := app.FindRecordById("rooms", roomID)
	if err != nil {
		return defaultAutoConfirmHours * time.Hour
	}
	var settings struct {
		AutoConfirmHours *int `json:"autoConfirmHours"`
	}
	if err := room.UnmarshalJSONField("settings", &settings); err != nil || settings.AutoConfirmHours == nil {
		return defaultAutoConfirmHours * time.Hour
	}
	return time.Duration(*settings.AutoConfirmHours) * time.Hour
}
