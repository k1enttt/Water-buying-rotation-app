// Command toiluot chạy PocketBase dạng Go framework: một binary phục vụ cả API
// lẫn web app đã build trong pb_public.
package main

import (
	"log"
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
	app := pocketbase.New()

	migratecmd.MustRegister(app, app.RootCmd, migratecmd.Config{
		// Chỉ tự sinh file migration khi đang `go run` lúc phát triển.
		Automigrate: osutils.IsProbablyGoRun(),
	})

	api.RegisterHooks(app)

	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		// Chạy sau khi migration đã áp, nên collection users chắc chắn đã bật OAuth2.
		if err := syncGoogleProvider(se.App); err != nil {
			return err
		}
		api.RegisterRoutes(se)
		// indexFallback = true: mọi đường dẫn không khớp file đều trả index.html
		// để react-router xử lý phía client.
		se.Router.GET("/{path...}", apis.Static(os.DirFS("./pb_public"), true))
		return se.Next()
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
