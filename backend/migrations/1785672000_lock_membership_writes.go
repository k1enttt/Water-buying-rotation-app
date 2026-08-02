package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/tools/types"
)

// Chỉ trưởng phòng mới ghi được vào memberships của phòng đó.
//
// Cùng ý với roomWriteRule của collection `rooms`, nhưng phải đi qua quan hệ
// `room` vì ở đây chủ phòng và danh sách admin nằm ở bản ghi khác.
const roomAdminRule = `@request.auth.id != "" && ` +
	`(room.owner.id = @request.auth.id || room.admin_users.id ?= @request.auth.id)`

// Chỉ trưởng phòng ghi được vào memberships.
//
// roomMemberRule cho mọi thành viên PATCH mọi bản ghi trong phòng — đủ để tự đặt
// role="admin", đổi display_name người khác, hay ghi đè purchase_count. Giao diện
// không vá được lỗ này, phải chặn ở rule.
//
// List/View giữ nguyên để ai cũng đọc được danh sách phòng; Create giữ nguyên vì
// claimMembership cần. Hook Go ghi bằng app.Save nên các bút toán cache không đi
// qua rule này.
//
// Kéo theo: đổi thứ tự vòng thành việc của trưởng phòng, vì useSwapRotation ghi
// rotation_order thẳng từ client.
func init() {
	m.Register(func(app core.App) error {
		memberships, err := app.FindCollectionByNameOrId("memberships")
		if err != nil {
			return err
		}
		memberships.UpdateRule = types.Pointer(roomAdminRule)
		return app.Save(memberships)
	}, func(app core.App) error {
		memberships, err := app.FindCollectionByNameOrId("memberships")
		if err != nil {
			return err
		}
		memberships.UpdateRule = types.Pointer(roomMemberRule)
		return app.Save(memberships)
	})
}
