// Command toiluot chạy PocketBase dạng Go framework: một binary phục vụ cả API
// lẫn web app đã build trong pb_public.
package main

import (
	"log"
	"mime"
	"os"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/plugins/migratecmd"
	"github.com/pocketbase/pocketbase/tools/osutils"

	"github.com/k1enttt/water-buying-rotation-app/backend/internal/api"
	_ "github.com/k1enttt/water-buying-rotation-app/backend/migrations"
)

func main() {
	// Go không biết đuôi .webmanifest nên phục vụ nó dưới dạng text/plain, và
	// trình duyệt có thể từ chối cài PWA vì sai kiểu nội dung.
	if err := mime.AddExtensionType(".webmanifest", "application/manifest+json"); err != nil {
		log.Fatal(err)
	}

	app := pocketbase.New()

	migratecmd.MustRegister(app, app.RootCmd, migratecmd.Config{
		// Chỉ tự sinh file migration khi đang `go run` lúc phát triển.
		Automigrate: osutils.IsProbablyGoRun(),
	})

	api.RegisterHooks(app)
	api.RegisterCron(app)

	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		// Chạy sau khi migration đã áp, nên collection users chắc chắn đã bật OAuth2.
		if err := syncGoogleProvider(se.App); err != nil {
			return err
		}
		api.RegisterRoutes(se)
		// indexFallback = true: mọi đường dẫn không khớp file đều trả index.html
		// để react-router xử lý phía client.
		static := se.Router.GET("/{path...}", apis.Static(os.DirFS("./pb_public"), true))
		static.BindFunc(func(e *core.RequestEvent) error {
			e.Response.Header().Set("Cache-Control", cacheControlFor(e.Request.URL.Path))
			return e.Next()
		})
		return se.Next()
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
