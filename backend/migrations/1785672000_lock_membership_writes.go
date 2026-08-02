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

// Siết quyền ghi memberships.
//
// applyRoomRules đặt UpdateRule = roomMemberRule, tức BẤT KỲ thành viên nào của
// phòng cũng PATCH được BẤT KỲ bản ghi membership nào trong phòng đó — kể cả tự
// đặt role="admin" cho mình, đổi display_name của người khác, hay ghi đè
// purchase_count. Ẩn nút trên giao diện không vá được lỗ này.
//
// Chỉ đổi UpdateRule. List/View giữ nguyên vì mọi thành viên vẫn phải đọc được
// danh sách phòng; Create giữ nguyên vì claimMembership cần nó.
//
// Kéo theo đúng một chỗ, và đúng theo ý muốn: useSwapRotation ghi thẳng
// rotation_order từ client nên đổi thứ tự vòng giờ thành việc của trưởng phòng,
// khớp mockup Rev 7. Các bút toán cache do hook Go ghi bằng app.Save nên không
// đi qua API rule, không ảnh hưởng.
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
