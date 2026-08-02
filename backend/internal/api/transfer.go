package api

import (
	"net/http"

	"github.com/pocketbase/pocketbase/core"
)

// transferAdmin trao quyền trưởng phòng cho một thành viên khác.
//
// Vai trưởng phòng nằm ở BA chỗ: memberships.role, rooms.admin_users và
// rooms.owner. Phải ghi cả ba. Bỏ sót rooms.owner là chuyển quyền giả — người
// vừa giao vẫn thỏa DeleteRule của rooms và vẫn qua được cờ canEdit ở màn Cài
// đặt, tức vẫn sửa được luật chơi.
//
// Sau khi chuyển, phòng có ĐÚNG MỘT trưởng phòng: hạ toàn bộ admin hiện tại rồi
// nâng đúng người được chọn. Schema cho phép nhiều admin nhưng nhiều trưởng
// phòng thì không trả lời được câu "cả phòng muốn đổi luật thì nhắn ai".
func transferAdmin(e *core.RequestEvent) error {
	roomID := e.Request.PathValue("id")

	me, err := membershipOf(e.App, roomID, e.Auth.Id)
	if err != nil || me.GetString("role") != "admin" {
		return e.ForbiddenError("Chỉ trưởng phòng mới chuyển quyền được", nil)
	}

	var body struct {
		MembershipID string `json:"membershipId"`
	}
	if err := e.BindBody(&body); err != nil {
		return e.BadRequestError("Thiếu membershipId", err)
	}

	target, err := e.App.FindRecordById("memberships", body.MembershipID)
	if err != nil || target.GetString("room") != roomID {
		return e.BadRequestError("Không tìm thấy thành viên này", nil)
	}
	if target.Id == me.Id {
		return e.BadRequestError("Bạn đang là trưởng phòng rồi", nil)
	}
	if target.GetString("status") == "left" {
		return e.BadRequestError("Người này đã rời phòng", nil)
	}
	// Thành viên ảo chưa gắn tài khoản nào nên không đăng nhập được — trao quyền
	// cho họ là trao vào chỗ trống, và phòng mất trưởng phòng vĩnh viễn.
	newOwner := target.GetString("user")
	if newOwner == "" {
		return e.BadRequestError("Người này chưa nhận tài khoản, chưa giữ quyền được", nil)
	}

	err = e.App.RunInTransaction(func(txApp core.App) error {
		members, err := roomMemberships(txApp, roomID)
		if err != nil {
			return err
		}
		// Hạ trước, nâng sau, cả hai trong một transaction. Đứt giữa chừng mà
		// không nguyên tử thì phòng không còn trưởng phòng nào, và lúc đó cũng
		// không ai sửa được rooms nữa để tự cứu.
		for _, m := range members {
			if m.Id != target.Id && m.GetString("role") == "admin" {
				m.Set("role", "member")
				if err := txApp.Save(m); err != nil {
					return err
				}
			}
		}

		target.Set("role", "admin")
		if err := txApp.Save(target); err != nil {
			return err
		}

		room, err := txApp.FindRecordById("rooms", roomID)
		if err != nil {
			return err
		}
		room.Set("admin_users", []string{newOwner})
		room.Set("owner", newOwner)
		return txApp.Save(room)
	})
	if err != nil {
		return err
	}

	return e.JSON(http.StatusOK, map[string]any{"ok": true})
}
