package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"faturamento-service/database"
	"faturamento-service/models"

	"github.com/gin-gonic/gin"
)

// Lista todas as notas fiscais
func ListarNotas(c *gin.Context) {
	rows, err := database.DB.Query(
		"SELECT id, numero, status, criado_em FROM notas_fiscais ORDER BY numero",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao buscar notas"})
		return
	}
	defer rows.Close()

	var notas []models.NotaFiscal
	for rows.Next() {
		var n models.NotaFiscal
		rows.Scan(&n.ID, &n.Numero, &n.Status, &n.CriadoEm)
		notas = append(notas, n)
	}

	c.JSON(http.StatusOK, notas)
}

// Busca uma nota fiscal por ID com seus itens
func BuscarNota(c *gin.Context) {
	id := c.Param("id")
	var n models.NotaFiscal

	err := database.DB.QueryRow(
		"SELECT id, numero, status, criado_em FROM notas_fiscais WHERE id = $1", id,
	).Scan(&n.ID, &n.Numero, &n.Status, &n.CriadoEm)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Nota não encontrada"})
		return
	}

	// Busca os itens da nota
	rows, err := database.DB.Query(
		"SELECT id, nota_id, produto_id, descricao, quantidade FROM itens_nota WHERE nota_id = $1", id,
	)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var item models.ItemNota
			rows.Scan(&item.ID, &item.NotaID, &item.ProdutoID, &item.Descricao, &item.Quantidade)
			n.Itens = append(n.Itens, item)
		}
	}

	c.JSON(http.StatusOK, n)
}

// Cria uma nova nota fiscal
func CriarNota(c *gin.Context) {
	var n models.NotaFiscal

	if err := c.ShouldBindJSON(&n); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Dados inválidos"})
		return
	}

	// Busca o próximo número sequencial
	var ultimoNumero int
	database.DB.QueryRow("SELECT COALESCE(MAX(numero), 0) FROM notas_fiscais").Scan(&ultimoNumero)
	n.Numero = ultimoNumero + 1
	n.Status = "Aberta"

	err := database.DB.QueryRow(
		"INSERT INTO notas_fiscais (numero, status) VALUES ($1, $2) RETURNING id, criado_em",
		n.Numero, n.Status,
	).Scan(&n.ID, &n.CriadoEm)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao criar nota"})
		return
	}

	c.JSON(http.StatusCreated, n)
}

// Adiciona um item na nota fiscal
func AdicionarItem(c *gin.Context) {
	notaID := c.Param("id")
	var item models.ItemNota

	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Dados inválidos"})
		return
	}

	// Verifica se a nota existe e está aberta
	var status string
	err := database.DB.QueryRow(
		"SELECT status FROM notas_fiscais WHERE id = $1", notaID,
	).Scan(&status)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Nota não encontrada"})
		return
	}

	if status != "Aberta" {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Nota já está fechada"})
		return
	}

	// Insere o item
	err = database.DB.QueryRow(
		"INSERT INTO itens_nota (nota_id, produto_id, descricao, quantidade) VALUES ($1, $2, $3, $4) RETURNING id",
		notaID, item.ProdutoID, item.Descricao, item.Quantidade,
	).Scan(&item.ID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao adicionar item"})
		return
	}

	item.NotaID = item.ID
	c.JSON(http.StatusCreated, item)
}

// Imprime a nota fiscal - fecha a nota e deduz saldo dos produtos
func ImprimirNota(c *gin.Context) {
	id := c.Param("id")

	// Verifica se a nota está aberta
	var status string
	err := database.DB.QueryRow(
		"SELECT status FROM notas_fiscais WHERE id = $1", id,
	).Scan(&status)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Nota não encontrada"})
		return
	}

	if status != "Aberta" {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Nota já foi impressa"})
		return
	}

	// Busca os itens da nota
	rows, err := database.DB.Query(
		"SELECT produto_id, quantidade FROM itens_nota WHERE nota_id = $1", id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao buscar itens"})
		return
	}
	defer rows.Close()

	// Deduz saldo de cada produto chamando o estoque-service
	estoqueURL := os.Getenv("ESTOQUE_SERVICE_URL")
	var errosDedução []string

	for rows.Next() {
		var produtoID int
		var quantidade float64
		rows.Scan(&produtoID, &quantidade)

		// Monta o body da requisição
		body, _ := json.Marshal(map[string]float64{"quantidade": quantidade})

		// Chama o estoque-service
		url := fmt.Sprintf("%s/api/produtos/%d/deduzir-saldo", estoqueURL, produtoID)
		req, _ := http.NewRequest("PATCH", url, bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		client := &http.Client{}
		resp, err := client.Do(req)

		if err != nil || resp.StatusCode != http.StatusOK {
			errosDedução = append(errosDedução, fmt.Sprintf("Erro ao deduzir produto %d", produtoID))
		}
	}

	if len(errosDedução) > 0 {
		c.JSON(http.StatusInternalServerError, gin.H{
			"erro":     "Erro ao deduzir saldo de alguns produtos",
			"detalhes": errosDedução,
		})
		return
	}

	// Fecha a nota
	_, err = database.DB.Exec(
		"UPDATE notas_fiscais SET status = 'Fechada' WHERE id = $1", id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao fechar nota"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Nota impressa e fechada com sucesso!"})
}

// Dashboard - dados para IA
func Dashboard(c *gin.Context) {
	// Total de notas fechadas
	var totalNotas int
	database.DB.QueryRow(
		"SELECT COUNT(*) FROM notas_fiscais WHERE status = 'Fechada'",
	).Scan(&totalNotas)

	// Produto mais vendido
	var produtoMaisVendido string
	var qtdMais float64
	database.DB.QueryRow(`
		SELECT descricao, SUM(quantidade) as total
		FROM itens_nota
		JOIN notas_fiscais ON itens_nota.nota_id = notas_fiscais.id
		WHERE notas_fiscais.status = 'Fechada'
		GROUP BY descricao
		ORDER BY total DESC
		LIMIT 1
	`).Scan(&produtoMaisVendido, &qtdMais)

	// Produto menos vendido
	var produtoMenosVendido string
	var qtdMenos float64
	database.DB.QueryRow(`
		SELECT descricao, SUM(quantidade) as total
		FROM itens_nota
		JOIN notas_fiscais ON itens_nota.nota_id = notas_fiscais.id
		WHERE notas_fiscais.status = 'Fechada'
		GROUP BY descricao
		ORDER BY total ASC
		LIMIT 1
	`).Scan(&produtoMenosVendido, &qtdMenos)

	// Chama a Groq pra gerar sugestão
	sugestao := gerarSugestaoIA(produtoMaisVendido, produtoMenosVendido, qtdMais, qtdMenos)

	c.JSON(http.StatusOK, gin.H{
		"total_notas":           totalNotas,
		"produto_mais_vendido":  produtoMaisVendido,
		"produto_menos_vendido": produtoMenosVendido,
		"sugestao_ia":           sugestao,
	})
}

// Chama a API da Groq
func gerarSugestaoIA(maiVendido, menosVendido string, qtdMais, qtdMenos float64) string {
	groqKey := os.Getenv("GROQ_API_KEY")
	if groqKey == "" {
		return "Chave da Groq não configurada"
	}

	prompt := fmt.Sprintf(
		"Analise esses dados de vendas e dê uma sugestão objetiva em 2 linhas: produto mais vendido: %s (%.0f unidades), produto menos vendido: %s (%.0f unidades).",
		maiVendido, qtdMais, menosVendido, qtdMenos,
	)

	body, _ := json.Marshal(map[string]interface{}{
		"model": "llama-3.3-70b-versatile",
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"max_tokens": 150,
	})

	req, _ := http.NewRequest("POST", "https://api.groq.com/openai/v1/chat/completions", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+groqKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "Erro ao conectar com a IA"
	}
	defer resp.Body.Close()

	var resultado map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&resultado)

	choices, ok := resultado["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		return "Sem sugestão disponível"
	}

	choice := choices[0].(map[string]interface{})
	message := choice["message"].(map[string]interface{})
	return message["content"].(string)
}
