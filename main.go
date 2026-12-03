package main

import (
	"embed"
	"io/fs"
	"log"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"

	_ "escolar/migrations"
)

//go:embed all:pb_public
var publicFS embed.FS

func main() {
	app := pocketbase.New()

	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		totalSuperusers, err := app.CountRecords(core.CollectionNameSuperusers)
		if err == nil && totalSuperusers == 0 {
			log.Println("[SETUP INICIAL] Nenhum superadmin encontrado. Use /_/ para criar o primeiro.")
		}
		subFS, err := fs.Sub(publicFS, "pb_public")
		if err != nil {
			return err
		}
		se.Router.GET("/{path...}", apis.Static(subFS, false))
		return se.Next()
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
