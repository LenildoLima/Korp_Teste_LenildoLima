package routes

import (
	"faturamento-service/handlers"

	"github.com/gin-gonic/gin"
)

func RegistrarRotas(r *gin.Engine) {
	api := r.Group("/api")
	{
		api.GET("/notas", handlers.ListarNotas)
		api.GET("/notas/:id", handlers.BuscarNota)
		api.POST("/notas", handlers.CriarNota)
		api.POST("/notas/:id/itens", handlers.AdicionarItem)
		api.POST("/notas/:id/imprimir", handlers.ImprimirNota)
		api.GET("/dashboard", handlers.Dashboard)
	}
}
