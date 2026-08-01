// Package migrations chứa schema dưới dạng code. Chạy tự động lúc khởi động.
package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/tools/types"
)

// Rule chung cho mọi collection thuộc về một phòng: chỉ thành viên phòng đó mới
// đọc/ghi được. Dựa vào trường denormalize rooms.member_users (§8.4).
const (
	roomMemberRule    = `@request.auth.id != "" && room.member_users.id ?= @request.auth.id`
	absenceMemberRule = `@request.auth.id != "" && membership.room.member_users.id ?= @request.auth.id`
	roomSelfRule      = `@request.auth.id != "" && member_users.id ?= @request.auth.id`

	// Đặc tả §8.4 viết rule này bằng ba mệnh đề @collection.memberships rời nhau.
	// Mỗi `?=` là một phép "có dòng nào khớp không" độc lập, nên chúng không ràng
	// buộc vào cùng một bản ghi: admin của phòng A sẽ sửa được phòng B. Dùng
	// trường denormalize admin_users — đúng cách mà §8.4 đã chọn cho member_users.
	roomWriteRule = `owner.id = @request.auth.id || admin_users.id ?= @request.auth.id`
)

func init() {
	m.Register(up, down)
}

func up(app core.App) error {
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return err
	}
	// §8.2: nhiều thiết bị cho một tài khoản, và giờ yên lặng theo người dùng.
	users.Fields.Add(&core.JSONField{Name: "push_subscriptions", MaxSize: 100_000})
	users.Fields.Add(&core.JSONField{Name: "quiet_hours", MaxSize: 1_000})
	if err := app.Save(users); err != nil {
		return err
	}

	rooms := core.NewBaseCollection("rooms")
	rooms.Fields.Add(&core.TextField{Name: "name", Required: true, Max: 100})
	rooms.Fields.Add(&core.TextField{Name: "code", Required: true, Min: 6, Max: 6})
	rooms.Fields.Add(&core.RelationField{
		Name: "owner", Required: true, MaxSelect: 1, CollectionId: users.Id,
	})
	rooms.Fields.Add(&core.RelationField{
		Name: "member_users", MaxSelect: 20, CollectionId: users.Id,
	})
	rooms.Fields.Add(&core.RelationField{
		Name: "admin_users", MaxSelect: 20, CollectionId: users.Id,
	})
	rooms.Fields.Add(&core.JSONField{Name: "settings", MaxSize: 10_000})
	rooms.Fields.Add(&core.SelectField{
		Name: "status", MaxSelect: 1, Values: []string{"active", "paused", "archived"},
	})
	rooms.Fields.Add(&core.TextField{Name: "current_term", Max: 50})
	addTimestamps(rooms)
	rooms.AddIndex("idx_rooms_code", true, "code", "")
	rooms.ListRule = types.Pointer(roomSelfRule)
	rooms.ViewRule = types.Pointer(roomSelfRule)
	rooms.CreateRule = types.Pointer(`@request.auth.id != ""`)
	rooms.UpdateRule = types.Pointer(roomWriteRule)
	rooms.DeleteRule = types.Pointer(`owner.id = @request.auth.id`)
	if err := app.Save(rooms); err != nil {
		return err
	}

	memberships := core.NewBaseCollection("memberships")
	memberships.Fields.Add(&core.RelationField{
		Name: "room", Required: true, MaxSelect: 1, CascadeDelete: true, CollectionId: rooms.Id,
	})
	// user rỗng = thành viên ảo chưa ai nhận (§5.2 E13).
	memberships.Fields.Add(&core.RelationField{
		Name: "user", MaxSelect: 1, CollectionId: users.Id,
	})
	memberships.Fields.Add(&core.TextField{Name: "display_name", Required: true, Max: 50})
	memberships.Fields.Add(&core.SelectField{
		Name: "role", MaxSelect: 1, Values: []string{"admin", "member"},
	})
	memberships.Fields.Add(&core.SelectField{
		Name: "status", MaxSelect: 1, Values: []string{"active", "unavailable", "left"},
	})
	memberships.Fields.Add(&core.NumberField{Name: "rotation_order"})
	// Ba trường dưới là cache đọc nhanh của turn_ledger. Nguồn sự thật vẫn là
	// sổ cái; route recalc dựng lại chúng khi nghi lệch (§8.2, §9.1).
	memberships.Fields.Add(&core.NumberField{Name: "balance_units"})
	memberships.Fields.Add(&core.NumberField{Name: "purchase_count"})
	memberships.Fields.Add(&core.DateField{Name: "last_purchased_at"})
	memberships.Fields.Add(&core.DateField{Name: "joined_at"})
	memberships.Fields.Add(&core.DateField{Name: "left_at"})
	memberships.Fields.Add(&core.TextField{Name: "claim_token", Max: 64})
	addTimestamps(memberships)
	applyRoomRules(memberships)
	if err := app.Save(memberships); err != nil {
		return err
	}

	purchases := core.NewBaseCollection("purchases")
	purchases.Fields.Add(&core.RelationField{
		Name: "room", Required: true, MaxSelect: 1, CascadeDelete: true, CollectionId: rooms.Id,
	})
	// Nhiều người = mua chung, lượt chia đều (§5.1 E4).
	purchases.Fields.Add(&core.RelationField{
		Name: "credited_to", Required: true, MaxSelect: 20, CollectionId: memberships.Id,
	})
	purchases.Fields.Add(&core.RelationField{
		Name: "fulfilled_by", MaxSelect: 1, CollectionId: memberships.Id,
	})
	purchases.Fields.Add(&core.NumberField{Name: "quantity", Required: true, Min: types.Pointer(1.0)})
	purchases.Fields.Add(&core.DateField{Name: "occurred_at", Required: true})
	purchases.Fields.Add(&core.BoolField{Name: "is_stock"})
	purchases.Fields.Add(&core.TextField{Name: "note", Max: 500})
	purchases.Fields.Add(&core.FileField{Name: "photo", MaxSelect: 1, MaxSize: 5 << 20})
	purchases.Fields.Add(&core.SelectField{
		Name: "status", MaxSelect: 1,
		Values: []string{"pending", "confirmed", "disputed", "void"},
	})
	purchases.Fields.Add(&core.RelationField{
		Name: "confirmed_by", MaxSelect: 1, CollectionId: memberships.Id,
	})
	purchases.Fields.Add(&core.TextField{Name: "void_reason", Max: 500})
	purchases.Fields.Add(&core.RelationField{
		Name: "created_by", Required: true, MaxSelect: 1, CollectionId: memberships.Id,
	})
	purchases.Fields.Add(&core.SelectField{
		Name: "on_behalf_mode", MaxSelect: 1,
		Values: []string{"debt", "credit_owner", "gift"}, // E1 / E2 / E3
	})
	addTimestamps(purchases)
	applyRoomRules(purchases)
	if err := app.Save(purchases); err != nil {
		return err
	}

	// turn_ledger chỉ ghi thêm và CHỈ hook backend được ghi. Client không bao giờ
	// tự tạo bút toán — đó là thứ giữ cho bất biến "tổng = 0" luôn đúng (§8.4).
	ledger := core.NewBaseCollection("turn_ledger")
	ledger.Fields.Add(&core.RelationField{
		Name: "room", Required: true, MaxSelect: 1, CascadeDelete: true, CollectionId: rooms.Id,
	})
	ledger.Fields.Add(&core.RelationField{
		Name: "membership", Required: true, MaxSelect: 1, CollectionId: memberships.Id,
	})
	// Đơn vị 720720 = 1 lượt. Số nguyên để không bao giờ trôi số (§4.3).
	ledger.Fields.Add(&core.NumberField{Name: "delta_units", OnlyInt: true})
	ledger.Fields.Add(&core.SelectField{
		Name: "reason", Required: true, MaxSelect: 1,
		Values: []string{
			"contribution", "consumption", "void_reversal", "gift",
			"swap", "leave_writeoff", "admin_adjust", "term_reset",
		},
	})
	ledger.Fields.Add(&core.RelationField{
		Name: "purchase", MaxSelect: 1, CollectionId: purchases.Id,
	})
	ledger.Fields.Add(&core.TextField{Name: "note", Max: 500})
	ledger.Fields.Add(&core.RelationField{
		Name: "created_by", MaxSelect: 1, CollectionId: memberships.Id,
	})
	ledger.Fields.Add(&core.DateField{Name: "occurred_at", Required: true})
	addTimestamps(ledger)
	ledger.ListRule = types.Pointer(roomMemberRule)
	ledger.ViewRule = types.Pointer(roomMemberRule)
	// CreateRule/UpdateRule/DeleteRule để nil = chỉ hook backend ghi được.
	if err := app.Save(ledger); err != nil {
		return err
	}

	waterState := core.NewBaseCollection("water_state")
	waterState.Fields.Add(&core.RelationField{
		Name: "room", Required: true, MaxSelect: 1, CascadeDelete: true, CollectionId: rooms.Id,
	})
	waterState.Fields.Add(&core.SelectField{
		Name: "level", MaxSelect: 1, Values: []string{"full", "low", "empty"},
	})
	waterState.Fields.Add(&core.DateField{Name: "level_updated_at"})
	waterState.Fields.Add(&core.RelationField{
		Name: "level_updated_by", MaxSelect: 1, CollectionId: memberships.Id,
	})
	waterState.Fields.Add(&core.DateField{Name: "current_cycle_started_at"})
	waterState.Fields.Add(&core.NumberField{Name: "stock_count"})
	waterState.Fields.Add(&core.NumberField{Name: "empty_bottles"})
	addTimestamps(waterState)
	waterState.AddIndex("idx_water_state_room", true, "room", "")
	applyRoomRules(waterState)
	if err := app.Save(waterState); err != nil {
		return err
	}

	absences := core.NewBaseCollection("absences")
	absences.Fields.Add(&core.RelationField{
		Name: "membership", Required: true, MaxSelect: 1, CascadeDelete: true, CollectionId: memberships.Id,
	})
	absences.Fields.Add(&core.DateField{Name: "from_date", Required: true})
	// to_date rỗng = chưa hẹn ngày về (§8.2).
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
	if err := app.Save(invites); err != nil {
		return err
	}

	// Nhật ký mọi thao tác — "trọng tài" khi cả phòng cãi nhau (§8.2).
	activityLog := core.NewBaseCollection("activity_log")
	activityLog.Fields.Add(&core.RelationField{
		Name: "room", Required: true, MaxSelect: 1, CascadeDelete: true, CollectionId: rooms.Id,
	})
	activityLog.Fields.Add(&core.RelationField{
		Name: "actor", MaxSelect: 1, CollectionId: memberships.Id,
	})
	activityLog.Fields.Add(&core.TextField{Name: "type", Required: true, Max: 50})
	activityLog.Fields.Add(&core.JSONField{Name: "payload", MaxSize: 100_000})
	addTimestamps(activityLog)
	activityLog.ListRule = types.Pointer(roomMemberRule)
	activityLog.ViewRule = types.Pointer(roomMemberRule)
	return app.Save(activityLog)
}

func down(app core.App) error {
	// Xóa ngược thứ tự tạo để không vướng ràng buộc quan hệ.
	names := []string{
		"activity_log", "invites", "absences", "water_state",
		"turn_ledger", "purchases", "memberships", "rooms",
	}
	for _, name := range names {
		c, err := app.FindCollectionByNameOrId(name)
		if err != nil {
			continue // đã không còn thì thôi
		}
		if err := app.Delete(c); err != nil {
			return err
		}
	}
	return nil
}

func addTimestamps(c *core.Collection) {
	c.Fields.Add(&core.AutodateField{Name: "created", OnCreate: true})
	c.Fields.Add(&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true})
}

// applyRoomRules mở đọc/ghi cho thành viên phòng, và chặn xóa cứng từ client —
// nghiệp vụ chỉ hủy mềm qua status = void (§13).
func applyRoomRules(c *core.Collection) {
	c.ListRule = types.Pointer(roomMemberRule)
	c.ViewRule = types.Pointer(roomMemberRule)
	c.CreateRule = types.Pointer(roomMemberRule)
	c.UpdateRule = types.Pointer(roomMemberRule)
}
