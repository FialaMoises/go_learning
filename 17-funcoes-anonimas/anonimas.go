package main

import "fmt"

// ============================================================================
// FUNÇÕES ANÔNIMAS EM GO
// ============================================================================
// Funções anônimas são funções sem nome
// Também conhecidas como: lambda, função literal
//
// USOS:
// - Callbacks
// - Closures (capturar variáveis externas)
// - Executar código imediatamente
// - Passar função como argumento
// ============================================================================

func main() {
	fmt.Println("=== FUNÇÕES ANÔNIMAS ===\n")

	// ========================================================================
	// 1. FUNÇÃO ANÔNIMA BÁSICA
	// ========================================================================
	fmt.Println("--- 1. BÁSICO ---")

	// Atribuir a variável
	saudacao := func(nome string) {
		fmt.Printf("Olá, %s!\n", nome)
	}
	saudacao("João")

	// Executar imediatamente (IIFE - Immediately Invoked Function Expression)
	func() {
		fmt.Println("Função executada imediatamente")
	}()

	// Com parâmetros e retorno
	resultado := func(a, b int) int {
		return a + b
	}(10, 20)
	fmt.Printf("Resultado: %d\n", resultado)

	fmt.Println()

	// ========================================================================
	// 2. FUNÇÃO COMO PARÂMETRO
	// ========================================================================
	fmt.Println("--- 2. FUNÇÃO COMO PARÂMETRO ---")

	numeros := []int{1, 2, 3, 4, 5}

	// Aplicar função a cada elemento
	aplicar(numeros, func(n int) {
		fmt.Printf("%d² = %d\n", n, n*n)
	})

	fmt.Println()

	// ========================================================================
	// 3. FUNÇÃO RETORNANDO FUNÇÃO
	// ========================================================================
	fmt.Println("--- 3. RETORNANDO FUNÇÃO ---")

	multiplicadorPor2 := criarMultiplicador(2)
	multiplicadorPor5 := criarMultiplicador(5)

	fmt.Printf("5 × 2 = %d\n", multiplicadorPor2(5))
	fmt.Printf("5 × 5 = %d\n", multiplicadorPor5(5))

	fmt.Println()

	// ========================================================================
	// 4. CLOSURE (CAPTURA DE VARIÁVEIS)
	// ========================================================================
	fmt.Println("--- 4. CLOSURE ---")

	// Closure captura variável do escopo externo
	contador := criarContador()
	fmt.Println(contador()) // 1
	fmt.Println(contador()) // 2
	fmt.Println(contador()) // 3

	// Outro contador independente
	contador2 := criarContador()
	fmt.Println(contador2()) // 1
	fmt.Println(contador2()) // 2

	fmt.Println()

	// ========================================================================
	// 5. EXEMPLOS PRÁTICOS
	// ========================================================================
	fmt.Println("--- 5. EXEMPLOS PRÁTICOS ---")

	// Filtrar slice
	pares := filtrar(numeros, func(n int) bool {
		return n%2 == 0
	})
	fmt.Printf("Pares: %v\n", pares)

	// Map (transformar)
	dobrados := mapear(numeros, func(n int) int {
		return n * 2
	})
	fmt.Printf("Dobrados: %v\n", dobrados)

	// Reduce (agregar)
	soma := reduzir(numeros, func(acc, n int) int {
		return acc + n
	})
	fmt.Printf("Soma: %d\n", soma)

	fmt.Println()
}

// Aplica função a cada elemento
func aplicar(nums []int, fn func(int)) {
	for _, n := range nums {
		fn(n)
	}
}

// Retorna função que multiplica por fator
func criarMultiplicador(fator int) func(int) int {
	return func(n int) int {
		return n * fator
	}
}

// Closure - contador
func criarContador() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// Filtra slice baseado em predicado
func filtrar(nums []int, predicado func(int) bool) []int {
	resultado := []int{}
	for _, n := range nums {
		if predicado(n) {
			resultado = append(resultado, n)
		}
	}
	return resultado
}

// Mapeia slice aplicando função
func mapear(nums []int, fn func(int) int) []int {
	resultado := make([]int, len(nums))
	for i, n := range nums {
		resultado[i] = fn(n)
	}
	return resultado
}

// Reduz slice a um valor
func reduzir(nums []int, fn func(int, int) int) int {
	if len(nums) == 0 {
		return 0
	}
	resultado := nums[0]
	for i := 1; i < len(nums); i++ {
		resultado = fn(resultado, nums[i])
	}
	return resultado
}

// ============================================================================
// RESUMO
// ============================================================================
//
// FUNÇÃO ANÔNIMA:
//   func(params) return { body }
//
// ATRIBUIR:
//   f := func() { }
//
// EXECUTAR IMEDIATAMENTE:
//   func() { }()
//
// CLOSURE:
//   Função que captura variáveis do escopo externo
//
// USOS COMUNS:
//   - Callbacks
//   - Goroutines
//   - Defer
//   - Map/Filter/Reduce
//
// ============================================================================
