package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/tools/types"
)

// Dọn phần schema không còn nghiệp vụ nào đứng sau.
//
// `absences` đi theo E10 (đặt lịch vắng trước) — các thành viên tự hẹn nhau,
// app chỉ giữ công tắc bật/tắt "đang vắng" bằng tay của E8. `purchases.photo`
// đi theo việc bỏ đính ảnh, vì mua nước không có hóa đơn. Trạng thái phòng
// `paused` đi theo E15.
//
// `invites` và `memberships.claim_token` thì khác: chúng chưa từng được dùng.
// Mã mời đọc thẳng từ `rooms.code`, còn nhận thành viên ảo đi bằng id. Riêng
// `invites` đáng bỏ hơn cả vì nó đang mở quyền ghi cho mọi thành viên phòng vào
// một bảng không ai đọc — một bề mặt tấn công không đổi lại được gì.
func init() {
	m.Register(func(app core.App) error {
		for _, name := range []string{"absences", "invites"} {
			c, err := app.FindCollectionByNameOrId(name)
			if err != nil {
				continue // đã không còn thì thôi
			}
			if err := app.Delete(c); err != nil {
				return err
			}
		}

		purchases, err := app.FindCollectionByNameOrId("purchases")
		if err != nil {
			return err
		}
		purchases.Fields.RemoveByName("photo")
		if err := app.Save(purchases); err != nil {
			return err
		}

		memberships, err := app.FindCollectionByNameOrId("memberships")
		if err != nil {
			return err
		}
		memberships.Fields.RemoveByName("claim_token")
		if err := app.Save(memberships); err != nil {
			return err
		}

		rooms, err := app.FindCollectionByNameOrId("rooms")
		if err != nil {
			return err
		}
		rooms.Fields.Add(&core.SelectField{
			Name: "status", MaxSelect: 1, Values: []string{"active", "archived"},
		})
		return app.Save(rooms)
	}, func(app core.App) error {
		rooms, err := app.FindCollectionByNameOrId("rooms")
		if err != nil {
			return err
		}
		rooms.Fields.Add(&core.SelectField{
			Name: "status", MaxSelect: 1, Values: []string{"active", "paused", "archived"},
		})
		if err := app.Save(rooms); err != nil {
			return err
		}

		memberships, err := app.FindCollectionByNameOrId("memberships")
		if err != nil {
			return err
		}
		memberships.Fields.Add(&core.TextField{Name: "claim_token", Max: 64})
		if err := app.Save(memberships); err != nil {
			return err
		}

		purchases, err := app.FindCollectionByNameOrId("purchases")
		if err != nil {
			return err
		}
		purchases.Fields.Add(&core.FileField{Name: "photo", MaxSelect: 1, MaxSize: 5 << 20})
		if err := app.Save(purchases); err != nil {
			return err
		}

		absences := core.NewBaseCollection("absences")
		absences.Fields.Add(&core.RelationField{
			Name: "membership", Required: true, MaxSelect: 1, CascadeDelete: true,
			CollectionId: memberships.Id,
		})
		absences.Fields.Add(&core.DateField{Name: "from_date", Required: true})
		absences.Fields.Add(&core.DateField{Name: "to_date"})
		absences.Fields.Add(&core.TextField{Name: "reason", Max: 200})
		addTimestamps(absences)
		absences.ListRule = types.Pointer(absenceMemberRule)
		absences.ViewRule = types.Pointer(absenceMemberRule)
		absences.CreateRule = types.Pointer(absenceMemberRule)
		absences.UpdateRule = types.Pointer(absenceMemberRule)
		if err := app.Save(absences); err != nil {
			return err
		}

		invites := core.NewBaseCollection("invites")
		invites.Fields.Add(&core.RelationField{
			Name: "room", Required: true, MaxSelect: 1, CascadeDelete: true, CollectionId: rooms.Id,
		})
		invites.Fields.Add(&core.TextField{Name: "code", Required: true, Max: 32})
		invites.Fields.Add(&core.DateField{Name: "expires_at"})
		invites.Fields.Add(&core.NumberField{Name: "max_uses"})
		invites.Fields.Add(&core.NumberField{Name: "used_count"})
		addTimestamps(invites)
		invites.AddIndex("idx_invites_code", true, "code", "")
		applyRoomRules(invites)
		return app.Save(invites)
	})
}
