package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

// Hai route dưới đây bắt buộc phải tự viết: người sắp vào phòng CHƯA nằm trong
// rooms.member_users, mà mọi API rule đều dựa vào đúng trường đó — nên qua SDK
// họ không đọc nổi tên phòng lẫn danh sách thành viên để mà chọn mình là ai.

type inviteMember struct {
	MembershipID  string `json:"membershipId"`
	DisplayName   string `json:"displayName"`
	PurchaseCount int    `json:"purchaseCount"`
	Claimed       bool   `json:"claimed"`
	IsYou         bool   `json:"isYou"`
}

func findRoomByCode(app core.App, code string) (*core.Record, error) {
	return app.FindFirstRecordByFilter("rooms", "code = {:code}",
		dbx.Params{"code": strings.ToUpper(strings.TrimSpace(code))})
}

// previewInvite trả về đủ dữ liệu cho màn "Bạn là ai trong danh sách này?".
func previewInvite(e *core.RequestEvent) error {
	room, err := findRoomByCode(e.App, e.Request.PathValue("code"))
	if err != nil {
		return e.NotFoundError("Không tìm thấy phòng nào với mã này", nil)
	}
	records, err := roomMemberships(e.App, room.Id)
	if err != nil {
		return err
	}

	members := make([]inviteMember, 0, len(records))
	var alreadyIn bool
	for _, r := range records {
		userID := r.GetString("user")
		if userID == e.Auth.Id {
			alreadyIn = true
		}
		members = append(members, inviteMember{
			MembershipID:  r.Id,
			DisplayName:   r.GetString("display_name"),
			PurchaseCount: r.GetInt("purchase_count"),
			Claimed:       userID != "",
			IsYou:         userID == e.Auth.Id,
		})
	}

	var invitedBy string
	if owner, err := e.App.FindRecordById("users", room.GetString("owner")); err == nil {
		invitedBy = owner.GetString("name")
	}

	// Mỗi người chỉ giữ một phòng, nên vào phòng này nghĩa là rời phòng đang ở.
	// Client cần biết trước để hỏi lại, chứ không phải để họ bấm xong mới báo.
	var currentRoom map[string]any
	if others, err := otherMemberships(e.App, e.Auth.Id, room.Id); err == nil && len(others) > 0 {
		if cur, err := e.App.FindRecordById("rooms", others[0].GetString("room")); err == nil {
			currentRoom = map[string]any{"id": cur.Id, "name": cur.GetString("name")}
		}
	}

	return e.JSON(http.StatusOK, map[string]any{
		"roomId":      room.Id,
		"roomName":    room.GetString("name"),
		"invitedBy":   invitedBy,
		"alreadyIn":   alreadyIn,
		"members":     members,
		"currentRoom": currentRoom,
	})
}

type claimInput struct {
	// Chọn một trong hai: nhận một thành viên ảo có sẵn, hoặc tự thêm tên mới.
	MembershipID string `json:"membershipId"`
	DisplayName  string `json:"displayName"`
	// Xác nhận đã hiểu là vào phòng này thì rời phòng đang ở.
	LeaveCurrent bool `json:"leaveCurrent"`
}

// claimMembership gắn tài khoản người gọi vào một thành viên ảo, giữ nguyên toàn
// bộ lịch sử đã ghi hộ trước đó (§5.2 E13), rồi thêm họ vào rooms.member_users.
func claimMembership(e *core.RequestEvent) error {
	var in claimInput
	if err := e.BindBody(&in); err != nil {
		return e.BadRequestError("Dữ liệu không đọc được", err)
	}

	room, err := findRoomByCode(e.App, e.Request.PathValue("code"))
	if err != nil {
		return e.NotFoundError("Không tìm thấy phòng nào với mã này", nil)
	}

	var claimed *core.Record
	err = e.App.RunInTransaction(func(txApp core.App) error {
		if existing, err := membershipOf(txApp, room.Id, e.Auth.Id); err == nil {
			claimed = existing // vào lại phòng đã ở, không tạo thêm gì
			return nil
		}

		// Luật "mỗi người một phòng" phải gác ở đây chứ không chỉ ở giao diện:
		// /create đã chặn phòng thứ hai, nhưng link mời là lối vào thứ hai và một
		// tab để lâu vẫn gửi được request cũ. Rời phòng cũ nằm trong cùng
		// transaction với vào phòng mới, nếu không thì đứt giữa chừng sẽ để người
		// dùng vừa mất phòng cũ vừa chưa vào được phòng mới.
		others, err := otherMemberships(txApp, e.Auth.Id, room.Id)
		if err != nil {
			return err
		}
		if len(others) > 0 {
			if !in.LeaveCurrent {
				return e.BadRequestError(
					"Bạn đang ở một phòng khác. Vào phòng này thì phải rời phòng đó trước.", nil)
			}
			for _, m := range others {
				if _, err := leaveRoomTx(txApp, m.GetString("room"), e.Auth.Id); err != nil {
					return err
				}
			}
		}

		switch {
		case in.MembershipID != "":
			m, err := txApp.FindRecordById("memberships", in.MembershipID)
			if err != nil || m.GetString("room") != room.Id {
				return e.NotFoundError("Không có thành viên này trong phòng", nil)
			}
			if m.GetString("user") != "" {
				return e.BadRequestError("Tên này đã có người nhận rồi", nil)
			}
			m.Set("user", e.Auth.Id)
			if err := txApp.Save(m); err != nil {
				return err
			}
			claimed = m

		default:
			name := strings.TrimSpace(in.DisplayName)
			if name == "" {
				return e.BadRequestError("Cần chọn một tên hoặc nhập tên mới", nil)
			}
			col, err := txApp.FindCollectionByNameOrId("memberships")
			if err != nil {
				return err
			}
			siblings, err := roomMemberships(txApp, room.Id)
			if err != nil {
				return err
			}
			m := core.NewRecord(col)
			m.Set("room", room.Id)
			m.Set("user", e.Auth.Id)
			m.Set("display_name", name)
			m.Set("role", "member")
			m.Set("status", "active")
			// Người mới vào chèn cuối vòng; điểm cân bằng khởi tạo 0 nên họ chỉ
			// chịu nghĩa vụ từ các bình mua sau khi vào (§5.2 E11).
			m.Set("rotation_order", len(siblings)+1)
			m.Set("joined_at", time.Now().UTC())
			if err := txApp.Save(m); err != nil {
				return err
			}
			claimed = m
		}

		fresh, err := txApp.FindRecordById("rooms", room.Id)
		if err != nil {
			return err
		}
		users := fresh.GetStringSlice("member_users")
		for _, u := range users {
			if u == e.Auth.Id {
				return nil
			}
		}
		fresh.Set("member_users", append(users, e.Auth.Id))
		if err := txApp.Save(fresh); err != nil {
			return err
		}
		return logActivity(txApp, room.Id, claimed.Id, "membership_claimed", map[string]any{
			"displayName": claimed.GetString("display_name"),
		})
	})
	if err != nil {
		return err
	}

	return e.JSON(http.StatusOK, map[string]any{
		"roomId":       room.Id,
		"membershipId": claimed.Id,
		"displayName":  claimed.GetString("display_name"),
	})
}
