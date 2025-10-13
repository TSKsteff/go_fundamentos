package model

import (
	"errors"
	"time"
)

type Itens struct {
	Nome       string
	Preco      float64
	Quantidade uint
	Valor      float64
}
type Mercado struct {
	Nome     string
	Endereco Endereco
}

type Compra struct {
	Mercado     Mercado
	Data        time.Time
	Itens       []Itens
	TotalCompra float64
}

func (i *Itens) TotalValor() float64 {
	return i.Preco * float64(i.Quantidade)
}

func (c *Compra) TotalCompras() float64 {
	total := 0.0
	for _, iten := range c.Itens {
		iten.TotalValor()
		total += iten.Valor
	}
	return total
}

func NewCompra(mercado Mercado, data time.Time, itens []Itens) (*Compra, error) {

	if mercado.Nome == "" {
		return nil, errors.New("mercado inválido: nome vazio")
	}
	if len(itens) == 0 {
		return nil, errors.New("itens inválidos: lista vazia")
	}

	for _, iten := range itens {
		iten.Valor = iten.TotalValor()
	}

	compra := &Compra{
		Mercado: mercado,
		Data:    time.Now(),
		Itens:   itens,
	}

	compra.TotalCompra = compra.TotalCompras()
	return compra, nil

}
