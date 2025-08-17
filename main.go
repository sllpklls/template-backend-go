package main

import (
	"github.com/labstack/echo/v4"
	"github.com/sllpklls/template-backend-go/db"
	"github.com/sllpklls/template-backend-go/handler"
	"github.com/sllpklls/template-backend-go/repository/repo_impl"
	"github.com/sllpklls/template-backend-go/router"
)

func main() {
	sql := &db.Sql{
		Host:     "localhost",
		Port:     5432,
		UserName: "admin",
		Password: "admin123",
		DbName:   "mydb",
	}
	sql.Connect()
	defer sql.Close()
	e := echo.New()
	userHandler := handler.UserHandler{
		UserRepo: repo_impl.NewUserRepo(sql),
	}
	api := router.API{
		Echo:        e,
		UserHandler: userHandler,
	}
	api.SetupRouter()
	e.Logger.Fatal(e.Start(":3000"))
}
