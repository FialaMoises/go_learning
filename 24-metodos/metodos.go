package main

import "fmt"

// ============================================================================
// MÉTODOS EM GO
// ============================================================================
// Métodos são funções associadas a um tipo específico (geralmente structs)
// Sintaxe: func (receiver Type) NomeMetodo() { }
//
// RECEIVER:
// - Por valor: func (t Type) - não modifica original
// - Por ponteiro: func (t *Type) - pode modificar original
// ============================================================================

type Pessoa struct {
	Nome  string
	Idade int
}

// Método com receiver por valor
func (p Pessoa) Apresentar() {
	fmt.Printf("Olá, meu nome é %s\n", p.Nome)
}

// Método com receiver por ponteiro
func (p *Pessoa) FazerAniversario() {
	p.Idade++
}

func main() {
	fmt.Println("=== MÉTODOS ===\n")

	pessoa := Pessoa{Nome: "João", Idade: 25}
	pessoa.Apresentar()
	pessoa.FazerAniversario()
	fmt.Printf("Nova idade: %d\n", pessoa.Idade)

	// TODO: Adicionar mais exemplos de métodos
	// - Métodos com retorno
	// - Métodos em tipos customizados (não apenas structs)
	// - Diferença entre receiver valor e ponteiro
}
