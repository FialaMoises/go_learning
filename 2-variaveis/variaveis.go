package main

import "fmt"

func main() {
	// Variável local: só pode ser acessada dentro da função main
	var variavelLocal string = "Esta é uma variável local"
	variavel2 := "Esta é outra variável local 2"
	println(variavelLocal)
	println(variavel2)

	var (
		variavel3 string = "Esta é uma variável local 3"
		variavel4 string = "Esta é outra variável local 4"
	)
	println(variavel3, variavel4)

	variavel5, variavel6 := "Esta é uma variável local 5", "Esta é outra variável local 6"
	println(variavel5, variavel6)

	// Variável global: pode ser acessada por qualquer função dentro do mesmo pacote
	println(variavelGlobal)

	const constatne1 string = "constante 1 teste"
	fmt.Println(constatne1)

	// nao da para trocar o valor de uma constante, ela é imutável, ou de uma variavel global, pois ela é declarada fora de qualquer função, e pode ser acessada por qualquer
	// função dentro do mesmo pacote.

	variavel5, variavel6 = variavel6, variavel5
	fmt.Println(variavel5, variavel6)
	// mas de variaveis podemos trocar o valor, pois elas são mutáveis, ou seja, podemos atribuir um novo valor a elas. No exemplo acima, estamos trocando os valores das
	// variáveis variavel5 e variavel6.
}

var variavelGlobal string = "Esta é uma variável global"
