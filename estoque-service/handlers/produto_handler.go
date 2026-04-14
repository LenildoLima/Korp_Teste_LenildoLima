package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"estoque-service/database"
	"estoque-service/models"

	"github.com/gin-gonic/gin"
)

// Lista todos os produtos
func ListarProdutos(c *gin.Context) {
	rows, err := database.DB.Query("SELECT id, codigo, descricao, saldo FROM produtos")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao buscar produtos"})
		return
	}
	defer rows.Close()

	var produtos []models.Produto
	for rows.Next() {
		var p models.Produto
		rows.Scan(&p.ID, &p.Codigo, &p.Descricao, &p.Saldo)
		produtos = append(produtos, p)
	}

	c.JSON(http.StatusOK, produtos)
}

// Busca um produto por ID
func BuscarProduto(c *gin.Context) {
	id := c.Param("id")
	var p models.Produto

	err := database.DB.QueryRow(
		"SELECT id, codigo, descricao, saldo FROM produtos WHERE id = $1", id,
	).Scan(&p.ID, &p.Codigo, &p.Descricao, &p.Saldo)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Produto não encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao buscar produto"})
		return
	}

	c.JSON(http.StatusOK, p)
}

// Cria um novo produto
func CriarProduto(c *gin.Context) {
	var p models.Produto
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Dados inválidos"})
		return
	}

	err := database.DB.QueryRow(
		"INSERT INTO produtos (codigo, descricao, saldo) VALUES ($1, $2, $3) RETURNING id",
		p.Codigo, p.Descricao, p.Saldo,
	).Scan(&p.ID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao criar produto"})
		return
	}

	c.JSON(http.StatusCreated, p)
}

// Atualiza um produto
func AtualizarProduto(c *gin.Context) {
	id := c.Param("id")
	var p models.Produto

	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Dados inválidos"})
		return
	}

	_, err := database.DB.Exec(
		"UPDATE produtos SET codigo=$1, descricao=$2, saldo=$3 WHERE id=$4",
		p.Codigo, p.Descricao, p.Saldo, id,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao atualizar produto"})
		return
	}

	p.ID, _ = strconv.Atoi(id)
	c.JSON(http.StatusOK, p)
}

// Deleta um produto
func DeletarProduto(c *gin.Context) {
	id := c.Param("id")

	_, err := database.DB.Exec("DELETE FROM produtos WHERE id = $1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao deletar produto"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Produto deletado com sucesso"})
}

// Deduz saldo do produto (chamado pelo faturamento)
func DeduzirSaldo(c *gin.Context) {
	id := c.Param("id")

	var body struct {
		Quantidade float64 `json:"quantidade"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Dados inválidos"})
		return
	}

	// Verifica saldo atual
	var saldoAtual float64
	err := database.DB.QueryRow(
		"SELECT saldo FROM produtos WHERE id = $1", id,
	).Scan(&saldoAtual)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Produto não encontrado"})
		return
	}

	if body.Quantidade > saldoAtual {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Saldo insuficiente"})
		return
	}

	_, err = database.DB.Exec(
		"UPDATE produtos SET saldo = saldo - $1 WHERE id = $2",
		body.Quantidade, id,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao deduzir saldo"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Saldo deduzido com sucesso"})
}
