package main

import "fmt"

// ============================================================================
// DEFER EM GO
// ============================================================================
// defer adia a execução de uma função até o final da função atual
// Útil para limpeza de recursos (fechar arquivos, conexões, etc)
//
// CARACTERÍSTICAS:
// - Executado mesmo se houver panic
// - Ordem LIFO (Last In First Out) - último defer é executado primeiro
// - Argumentos são avaliados imediatamente, execução é adiada
// ============================================================================

func main() {
	fmt.Println("=== DEFER ===\n")

	// TODO: Adicionar exemplos de defer
	// - Defer básico
	// - Múltiplos defers (ordem de execução)
	// - Defer com argumentos
	// - Defer para fechar recursos
}
