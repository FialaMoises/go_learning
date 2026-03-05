package main

import "fmt"

// ============================================================================
// FUNÇÕES VARIÁDICAS EM GO
// ============================================================================
// Funções variádicas aceitam número variável de argumentos
// Sintaxe: func nome(params ...tipo)
//
// CARACTERÍSTICAS:
// - Parâmetro variádico deve ser o ÚLTIMO
// - Dentro da função, é um slice
// - Use ... para "desempacotar" slice ao chamar
// ============================================================================

func main() {
	fmt.Println("=== FUNÇÕES VARIÁDICAS ===\n")

	// ========================================================================
	// 1. FUNÇÃO VARIÁDICA BÁSICA
	// ========================================================================
	fmt.Println("--- 1. BÁSICO ---")

	soma(1, 2, 3)
	soma(10, 20)
	soma(5, 10, 15, 20, 25)
	soma() // zero argumentos

	fmt.Println()

	// ========================================================================
	// 2. PASSANDO SLICE
	// ========================================================================
	fmt.Println("--- 2. PASSANDO SLICE ---")

	numeros := []int{1, 2, 3, 4, 5}
	soma(numeros...) // ... "desempacota" o slice

	fmt.Println()

	// ========================================================================
	// 3. MÚLTIPLOS PARÂMETROS
	// ========================================================================
	fmt.Println("--- 3. PARÂMETRO FIXO + VARIÁDICO ---")

	saudacao("Olá", "João", "Maria", "Pedro")
	saudacao("Oi")

	fmt.Println()

	// ========================================================================
	// 4. EXEMPLOS PRÁTICOS
	// ========================================================================
	fmt.Println("--- 4. EXEMPLOS PRÁTICOS ---")

	max := maximo(5, 2, 9, 1, 7)
	fmt.Printf("Máximo: %d\n", max)

	media := calcularMedia(8.5, 7.0, 9.0, 6.5)
	fmt.Printf("Média: %.2f\n", media)

	fmt.Println()

	// ========================================================================
	// 5. FUNÇÕES BUILT-IN VARIÁDICAS
	// ========================================================================
	fmt.Println("--- 5. FUNÇÕES BUILT-IN ---")

	// fmt.Println é variádica
	fmt.Println("a", "b", "c", 1, 2, 3)

	// append é variádica
	s := []int{1, 2}
	s = append(s, 3, 4, 5)
	fmt.Println(s)

	fmt.Println()
}

// Soma números variádicos
func soma(numeros ...int) {
	total := 0
	for _, n := range numeros {
		total += n
	}
	fmt.Printf("Soma de %v = %d\n", numeros, total)
}

// Parâmetro fixo + variádico
func saudacao(prefixo string, nomes ...string) {
	for _, nome := range nomes {
		fmt.Printf("%s, %s!\n", prefixo, nome)
	}
}

// Retorna o máximo
func maximo(numeros ...int) int {
	if len(numeros) == 0 {
		return 0
	}
	max := numeros[0]
	for _, n := range numeros {
		if n > max {
			max = n
		}
	}
	return max
}

// Calcula média
func calcularMedia(notas ...float64) float64 {
	if len(notas) == 0 {
		return 0
	}
	soma := 0.0
	for _, nota := range notas {
		soma += nota
	}
	return soma / float64(len(notas))
}

// ============================================================================
// RESUMO
// ============================================================================
//
// SINTAXE:
//   func nome(params ...tipo) {
//       // params é um []tipo
//   }
//
// CHAMADA:
//   nome(1, 2, 3)           // argumentos individuais
//   nome(slice...)          // desempacota slice
//
// REGRAS:
//   - Parâmetro variádico deve ser o ÚLTIMO
//   - Apenas UM parâmetro variádico por função
//   - Dentro da função, é um slice
//
// ============================================================================
