package main

import (
	"fmt"
	"math"
)

type geometria interface {
	area() float64
}

type retangulo struct {
	largura, altura float64
}

type circulo struct {
	radius float64
}

func (r retangulo) area() float64 {
	return r.altura * r.largura
}

func (c circulo) area() float64 {
	return math.Pi * c.radius * c.radius
}

func ExibirAreaRetangulo(retangulo retangulo) {
	fmt.Println(retangulo.area())
}

func ExibirAreaCirculo(circulo circulo) {
	fmt.Println(circulo.area())

}
func main() {
	fmt.Println("Inicializando")

	retangulo := retangulo{
		largura: 1,
		altura:  2,
	}
	circulo := circulo{
		radius: 3,
	}

	ExibirAreaCirculo(circulo)
	ExibirAreaRetangulo(retangulo)
}
