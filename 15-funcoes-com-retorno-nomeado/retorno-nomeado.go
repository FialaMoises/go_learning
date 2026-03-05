package main

import "fmt"

// ============================================================================
// FUNÇÕES COM RETORNO NOMEADO EM GO
// ============================================================================
// Go permite nomear os valores de retorno na assinatura da função
// Isso cria variáveis automáticas e permite return "vazio"
//
// VANTAGENS:
// - Documentação (nomes explicam o significado)
// - Código mais limpo em funções complexas
// - Facilita defer (pode modificar retorno)
//
// DESVANTAGENS:
// - Pode confundir iniciantes
// - "Naked return" reduz legibilidade
// ============================================================================

func main() {
	fmt.Println("=== RETORNO NOMEADO ===\n")

	// ========================================================================
	// 1. COMPARAÇÃO: NORMAL vs NOMEADO
	// ========================================================================
	fmt.Println("--- 1. NORMAL vs NOMEADO ---")

	// Função sem retorno nomeado (normal)
	resultado1 := dividirNormal(10, 2)
	fmt.Printf("Divisão normal: %.2f\n", resultado1)

	// Função com retorno nomeado
	resultado2, erro := dividirNomeado(10, 2)
	if erro != "" {
		fmt.Println("Erro:", erro)
	} else {
		fmt.Printf("Divisão nomeada: %.2f\n", resultado2)
	}

	fmt.Println()

	// ========================================================================
	// 2. RETORNO NOMEADO COM "NAKED RETURN"
	// ========================================================================
	fmt.Println("--- 2. NAKED RETURN ---")

	a, b := trocarValores(10, 20)
	fmt.Printf("Trocou: 10, 20 → %d, %d\n", a, b)

	fmt.Println()

	// ========================================================================
	// 3. MÚLTIPLOS RETORNOS NOMEADOS
	// ========================================================================
	fmt.Println("--- 3. MÚLTIPLOS RETORNOS ---")

	min, max, media := estatisticas([]int{5, 2, 8, 1, 9, 3})
	fmt.Printf("Min: %d, Max: %d, Média: %.2f\n", min, max, media)

	fmt.Println()

	// ========================================================================
	// 4. DEFER E RETORNO NOMEADO
	// ========================================================================
	fmt.Println("--- 4. DEFER COM RETORNO NOMEADO ---")

	// Defer pode modificar retorno nomeado!
	val := funcaoComDefer(5)
	fmt.Printf("Resultado modificado por defer: %d\n", val)

	fmt.Println()

	// ========================================================================
	// 5. BOAS PRÁTICAS
	// ========================================================================
	fmt.Println("--- 5. BOAS PRÁTICAS ---")

	// ✅ BOM: Retorno nomeado com documentação
	nome, idade := obterUsuario()
	fmt.Printf("Usuário: %s, %d anos\n", nome, idade)

	// ❌ EVITE: naked return em funções longas
	resultado := funcaoLonga()
	fmt.Printf("Resultado: %d\n", resultado)

	fmt.Println()
}

// ============================================================================
// EXEMPLOS DE FUNÇÕES
// ============================================================================

// Divisão normal (sem retorno nomeado)
func dividirNormal(a, b float64) float64 {
	return a / b
}

// Divisão com retorno nomeado
func dividirNomeado(a, b float64) (resultado float64, erro string) {
	if b == 0 {
		erro = "divisão por zero"
		return // naked return (retorna valores zero/atuais)
	}
	resultado = a / b
	return // naked return
}

// Trocar valores (naked return)
func trocarValores(x, y int) (a, b int) {
	a = y
	b = x
	return // retorna a e b
}

// Estatísticas de slice
func estatisticas(numeros []int) (minimo, maximo int, media float64) {
	if len(numeros) == 0 {
		return // retorna zeros
	}

	minimo = numeros[0]
	maximo = numeros[0]
	soma := 0

	for _, n := range numeros {
		soma += n
		if n < minimo {
			minimo = n
		}
		if n > maximo {
			maximo = n
		}
	}

	media = float64(soma) / float64(len(numeros))
	return
}

// Defer pode modificar retorno nomeado
func funcaoComDefer(x int) (resultado int) {
	defer func() {
		resultado *= 2 // modifica o retorno!
	}()

	resultado = x + 5
	return // retorna 10, mas defer modifica para 20
}

// Função que retorna dados de usuário
func obterUsuario() (nome string, idade int) {
	nome = "João"
	idade = 25
	return
}

// ❌ EVITE: naked return em função longa (dificulta leitura)
func funcaoLonga() (resultado int) {
	// muitas linhas...
	resultado = 42
	// mais linhas...
	return // não fica claro o que está retornando
}

// ============================================================================
// RESUMO
// ============================================================================
//
// SINTAXE:
//   func nome() (var1 tipo1, var2 tipo2) {
//       // var1 e var2 já existem (valor zero)
//       var1 = ...
//       var2 = ...
//       return // "naked return" - retorna var1 e var2
//   }
//
// QUANDO USAR:
//   ✅ Funções com múltiplos retornos relacionados
//   ✅ Quando nomes documentam significado
//   ✅ Com defer que modifica retorno
//   ✅ Funções curtas e simples
//
// QUANDO EVITAR:
//   ❌ Funções longas e complexas
//   ❌ Quando naked return reduz legibilidade
//   ❌ Quando nomes não agregam valor
//
// ============================================================================
