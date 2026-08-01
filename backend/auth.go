package main

import (
	"os"

	"github.com/pocketbase/pocketbase/core"
)

// syncGoogleProvider nạp client id/secret của Google từ biến môi trường vào
// collection users mỗi lần khởi động.
//
// Không đặt trong migration vì hai lẽ: OAuth2ProviderConfig.Validate() bắt buộc
// hai giá trị này khác rỗng nên migration không chạy nổi khi chưa có chúng, và
// secret thì không được vào git. Nạp lúc khởi động còn cho phép xoay secret chỉ
// bằng cách đổi env rồi khởi động lại, không cần migration mới.
func syncGoogleProvider(app core.App) error {
	clientID, secret := os.Getenv("GOOGLE_CLIENT_ID"), os.Getenv("GOOGLE_CLIENT_SECRET")
	if clientID == "" || secret == "" {
		// Đăng nhập là cửa duy nhất vào app nên thiếu credentials là hỏng hoàn
		// toàn, không phải chuyện nhỏ — nói to ra trong log.
		app.Logger().Warn("Thiếu GOOGLE_CLIENT_ID hoặc GOOGLE_CLIENT_SECRET — chưa ai đăng nhập được")
		return nil
	}

	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return err
	}

	if cur, ok := users.OAuth2.GetProviderConfig("google"); ok &&
		cur.ClientId == clientID && cur.ClientSecret == secret {
		return nil // không đổi thì khỏi ghi
	}

	next := make([]core.OAuth2ProviderConfig, 0, len(users.OAuth2.Providers)+1)
	for _, p := range users.OAuth2.Providers {
		if p.Name != "google" {
			next = append(next, p)
		}
	}
	users.OAuth2.Providers = append(next, core.OAuth2ProviderConfig{
		Name:         "google",
		ClientId:     clientID,
		ClientSecret: secret,
	})

	return app.Save(users)
}
