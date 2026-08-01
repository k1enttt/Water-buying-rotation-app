package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// Công tắc bật/tắt từng loại thông báo, để cạnh quiet_hours vì cùng thuộc về một
// tài khoản chứ không thuộc về một phòng: một người thường chỉ ở một phòng, và
// gộp vào users thì client sửa cả hai mục Cài đặt bằng một lần ghi.
//
// Hình dạng: {"purchaseRecorded": false}. Thiếu khóa = bật — mặc định của một
// thông báo là được gửi, phải chủ động tắt.
func init() {
	m.Register(func(app core.App) error {
		users, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		users.Fields.Add(&core.JSONField{Name: "notification_prefs", MaxSize: 1_000})
		return app.Save(users)
	}, func(app core.App) error {
		users, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return nil
		}
		users.Fields.RemoveByName("notification_prefs")
		return app.Save(users)
	})
}
