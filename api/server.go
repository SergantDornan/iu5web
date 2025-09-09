package api

import (
	"electrolysis/api/handler"
    "electrolysis/api/repository"

	"github.com/gin-gonic/gin"
)

func StartServer() {
	repo, err := repository.NewRepository()
if err != nil {
		panic(err) // или log.Fatal(err), если хочешь завершить программу
	}
	handler := handler.NewHandler(repo)

	r := gin.Default()

	r.LoadHTMLGlob("./templates/*")
	r.Static("/styles", "./styles")

	r.GET("/EL", handler.GetElectrCards)
	r.GET("/electrCard/:id", handler.GetElectrCard)
	r.GET("/order/:id", handler.GetOrder)

	r.Run()
}
