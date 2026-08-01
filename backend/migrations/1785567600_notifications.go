package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/tools/types"
)

// Hộp thư trong app. Mọi thông báo vào đây trước; Web Push chỉ là cách đánh thức
// người dùng khi họ đang ở ngoài app (§11.2). Từ chối quyền push thì vẫn thấy đủ
// ở đây, không mất thông tin nào.
func init() {
	m.Register(func(app core.App) error {
		rooms, err := app.FindCollectionByNameOrId("rooms")
		if err != nil {
			return err
		}
		memberships, err := app.FindCollectionByNameOrId("memberships")
		if err != nil {
			return err
		}

		c := core.NewBaseCollection("notifications")
		c.Fields.Add(&core.RelationField{
			Name: "room", Required: true, MaxSelect: 1, CascadeDelete: true, CollectionId: rooms.Id,
		})
		c.Fields.Add(&core.RelationField{
			Name: "recipient", Required: true, MaxSelect: 1, CascadeDelete: true, CollectionId: memberships.Id,
		})
		// actor rỗng khi thông báo do hệ thống sinh chứ không do ai gây ra.
		c.Fields.Add(&core.RelationField{
			Name: "actor", MaxSelect: 1, CollectionId: memberships.Id,
		})
		c.Fields.Add(&core.SelectField{
			Name: "type", Required: true, MaxSelect: 1,
			Values: []string{
				"nudge", "turn_assigned", "purchase_recorded",
				"needs_confirm", "overdue", "dispute",
			},
		})
		// Nội dung dựng sẵn ở backend để client chỉ việc hiển thị — cùng một câu
		// dùng lại được cho cả hộp thư lẫn thông báo đẩy.
		c.Fields.Add(&core.TextField{Name: "title", Required: true, Max: 120})
		c.Fields.Add(&core.TextField{Name: "body", Max: 300})
		c.Fields.Add(&core.DateField{Name: "read_at"})
		// Khác rỗng = đang bị hoãn vì giờ yên lặng (§11.3).
		c.Fields.Add(&core.DateField{Name: "deliver_after"})
		addTimestamps(c)
		c.AddIndex("idx_notifications_recipient", false, "recipient, created", "")

		// Chỉ người nhận thấy thư của mình — không dùng roomMemberRule, vì cả
		// phòng đọc được hộp thư của nhau là chuyện khác hẳn.
		mine := `@request.auth.id != "" && recipient.user.id = @request.auth.id`
		c.ListRule = types.Pointer(mine)
		c.ViewRule = types.Pointer(mine)
		// Chỉ cho đánh dấu đã đọc, và chỉ trên thư của chính mình.
		c.UpdateRule = types.Pointer(mine)
		// CreateRule/DeleteRule để nil: client không tự tạo hay xóa thông báo.
		return app.Save(c)
	}, func(app core.App) error {
		c, err := app.FindCollectionByNameOrId("notifications")
		if err != nil {
			return nil
		}
		return app.Delete(c)
	})
}
