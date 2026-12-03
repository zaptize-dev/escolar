package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

func ptr(f float64) *float64 { return &f }

func authRule() *string {
	s := `@request.auth.id != "" && @request.auth.collectionName = "users"`
	return &s
}

func init() {
	m.Register(func(app core.App) error {
		// Teachers
		teachers := core.NewBaseCollection("teachers")
		teachers.Fields.Add(&core.TextField{Name: "name", Required: true})
		teachers.Fields.Add(&core.EmailField{Name: "email"})
		teachers.Fields.Add(&core.TextField{Name: "phone"})
		teachers.Fields.Add(&core.SelectField{Name: "status", Required: true, MaxSelect: 1, Values: []string{"active", "inactive"}})
		teachers.ListRule = authRule()
		teachers.ViewRule = authRule()
		teachers.CreateRule = authRule()
		teachers.UpdateRule = authRule()
		teachers.DeleteRule = authRule()
		if err := app.Save(teachers); err != nil {
			return err
		}

		// Classes
		classes := core.NewBaseCollection("classes")
		classes.Fields.Add(&core.TextField{Name: "name", Required: true})
		classes.Fields.Add(&core.SelectField{Name: "level", Required: true, MaxSelect: 1, Values: []string{"1º Ano", "2º Ano", "3º Ano", "4º Ano", "5º Ano"}})
		classes.Fields.Add(&core.RelationField{Name: "teacher", CollectionId: teachers.Id, MaxSelect: 1, Required: false})
		classes.Fields.Add(&core.SelectField{Name: "status", Required: true, MaxSelect: 1, Values: []string{"active", "archived"}})
		classes.ListRule = authRule()
		classes.ViewRule = authRule()
		classes.CreateRule = authRule()
		classes.UpdateRule = authRule()
		classes.DeleteRule = authRule()
		if err := app.Save(classes); err != nil {
			return err
		}

		// Students
		students := core.NewBaseCollection("students")
		students.Fields.Add(&core.TextField{Name: "name", Required: true})
		students.Fields.Add(&core.EmailField{Name: "email"})
		students.Fields.Add(&core.TextField{Name: "phone"})
		students.Fields.Add(&core.DateField{Name: "birth_date"})
		students.Fields.Add(&core.RelationField{Name: "class", CollectionId: classes.Id, MaxSelect: 1, Required: false})
		students.Fields.Add(&core.SelectField{Name: "status", Required: true, MaxSelect: 1, Values: []string{"active", "inactive", "graduated"}})
		students.ListRule = authRule()
		students.ViewRule = authRule()
		students.CreateRule = authRule()
		students.UpdateRule = authRule()
		students.DeleteRule = authRule()
		if err := app.Save(students); err != nil {
			return err
		}

		// Grades
		grades := core.NewBaseCollection("grades")
		grades.Fields.Add(&core.RelationField{Name: "student", CollectionId: students.Id, MaxSelect: 1, Required: true})
		grades.Fields.Add(&core.TextField{Name: "subject", Required: true})
		grades.Fields.Add(&core.NumberField{Name: "value", Required: true, Min: ptr(0.0), Max: ptr(10.0)})
		grades.Fields.Add(&core.TextField{Name: "term", Required: true})
		grades.Fields.Add(&core.DateField{Name: "date", Required: true})
		grades.ListRule = authRule()
		grades.ViewRule = authRule()
		grades.CreateRule = authRule()
		grades.UpdateRule = authRule()
		grades.DeleteRule = authRule()
		if err := app.Save(grades); err != nil {
			return err
		}

		// Configure users collection
		users, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		users.ListRule = authRule()
		users.ViewRule = authRule()
		users.CreateRule = authRule()
		users.UpdateRule = authRule()
		users.DeleteRule = nil
		return app.Save(users)
	}, func(app core.App) error {
		return nil
	})
}
