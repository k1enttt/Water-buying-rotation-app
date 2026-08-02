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
	if _, err := membershipOf(e.App, roomID, e.Auth.Id); err != nil {
		return e.ForbiddenError("Bạn không ở trong phòng này", nil)
	}

	var archived bool
	err := e.App.RunInTransaction(func(txApp core.App) error {
		var err error
		archived, err = leaveRoomTx(txApp, roomID, e.Auth.Id)
		return err
	})
	if err != nil {
		return err
	}

	return e.JSON(http.StatusOK, map[string]any{"ok": true, "archived": archived})
}

// leaveRoomTx là phần ruột của việc rời phòng, tách ra để dùng lại trong cùng
// một transaction với việc vào phòng mới — đổi phòng phải nguyên tử, nếu không
// thì đứt mạng giữa chừng sẽ để người dùng vừa mất phòng cũ vừa chưa vào phòng
// mới. Trả về true nếu phòng bị đóng vì hết người.
func leaveRoomTx(txApp core.App, roomID, userID string) (bool, error) {
	me, err := membershipOf(txApp, roomID, userID)
	if err != nil {
		return false, err
	}
	var archived bool

	err = func() error {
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
		room.Set("member_users", withoutID(room.GetStringSlice("member_users"), userID))
		room.Set("admin_users", withoutID(room.GetStringSlice("admin_users"), userID))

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

		// Người đã rời thì không giữ owner được nữa.
		//
		// DeleteRule của rooms chỉ xét owner, nên bỏ sót chỗ này là đảo ngược
		// quyền xoá phòng: người vừa đi vẫn xoá được, còn người đang điều hành
		// thì không. Phải chạy SAU nhánh nâng người ở trên để admin_users đã
		// chốt, và phải bám vào "người rời có phải owner không" chứ không phải
		// "có nâng ai không" — chủ phòng rời đi trong khi phòng vẫn còn admin
		// khác thì nhánh kia không chạy nhưng owner vẫn cần chuyển.
		if room.GetString("owner") == userID {
			if admins := room.GetStringSlice("admin_users"); len(admins) > 0 {
				room.Set("owner", admins[0])
			}
		}

		if err := txApp.Save(room); err != nil {
			return err
		}
		return logActivity(txApp, roomID, me.Id, "member_left", map[string]any{
			"displayName": me.GetString("display_name"),
		})
	}()
	return archived, err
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
