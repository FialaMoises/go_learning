package main

import "fmt"

// ============================================================================
// INTERFACES COMO TIPO GENÉRICO (interface{} e any)
// ============================================================================
// interface{} (ou any) é a interface vazia - aceita qualquer tipo
// Similar a Object em Java ou void* em C
//
// QUANDO USAR:
// - Quando precisa trabalhar com tipos desconhecidos
// - APIs que aceitam múltiplos tipos
// - Estruturas de dados genéricas
//
// CUIDADO:
// - Perde type safety
// - Precisa fazer type assertion para usar o valor
// ============================================================================

func main() {
	fmt.Println("=== INTERFACE{} / ANY ===\n")

	// interface{} aceita qualquer tipo
	var valor interface{}

	valor = 42
	fmt.Printf("Int: %v (tipo: %T)\n", valor, valor)

	valor = "Hello"
	fmt.Printf("String: %v (tipo: %T)\n", valor, valor)

	valor = true
	fmt.Printf("Bool: %v (tipo: %T)\n", valor, valor)

	// TODO: Adicionar mais exemplos
	// - Type assertion
	// - Type switch
	// - Slice de interface{}
	// - any (alias do Go 1.18+)
}
