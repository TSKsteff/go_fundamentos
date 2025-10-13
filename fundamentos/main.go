package main

import (
	"fmt"
	"go_fundamentos/model"
	"time"
)

func main() {

	// Manipulação de listas
	lista := []int{2, 3, 1, 4}
	fmt.Println("lista :", lista)
	fmt.Println("lista :", len(lista))

	// Make e for para listas

	lista = append(lista, 8)
	fmt.Println("lista :", len(lista))

	listString := []string{"steff", "piard", "ted"}
	listString = append(listString, "carissa")

	listMake := make([]int, 1)
	listMake = append(listMake, 1)
	listMake = append(listMake, 3)

	somaTotal := 0

	for i := 0; i < len(listMake); i++ {
		somaTotal += listMake[i]
	}
	fmt.Println("Media: ", somaTotal/len(listMake))

	listToda := []int{2, 3, 4, 7, 9, 8}
	listMenorQueCinco := make([]int, 0)
	for i := 0; i < len(listToda); i++ {
		if listToda[i] < 5 {
			listMenorQueCinco = append(listMenorQueCinco, listToda[i])
		}
	}
	fmt.Println("lista: ", listMenorQueCinco)

	// map

	m := make(map[string]int)
	m["sp"] = 10000000
	m["cg"] = 9900000
	delete(m, "rj")

	if valor, existe := m["rj"]; existe {
		fmt.Println(valor)
	} else {
		fmt.Println("chave nn existe")
	}

	for chave, value := range m {
		fmt.Println("Cidade: ", chave, "valor: ", value)
	}

	// exercicio

	arr := [2]int{4, 5}
	somaTotal = arr[0] + arr[1]

	slice := []int{2, 8, 3, 4, 12, 43, 6, 2, 1, 5}

	numeroAT5 := 0
	numeroAT10 := 0
	for i := 0; i < len(slice); i++ {
		if i < 5 {
			numeroAT5 += slice[i]
		} else {
			numeroAT10 += slice[i]

		}
	}

	fmt.Println("soma: ", Soma(2, 4))

	endereco := model.Endereco{
		Rua:    "jose domingos",
		Numero: 45,
		Cidade: "itajai",
	}
	fmt.Println(endereco)

	pessoa := model.Pessoa{
		Nome:     "Steff",
		Endereco: endereco,
		DataNasc: time.Date(2002, 10, 31, 0, 0, 0, 0, time.Local),
	}
	fmt.Println(pessoa)
	idade := pessoa.IdadeAtual()
	fmt.Println(idade)

	automove := model.Automovel{
		Ano:    2022,
		Placa:  "xxx",
		Modelo: "yyy",
	}

	moto := model.Moto{
		Automovel:   automove,
		Cilindrados: 225,
	}

	fmt.Println(moto)
	fmt.Println(moto.Placa)

	mercado := model.Mercado{
		Nome:     "atacadao",
		Endereco: endereco,
	}

	var itens []model.Itens
	itens = append(itens, model.Itens{Nome: "espageti", Preco: 21.15, Quantidade: 4})
	itens = append(itens, model.Itens{Nome: "feijao", Preco: 25.15, Quantidade: 1})
	itens = append(itens, model.Itens{Nome: "arroz", Preco: 23.15, Quantidade: 2})

	compra, err := model.NewCompra(mercado, time.Now(), itens)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(compra)

}

func Soma(num int, num1 int) int {
	return num + num1
}

func Operacao(num int, num2 int) (soma int, subtr int, divid int, multi int) {
	soma = num + num2
	subtr = num - num2
	divid = num / num2
	multi = num * num2
	return
}

func init() {
	fmt.Println("Iniciandoo todo")
}
