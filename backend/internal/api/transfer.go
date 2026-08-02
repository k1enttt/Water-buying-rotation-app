package api

import (
	"net/http"

	"github.com/pocketbase/pocketbase/core"
)

// transferAdmin trao quyền trưởng phòng cho một thành viên khác.
//
// Vai trưởng phòng nằm ở ba chỗ, mỗi chỗ một tập người đọc, nên phải ghi cả ba:
//
//	memberships.role    giao diện, và quyền gỡ phản đối / hủy quá hạn
//	rooms.admin_users   quyền sửa rooms và memberships
//	rooms.owner         quyền xoá phòng
//
// Phòng luôn có đúng một trưởng phòng: hạ hết admin cũ rồi nâng một người.
// Giao diện hiển thị một tên duy nhất ở dòng Trưởng phòng và trong câu chỉ chỗ
// liên hệ cho thành viên, nên nhiều admin là hiển thị sai.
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
	// Thành viên ảo không có tài khoản để đăng nhập, trao quyền cho họ là phòng
	// mất trưởng phòng vĩnh viễn.
	newOwner := target.GetString("user")
	if newOwner == "" {
		return e.BadRequestError("Người này chưa nhận tài khoản, chưa giữ quyền được", nil)
	}

	err = e.App.RunInTransaction(func(txApp core.App) error {
		members, err := roomMemberships(txApp, roomID)
		if err != nil {
			return err
		}
		// Hạ và nâng phải cùng một transaction: đứt ở giữa là phòng không còn
		// trưởng phòng nào, mà lúc đó cũng không ai sửa được rooms để tự cứu.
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
