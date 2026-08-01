package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// Cắt schema theo mockup Rev 5 và chuyển sang đăng nhập chỉ bằng Google.
//
// Mockup bỏ hẳn khỏi sản phẩm: tình trạng bình nước, dự đoán ngày hết, kho bình
// dự trữ và vỏ bình, và khối 3 lựa chọn "mua hộ thế nào". Cả collection
// water_state lẫn hai field purchases.on_behalf_mode và purchases.is_stock đều
// nằm trọn trong danh sách đó.
func init() {
	m.Register(func(app core.App) error {
		if err := dropWaterState(app); err != nil {
			return err
		}
		if err := dropPurchaseFields(app); err != nil {
			return err
		}
		return enableGoogleOnlyAuth(app)
	}, func(app core.App) error {
		if err := restorePurchaseFields(app); err != nil {
			return err
		}
		if err := restoreWaterState(app); err != nil {
			return err
		}
		return restorePasswordAuth(app)
	})
}

func dropWaterState(app core.App) error {
	c, err := app.FindCollectionByNameOrId("water_state")
	if err != nil {
		return nil // đã không còn thì thôi
	}
	return app.Delete(c)
}

func dropPurchaseFields(app core.App) error {
	c, err := app.FindCollectionByNameOrId("purchases")
	if err != nil {
		return err
	}
	c.Fields.RemoveByName("on_behalf_mode")
	c.Fields.RemoveByName("is_stock")
	return app.Save(c)
}

// enableGoogleOnlyAuth tắt đăng nhập bằng mật khẩu và bật OAuth2. Client id và
// secret KHÔNG đặt ở đây: OAuth2ProviderConfig.Validate() bắt buộc chúng khác
// rỗng, và secret không được vào git. Provider nạp từ biến môi trường lúc khởi
// động — xem backend/auth.go.
func enableGoogleOnlyAuth(app core.App) error {
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return err
	}
	users.PasswordAuth.Enabled = false
	users.OAuth2.Enabled = true
	// Lấy sẵn tên và ảnh từ hồ sơ Google để khỏi hỏi lại người dùng.
	users.OAuth2.MappedFields = core.OAuth2KnownFields{
		Name:      "name",
		AvatarURL: "avatar",
	}
	return app.Save(users)
}

func restorePasswordAuth(app core.App) error {
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return err
	}
	users.PasswordAuth.Enabled = true
	users.OAuth2.Enabled = false
	users.OAuth2.MappedFields = core.OAuth2KnownFields{}
	return app.Save(users)
}

func restorePurchaseFields(app core.App) error {
	c, err := app.FindCollectionByNameOrId("purchases")
	if err != nil {
		return err
	}
	c.Fields.Add(&core.BoolField{Name: "is_stock"})
	c.Fields.Add(&core.SelectField{
		Name: "on_behalf_mode", MaxSelect: 1,
		Values: []string{"debt", "credit_owner", "gift"},
	})
	return app.Save(c)
}

func restoreWaterState(app core.App) error {
	rooms, err := app.FindCollectionByNameOrId("rooms")
	if err != nil {
		return err
	}
	memberships, err := app.FindCollectionByNameOrId("memberships")
	if err != nil {
		return err
	}

	c := core.NewBaseCollection("water_state")
	c.Fields.Add(&core.RelationField{
		Name: "room", Required: true, MaxSelect: 1, CascadeDelete: true, CollectionId: rooms.Id,
	})
	c.Fields.Add(&core.SelectField{
		Name: "level", MaxSelect: 1, Values: []string{"full", "low", "empty"},
	})
	c.Fields.Add(&core.DateField{Name: "level_updated_at"})
	c.Fields.Add(&core.RelationField{
		Name: "level_updated_by", MaxSelect: 1, CollectionId: memberships.Id,
	})
	c.Fields.Add(&core.DateField{Name: "current_cycle_started_at"})
	c.Fields.Add(&core.NumberField{Name: "stock_count"})
	c.Fields.Add(&core.NumberField{Name: "empty_bottles"})
	addTimestamps(c)
	c.AddIndex("idx_water_state_room", true, "room", "")
	applyRoomRules(c)
	return app.Save(c)
}
