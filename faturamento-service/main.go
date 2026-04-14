package main

import (
	"fmt"
	"log"
	"os"

	"faturamento-service/database"
	"faturamento-service/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Erro ao carregar .env")
	}

	database.Conectar()

	r := gin.Default()

	routes.RegistrarRotas(r)

	port := os.Getenv("PORT")
	fmt.Printf("Faturamento Service rodando na porta %s\n", port)
	r.Run(":" + port)
}
