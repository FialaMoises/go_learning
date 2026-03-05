package main

import "fmt"

// ============================================================================
// PANIC E RECOVER EM GO
// ============================================================================
// panic: Para a execução normal e inicia o unwinding da stack
// recover: Recupera de um panic e retoma a execução normal
//
// QUANDO USAR:
// - panic: Erros irrecuperáveis (similar a throw em outras linguagens)
// - recover: Capturar panics (similar a catch)
//
// BOA PRÁTICA:
// - Prefira retornar errors ao invés de panic
// - Use panic apenas para erros verdadeiramente excepcionais
// ============================================================================

func main() {
	fmt.Println("=== PANIC E RECOVER ===\n")

	// TODO: Adicionar exemplos de panic e recover
	// - Panic básico
	// - Recover com defer
	// - Quando usar panic vs error
}
