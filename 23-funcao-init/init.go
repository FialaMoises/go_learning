package main

import "fmt"

// ============================================================================
// FUNÇÃO INIT EM GO
// ============================================================================
// init() é uma função especial que é executada automaticamente
// antes da função main()
//
// CARACTERÍSTICAS:
// - Não recebe parâmetros
// - Não retorna valores
// - Pode haver múltiplas funções init() no mesmo pacote
// - Executadas na ordem em que aparecem
// - Útil para inicialização de variáveis globais
// ============================================================================

func init() {
	fmt.Println("init() foi executado!")
}

func main() {
	fmt.Println("=== FUNÇÃO INIT ===\n")
	fmt.Println("main() foi executado!")

	// TODO: Adicionar mais exemplos de init
	// - Múltiplas funções init
	// - Init em diferentes arquivos
	// - Ordem de execução
}
