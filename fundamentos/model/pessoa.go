package model

import "time"

type Pessoa struct {
	Nome     string
	Endereco Endereco
	DataNasc time.Time
}

func (p *Pessoa) IdadeAtual() int {
	anoDeNascimento := p.DataNasc.Year()
	return time.Now().Year() - anoDeNascimento
}
