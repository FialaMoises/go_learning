package main

import "fmt"

// ============================================================================
// LOOPS EM GO
// ============================================================================
// Go tem APENAS um tipo de loop: FOR
// Não há while, do-while, foreach - tudo é feito com FOR
//
// FOR EM GO PODE SER:
// 1. For tradicional (com init, condition, post)
// 2. For como while (só condição)
// 3. For infinito (sem condição)
// 4. For range (iterar sobre coleções)
// ============================================================================

func main() {
	fmt.Println("=== LOOPS EM GO ===\n")

	// ========================================================================
	// 1. FOR TRADICIONAL (C-style)
	// ========================================================================
	fmt.Println("--- 1. FOR TRADICIONAL ---")

	// Sintaxe: for init; condition; post { }
	for i := 0; i < 5; i++ {
		fmt.Printf("i = %d\n", i)
	}

	// Contagem regressiva
	fmt.Println("\nContagem regressiva:")
	for i := 5; i > 0; i-- {
		fmt.Printf("%d... ", i)
	}
	fmt.Println("Fogo!")

	// Pulando números (incremento de 2)
	fmt.Println("\nNúmeros pares:")
	for i := 0; i <= 10; i += 2 {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	fmt.Println()

	// ========================================================================
	// 2. FOR COMO WHILE (SÓ CONDIÇÃO)
	// ========================================================================
	fmt.Println("--- 2. FOR COMO WHILE ---")

	// Go não tem while, mas for com só condição funciona igual
	contador := 0
	for contador < 5 {
		fmt.Printf("contador = %d\n", contador)
		contador++
	}

	// Exemplo: processar até condição
	n := 1
	for n < 100 {
		n *= 2
	}
	fmt.Printf("Primeira potência de 2 >= 100: %d\n", n)

	fmt.Println()

	// ========================================================================
	// 3. FOR INFINITO
	// ========================================================================
	fmt.Println("--- 3. FOR INFINITO ---")

	// Loop infinito - precisa de break para sair
	count := 0
	for {
		count++
		fmt.Printf("Iteração %d\n", count)

		if count == 3 {
			fmt.Println("Saindo do loop infinito")
			break
		}
	}

	fmt.Println()

	// ========================================================================
	// 4. BREAK E CONTINUE
	// ========================================================================
	fmt.Println("--- 4. BREAK E CONTINUE ---")

	// BREAK: sai do loop
	fmt.Println("Com break (para no 5):")
	for i := 1; i <= 10; i++ {
		if i == 5 {
			break
		}
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// CONTINUE: pula para próxima iteração
	fmt.Println("\nCom continue (pula pares):")
	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			continue // pula números pares
		}
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	fmt.Println()

	// ========================================================================
	// 5. FOR RANGE - ITERANDO ARRAYS E SLICES
	// ========================================================================
	fmt.Println("--- 5. FOR RANGE (ARRAYS/SLICES) ---")

	numeros := []int{10, 20, 30, 40, 50}

	// Com índice e valor
	fmt.Println("Com índice e valor:")
	for indice, valor := range numeros {
		fmt.Printf("  [%d] = %d\n", indice, valor)
	}

	// Só valor (ignorar índice com _)
	fmt.Println("\nSó valores:")
	for _, valor := range numeros {
		fmt.Printf("%d ", valor)
	}
	fmt.Println()

	// Só índice
	fmt.Println("\nSó índices:")
	for indice := range numeros {
		fmt.Printf("%d ", indice)
	}
	fmt.Println()

	fmt.Println()

	// ========================================================================
	// 6. FOR RANGE - ITERANDO MAPS
	// ========================================================================
	fmt.Println("--- 6. FOR RANGE (MAPS) ---")

	idades := map[string]int{
		"João":  25,
		"Maria": 30,
		"Pedro": 28,
	}

	// Com chave e valor
	fmt.Println("Chaves e valores:")
	for nome, idade := range idades {
		fmt.Printf("  %s: %d anos\n", nome, idade)
	}

	// Só chaves
	fmt.Println("\nSó chaves:")
	for nome := range idades {
		fmt.Printf("%s ", nome)
	}
	fmt.Println()

	fmt.Println()

	// ========================================================================
	// 7. FOR RANGE - ITERANDO STRINGS
	// ========================================================================
	fmt.Println("--- 7. FOR RANGE (STRINGS) ---")

	texto := "Olá, 世界" // inclui caracteres unicode

	// Range em string itera sobre RUNES (caracteres unicode)
	fmt.Println("Iterando runes:")
	for indice, caractere := range texto {
		fmt.Printf("  [%d] %c (U+%04X)\n", indice, caractere, caractere)
	}

	// Bytes vs Runes
	fmt.Printf("\nTamanho: %d bytes, %d runes\n", len(texto), len([]rune(texto)))

	fmt.Println()

	// ========================================================================
	// 8. LOOPS ANINHADOS
	// ========================================================================
	fmt.Println("--- 8. LOOPS ANINHADOS ---")

	// Tabuada
	fmt.Println("Tabuada do 5:")
	for i := 1; i <= 5; i++ {
		for j := 1; j <= 5; j++ {
			fmt.Printf("%2d ", i*j)
		}
		fmt.Println()
	}

	// Padrão de asteriscos
	fmt.Println("\nPadrão:")
	for i := 1; i <= 5; i++ {
		for j := 1; j <= i; j++ {
			fmt.Print("* ")
		}
		fmt.Println()
	}

	fmt.Println()

	// ========================================================================
	// 9. LABELS E BREAK/CONTINUE COM LABELS
	// ========================================================================
	fmt.Println("--- 9. LABELS ---")

	// Label permite break/continue de loops externos
Loop:
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			fmt.Printf("i=%d, j=%d\n", i, j)
			if i == 2 && j == 2 {
				fmt.Println("Saindo do loop externo!")
				break Loop // sai do loop externo
			}
		}
	}

	// Continue com label
	fmt.Println("\nContinue com label:")
Outer:
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			if j == 2 {
				continue Outer // pula para próxima iteração do loop externo
			}
			fmt.Printf("i=%d, j=%d\n", i, j)
		}
	}

	fmt.Println()

	// ========================================================================
	// 10. PADRÕES COMUNS
	// ========================================================================
	fmt.Println("--- 10. PADRÕES COMUNS ---")

	// Iterar N vezes (quando não precisa do índice)
	fmt.Println("Executar 3 vezes:")
	for i := 0; i < 3; i++ {
		fmt.Println("  Executando...")
	}

	// Iterar até encontrar
	valores := []int{5, 12, 8, 19, 3}
	fmt.Println("\nProcurar número > 15:")
	encontrado := false
	for _, v := range valores {
		if v > 15 {
			fmt.Printf("  Encontrado: %d\n", v)
			encontrado = true
			break
		}
	}
	if !encontrado {
		fmt.Println("  Não encontrado")
	}

	// Iterar de trás para frente
	fmt.Println("\nDe trás para frente:")
	for i := len(numeros) - 1; i >= 0; i-- {
		fmt.Printf("%d ", numeros[i])
	}
	fmt.Println()

	// Iterar pulando elementos
	fmt.Println("\nDe 2 em 2:")
	for i := 0; i < len(numeros); i += 2 {
		fmt.Printf("%d ", numeros[i])
	}
	fmt.Println()

	// Loop com múltiplas variáveis
	fmt.Println("\nFibonacci (10 primeiros):")
	for a, b := 0, 1; a < 100; a, b = b, a+b {
		fmt.Printf("%d ", a)
	}
	fmt.Println()

	fmt.Println()
}

// ============================================================================
// RESUMO: LOOPS EM GO
// ============================================================================
//
// GO TEM APENAS FOR!
//
// FORMAS DO FOR:
//   for init; condition; post { }    // for tradicional
//   for condition { }                // como while
//   for { }                          // infinito
//   for i, v := range coleção { }    // range
//
// CONTROLE DE FLUXO:
//   break           // sai do loop
//   continue        // próxima iteração
//   break Label     // sai do loop com label
//   continue Label  // próxima iteração do loop com label
//
// FOR RANGE:
//   - Arrays/Slices: índice e valor
//   - Maps: chave e valor (ordem aleatória!)
//   - Strings: índice e rune
//   - Channels: valores recebidos
//
// BOAS PRÁTICAS:
//   - Use range quando iterar coleções
//   - Use _ para ignorar variáveis não usadas
//   - Evite modificar slice durante range
//   - Cuidado com closures capturando variável de loop
//
// ============================================================================
