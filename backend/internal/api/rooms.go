package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"

	"github.com/k1enttt/water-buying-rotation-app/backend/internal/ledger"
)

// RegisterRoutes gắn các route tự viết. Chỉ những việc mà API rule của collection
// không làm nổi mới lên đây — ghi nhận mua vẫn dùng thẳng SDK.
func RegisterRoutes(se *core.ServeEvent) {
	g := se.Router.Group("/api")
	g.Bind(apis.RequireAuth())

	g.POST("/rooms", createRoom)
	g.GET("/rooms/{id}/next", nextBuyer)
	g.POST("/rooms/{id}/nudge", nudge)
	g.POST("/rooms/{id}/leave", leaveRoom)
	g.POST("/rooms/{id}/transfer", transferAdmin)
	g.GET("/invites/{code}", previewInvite)
	g.POST("/invites/{code}/claim", claimMembership)

	g.GET("/push/key", pushPublicKey)
	g.POST("/push/subscribe", subscribePush)
	g.POST("/push/unsubscribe", unsubscribePush)
}

// RegisterCron gắn các việc chạy theo lịch.
func RegisterCron(app core.App) {
	// Thông báo bị hoãn qua giờ yên lặng cần có người đẩy đi khi tới giờ, nếu
	// không nó nằm mãi trong hộp thư mà không ai được đánh thức.
	app.Cron().MustAdd("deliver_due_notifications", "*/5 * * * *", func() {
		if err := deliverDueNotifications(app); err != nil {
			app.Logger().Warn("đẩy thông báo tới hạn hỏng", "err", err)
		}
	})

	// Bản ghi chờ xác nhận không được treo vô hạn: quá hạn thì coi như đồng ý.
	app.Cron().MustAdd("auto_confirm_purchases", "0 * * * *", func() {
		if err := autoConfirmPurchases(app); err != nil {
			app.Logger().Warn("tự xác nhận lần mua hỏng", "err", err)
		}
	})
}

type createRoomInput struct {
	Name        string   `json:"name"`
	UnitLabel   string   `json:"unitLabel"`
	MemberNames []string `json:"memberNames"`
}

// createRoom tạo phòng cùng toàn bộ thành viên trong một transaction.
//
// Không để client tự ghép bằng nhiều lần gọi SDK vì hai lẽ: mã phòng phải sinh
// bằng crypto ở server (§13), và nửa chừng đứt mạng sẽ để lại một phòng dở dang
// đang giữ một mã 6 ký tự có unique index — không đòi lại được.
func createRoom(e *core.RequestEvent) error {
	var in createRoomInput
	if err := e.BindBody(&in); err != nil {
		return e.BadRequestError("Dữ liệu không đọc được", err)
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return e.BadRequestError("Phòng phải có tên", nil)
	}

	names := make([]string, 0, len(in.MemberNames))
	seen := map[string]bool{}
	for _, n := range in.MemberNames {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		if key := strings.ToLower(n); !seen[key] {
			seen[key] = true
			names = append(names, n)
		}
	}
	if len(names) == 0 {
		return e.BadRequestError("Phòng phải có ít nhất một thành viên", nil)
	}

	unitLabel := strings.TrimSpace(in.UnitLabel)
	if unitLabel == "" {
		unitLabel = "bình 20L"
	}

	var room *core.Record
	err := e.App.RunInTransaction(func(txApp core.App) error {
		code, err := newRoomCode()
		if err != nil {
			return err
		}
		roomCol, err := txApp.FindCollectionByNameOrId("rooms")
		if err != nil {
			return err
		}
		room = core.NewRecord(roomCol)
		room.Set("name", in.Name)
		room.Set("code", code)
		room.Set("owner", e.Auth.Id)
		room.Set("member_users", []string{e.Auth.Id})
		room.Set("admin_users", []string{e.Auth.Id})
		room.Set("status", "active")
		room.Set("settings", map[string]any{"bottleLabel": unitLabel})
		if err := txApp.Save(room); err != nil {
			return err
		}

		memberCol, err := txApp.FindCollectionByNameOrId("memberships")
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		for i, name := range names {
			m := core.NewRecord(memberCol)
			m.Set("room", room.Id)
			m.Set("display_name", name)
			m.Set("status", "active")
			m.Set("rotation_order", i+1)
			m.Set("joined_at", now)
			// Người tạo là thành viên số 1 và đã gắn tài khoản; những người còn
			// lại là thành viên ảo, chờ chính chủ nhận (§5.2 E13).
			if i == 0 {
				m.Set("user", e.Auth.Id)
				m.Set("role", "admin")
			} else {
				m.Set("role", "member")
			}
			if err := txApp.Save(m); err != nil {
				return err
			}
		}
		return logActivity(txApp, room.Id, "", "room_created", map[string]any{
			"name": in.Name, "memberCount": len(names),
		})
	})
	if err != nil {
		return err
	}

	return e.JSON(http.StatusOK, map[string]any{
		"id":   room.Id,
		"name": room.GetString("name"),
		"code": room.GetString("code"),
	})
}

type queueEntry struct {
	MembershipID string `json:"membershipId"`
	DisplayName  string `json:"displayName"`
	IsYou        bool   `json:"isYou"`
}

// standing là một dòng trong bảng cân bằng của màn "Vì sao đến lượt X" (§4.6).
type standing struct {
	queueEntry
	PurchaseCount int    `json:"purchaseCount"`
	LastPurchased string `json:"lastPurchasedAt"`
	Eligible      bool   `json:"eligible"`
	// ShortfallBottles đã quy đổi sẵn sang số bình: đặc tả §4.6 cấm đẩy điểm cân
	// bằng dạng phân số ra giao diện, nên frontend không bao giờ nhìn thấy
	// balance_units và cũng không cần biết quy tắc làm tròn.
	ShortfallBottles int `json:"shortfallBottles"`
}

type nextResponse struct {
	// Next rỗng khi không ai đủ điều kiện mua (§5.4 E28).
	Next  *standing    `json:"next"`
	Queue []queueEntry `json:"queue"`
	// Criterion cho biết tiêu chí nào đã chọn ra người tới lượt, để lời giải
	// thích nói đúng thứ vừa xảy ra.
	Criterion string     `json:"criterion"`
	Standings []standing `json:"standings"`
}

// nextBuyer trả về người tới lượt cùng hàng chờ dự đoán.
//
// Tính ở server để thuật toán chỉ tồn tại một bản, trong internal/ledger đã có
// test. Để frontend tự sắp xếp là nhân đôi nó sang TypeScript.
func nextBuyer(e *core.RequestEvent) error {
	roomID := e.Request.PathValue("id")
	me, err := membershipOf(e.App, roomID, e.Auth.Id)
	if err != nil {
		return e.ForbiddenError("Bạn không ở trong phòng này", nil)
	}

	records, err := roomMemberships(e.App, roomID)
	if err != nil {
		return err
	}
	nameOf := make(map[string]string, len(records))
	members := make([]ledger.Member, 0, len(records))
	out := nextResponse{Queue: []queueEntry{}, Standings: []standing{}}

	for _, r := range records {
		nameOf[r.Id] = r.GetString("display_name")
		m := memberOf(r)
		members = append(members, m)
		out.Standings = append(out.Standings, standing{
			queueEntry: queueEntry{
				MembershipID: r.Id, DisplayName: r.GetString("display_name"), IsYou: r.Id == me.Id,
			},
			PurchaseCount:    r.GetInt("purchase_count"),
			LastPurchased:    r.GetDateTime("last_purchased_at").String(),
			Eligible:         m.IsActive(),
			ShortfallBottles: ledger.Shortfall(m.Balance),
		})
	}

	if n, criterion := ledger.WhyNext(members); n != nil {
		out.Criterion = string(criterion)
		out.Next = &standing{
			queueEntry: queueEntry{
				MembershipID: n.ID, DisplayName: nameOf[n.ID], IsYou: n.ID == me.Id,
			},
			Eligible:         true,
			ShortfallBottles: ledger.Shortfall(n.Balance),
		}
		for _, s := range out.Standings {
			if s.MembershipID == n.ID {
				out.Next.PurchaseCount = s.PurchaseCount
				out.Next.LastPurchased = s.LastPurchased
				break
			}
		}
	}
	for _, m := range ledger.Queue(members, 3) {
		out.Queue = append(out.Queue, queueEntry{
			MembershipID: m.ID, DisplayName: nameOf[m.ID], IsYou: m.ID == me.Id,
		})
	}
	return e.JSON(http.StatusOK, out)
}
