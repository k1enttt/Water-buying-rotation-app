package api

import (
	"net/http"
	"time"

	"github.com/pocketbase/pocketbase/core"
)

// leaveRoom cho một người tự rời phòng.
//
// KHÔNG đụng vào sổ cái. Điểm cân bằng của người rời giữ nguyên, nên bất biến
// tổng = 0 vẫn đúng và lịch sử vẫn đối chiếu được. Ba lựa chọn xử lý nợ khi rời
// phòng (§5.2 E12: xóa nợ, giữ nguyên, chuyển cho người thay) là thao tác của
// admin, làm sau — mặc định ở đây là "giữ nguyên", lựa chọn an toàn nhất vì nó
// không sinh bút toán nào.
func leaveRoom(e *core.RequestEvent) error {
	roomID := e.Request.PathValue("id")
	me, err := membershipOf(e.App, roomID, e.Auth.Id)
	if err != nil {
		return e.ForbiddenError("Bạn không ở trong phòng này", nil)
	}

	var archived bool
	err = e.App.RunInTransaction(func(txApp core.App) error {
		me.Set("status", "left")
		me.Set("left_at", time.Now().UTC())
		me.Set("role", "member")
		if err := txApp.Save(me); err != nil {
			return err
		}

		room, err := txApp.FindRecordById("rooms", roomID)
		if err != nil {
			return err
		}
		room.Set("member_users", withoutID(room.GetStringSlice("member_users"), e.Auth.Id))
		room.Set("admin_users", withoutID(room.GetStringSlice("admin_users"), e.Auth.Id))

		remaining, err := roomMemberships(txApp, roomID)
		if err != nil {
			return err
		}

		switch {
		case len(remaining) == 0:
			// Người cuối cùng rời đi. Đóng băng phòng thay vì để nó lơ lửng ở
			// trạng thái active mà không ai vào được nữa.
			room.Set("status", "archived")
			archived = true

		case len(room.GetStringSlice("admin_users")) == 0:
			// Phòng vừa mất admin cuối cùng: nâng người ở lâu nhất (§5.2 E16).
			// Chỉ xét người đã gắn tài khoản — thành viên ảo không đăng nhập được
			// nên trao quyền cho họ là trao vào chỗ trống.
			var senior *core.Record
			for _, m := range remaining {
				if m.GetString("user") == "" {
					continue
				}
				if senior == nil ||
					m.GetDateTime("joined_at").Time().Before(senior.GetDateTime("joined_at").Time()) {
					senior = m
				}
			}
			if senior != nil {
				senior.Set("role", "admin")
				if err := txApp.Save(senior); err != nil {
					return err
				}
				room.Set("admin_users", []string{senior.GetString("user")})
			}
		}

		if err := txApp.Save(room); err != nil {
			return err
		}
		return logActivity(txApp, roomID, me.Id, "member_left", map[string]any{
			"displayName": me.GetString("display_name"),
		})
	})
	if err != nil {
		return err
	}

	return e.JSON(http.StatusOK, map[string]any{"ok": true, "archived": archived})
}

func withoutID(ids []string, drop string) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if id != drop {
			out = append(out, id)
		}
	}
	return out
}
