package models

import "time"

type NotaFiscal struct {
	ID       int        `json:"id"`
	Numero   int        `json:"numero"`
	Status   string     `json:"status"`
	CriadoEm time.Time  `json:"criado_em"`
	Itens    []ItemNota `json:"itens,omitempty"`
}

type ItemNota struct {
	ID         int     `json:"id"`
	NotaID     int     `json:"nota_id"`
	ProdutoID  int     `json:"produto_id"`
	Descricao  string  `json:"descricao"`
	Quantidade float64 `json:"quantidade"`
}
