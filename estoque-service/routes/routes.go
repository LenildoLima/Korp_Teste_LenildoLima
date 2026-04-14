package routes

import (
	"estoque-service/handlers"

	"github.com/gin-gonic/gin"
)

func RegistrarRotas(r *gin.Engine) {
	api := r.Group("/api")
	{
		api.GET("/produtos", handlers.ListarProdutos)
		api.GET("/produtos/:id", handlers.BuscarProduto)
		api.POST("/produtos", handlers.CriarProduto)
		api.PUT("/produtos/:id", handlers.AtualizarProduto)
		api.DELETE("/produtos/:id", handlers.DeletarProduto)

		// Rota interna chamada pelo faturamento-service
		api.PATCH("/produtos/:id/deduzir-saldo", handlers.DeduzirSaldo)
	}
}
