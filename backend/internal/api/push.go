package api

import (
	"encoding/json"
	"net/http"
	"os"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/pocketbase/pocketbase/core"
)

// Web Push (§11.2 kênh 1). Đây chỉ là cách đánh thức người dùng khi họ đang ở
// ngoài app — nội dung thật đã nằm trong hộp thư rồi, nên push hỏng ở bất kỳ
// khâu nào cũng không được làm hỏng thao tác đang chạy.

type pushSubscription struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

func vapidKeys() (public, private string, ok bool) {
	public = os.Getenv("VAPID_PUBLIC_KEY")
	private = os.Getenv("VAPID_PRIVATE_KEY")
	return public, private, public != "" && private != ""
}

// pushPublicKey trả khoá công khai cho client dùng khi đăng ký.
func pushPublicKey(e *core.RequestEvent) error {
	public, _, ok := vapidKeys()
	if !ok {
		return e.JSON(http.StatusOK, map[string]any{"enabled": false})
	}
	return e.JSON(http.StatusOK, map[string]any{"enabled": true, "publicKey": public})
}

// subscribePush lưu đăng ký của một thiết bị vào users.push_subscriptions.
// Một tài khoản có thể có nhiều thiết bị nên đây là mảng chứ không phải một giá trị.
func subscribePush(e *core.RequestEvent) error {
	var sub pushSubscription
	if err := e.BindBody(&sub); err != nil || sub.Endpoint == "" {
		return e.BadRequestError("Đăng ký nhận thông báo không hợp lệ", nil)
	}

	user, err := e.App.FindRecordById("users", e.Auth.Id)
	if err != nil {
		return err
	}
	subs := loadSubscriptions(user)
	for _, s := range subs {
		if s.Endpoint == sub.Endpoint {
			return e.JSON(http.StatusOK, map[string]any{"ok": true}) // đã có rồi
		}
	}
	user.Set("push_subscriptions", append(subs, sub))
	if err := e.App.Save(user); err != nil {
		return err
	}
	return e.JSON(http.StatusOK, map[string]any{"ok": true})
}

// unsubscribePush gỡ một thiết bị khỏi danh sách.
func unsubscribePush(e *core.RequestEvent) error {
	var sub pushSubscription
	if err := e.BindBody(&sub); err != nil {
		return e.BadRequestError("Dữ liệu không đọc được", nil)
	}
	user, err := e.App.FindRecordById("users", e.Auth.Id)
	if err != nil {
		return err
	}
	user.Set("push_subscriptions", withoutEndpoint(loadSubscriptions(user), sub.Endpoint))
	if err := e.App.Save(user); err != nil {
		return err
	}
	return e.JSON(http.StatusOK, map[string]any{"ok": true})
}

func loadSubscriptions(user *core.Record) []pushSubscription {
	var subs []pushSubscription
	if err := user.UnmarshalJSONField("push_subscriptions", &subs); err != nil {
		return nil
	}
	return subs
}

func withoutEndpoint(subs []pushSubscription, endpoint string) []pushSubscription {
	out := make([]pushSubscription, 0, len(subs))
	for _, s := range subs {
		if s.Endpoint != endpoint {
			out = append(out, s)
		}
	}
	return out
}

// pushToUser đẩy thông báo tới mọi thiết bị của một tài khoản.
//
// Cố tình KHÔNG trả lỗi: push chỉ là lớp đánh thức, nội dung đã nằm an toàn
// trong hộp thư. Đẩy hỏng thì ghi log, không được làm hỏng cú huých.
func pushToUser(app core.App, user *core.Record, notification *core.Record) {
	public, private, ok := vapidKeys()
	if !ok {
		return
	}
	subs := loadSubscriptions(user)
	if len(subs) == 0 {
		return
	}

	payload, err := json.Marshal(map[string]any{
		"title": notification.GetString("title"),
		"body":  notification.GetString("body"),
		"room":  notification.GetString("room"),
	})
	if err != nil {
		return
	}

	var stale []string
	for _, s := range subs {
		res, err := webpush.SendNotification(payload, &webpush.Subscription{
			Endpoint: s.Endpoint,
			Keys:     webpush.Keys{P256dh: s.Keys.P256dh, Auth: s.Keys.Auth},
		}, &webpush.Options{
			Subscriber:      "mailto:noreply@toiluot.app",
			VAPIDPublicKey:  public,
			VAPIDPrivateKey: private,
			TTL:             86400,
		})
		if err != nil {
			app.Logger().Warn("đẩy thông báo hỏng", "err", err)
			continue
		}
		// 404/410 = trình duyệt đã hủy đăng ký này. Giữ lại chỉ tổ đẩy hỏng mãi.
		if res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone {
			stale = append(stale, s.Endpoint)
		}
		res.Body.Close()
	}

	if len(stale) > 0 {
		remaining := subs
		for _, endpoint := range stale {
			remaining = withoutEndpoint(remaining, endpoint)
		}
		user.Set("push_subscriptions", remaining)
		if err := app.Save(user); err != nil {
			app.Logger().Warn("dọn đăng ký push hỏng", "err", err)
		}
	}
}

// deliverDueNotifications đẩy những thông báo đã bị hoãn qua giờ yên lặng và
// nay đã tới hạn. Chạy theo cron.
func deliverDueNotifications(app core.App) error {
	due, err := app.FindRecordsByFilter("notifications",
		"deliver_after != '' && deliver_after <= @now", "created", 200, 0)
	if err != nil {
		return err
	}
	for _, n := range due {
		recipient, err := app.FindRecordById("memberships", n.GetString("recipient"))
		if err != nil {
			continue
		}
		if uid := recipient.GetString("user"); uid != "" {
			if user, err := app.FindRecordById("users", uid); err == nil {
				pushToUser(app, user, n)
			}
		}
		n.Set("deliver_after", nil)
		if err := app.Save(n); err != nil {
			app.Logger().Warn("dọn cờ hoãn thông báo hỏng", "err", err)
		}
	}
	return nil
}
