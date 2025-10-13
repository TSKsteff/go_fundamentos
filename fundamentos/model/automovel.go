package model

type Automovel struct {
	Ano    int
	Placa  string
	Modelo string
}

type Moto struct {
	Automovel
	Cilindrados int
}

type Carro struct {
	Automovel
	QuantidadeDePorts int
	Potencia          int
}
