package main

import "fmt"

// ============================================================================
// INTERFACES EM GO
// ============================================================================
// Interface define um conjunto de métodos que um tipo deve implementar
// Go usa "duck typing" - se anda como pato e faz quack, é um pato!
//
// CARACTERÍSTICAS:
// - Implementação implícita (não precisa declarar)
// - Tipos implementam interfaces automaticamente
// - Permite polimorfismo
// ============================================================================

type Animal interface {
	FazerSom() string
}

type Cachorro struct {
	Nome string
}

func (c Cachorro) FazerSom() string {
	return "Au au!"
}

type Gato struct {
	Nome string
}

func (g Gato) FazerSom() string {
	return "Miau!"
}

func EmitirSom(a Animal) {
	fmt.Println(a.FazerSom())
}

func main() {
	fmt.Println("=== INTERFACES ===\n")

	cachorro := Cachorro{Nome: "Rex"}
	gato := Gato{Nome: "Mimi"}

	EmitirSom(cachorro)
	EmitirSom(gato)

	// TODO: Adicionar mais exemplos
	// - Interface vazia (interface{})
	// - Type assertion
	// - Type switch
	// - Composição de interfaces
}
