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
	var lista []interface{}
	lista = append(lista, true)
	lista = append(lista, false)
	lista = append(lista, 5)
	lista = append(lista, "true")

	for _, valor := range lista {
		if v, ok := valor.(string); ok {
			fmt.Println(v + " string")
		} else {
			fmt.Println(valor)
		}
	}
}

type ProblemaDeNetwork struct {
	rede     bool
	hardware bool
}

func (p ProblemaDeNetwork) Error() string {
	if p.rede {
		return "Problema de rede"
	} else if p.hardware {
		return "Problema de hardware"

	} else {
		return "outro probelma"
	}
}

func ExibirError(err error) {
	fmt.Println(err.Error())
}
