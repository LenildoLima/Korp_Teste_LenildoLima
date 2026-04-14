package main

import (
	"fmt"
	"log"
	"os"

	"estoque-service/database"
	"estoque-service/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Carrega as variáveis de ambiente do .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Erro ao carregar .env")
	}

	// Conecta ao banco de dados
	database.Conectar()

	// Inicializa o Gin
	r := gin.Default()

	// Registra as rotas
	routes.RegistrarRotas(r)

	// Sobe o servidor na porta definida no .env
	port := os.Getenv("PORT")
	fmt.Printf("Estoque Service rodando na porta %s\n", port)
	r.Run(":" + port)
}