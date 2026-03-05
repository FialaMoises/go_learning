package main

import "fmt"

// ============================================================================
// ARRAYS INTERNOS (UNDERLYING ARRAYS) E SLICES
// ============================================================================
// Este guia explora como slices funcionam internamente e sua relação
// com arrays subjacentes (underlying arrays)
//
// CONCEITOS:
// - Todo slice é baseado em um array subjacente
// - Múltiplos slices podem compartilhar o mesmo array
// - Modificações em um slice podem afetar outros
// - Quando o array subjacente é realocado
// ============================================================================

func main() {
	fmt.Println("=== ARRAYS INTERNOS E SLICES ===\n")

	// ========================================================================
	// 1. ESTRUTURA INTERNA DE UM SLICE
	// ========================================================================
	fmt.Println("--- 1. ESTRUTURA INTERNA ---")

	// Um slice internamente é uma estrutura com 3 campos:
	// type slice struct {
	//     ptr    *Type  // ponteiro para o array subjacente
	//     len    int    // número de elementos acessíveis
	//     cap    int    // capacidade total do array subjacente
	// }

	s := []int{10, 20, 30, 40, 50}
	fmt.Printf("Slice: %v\n", s)
	fmt.Printf("len: %d, cap: %d\n", len(s), cap(s))
	fmt.Printf("Endereço do primeiro elemento: %p\n", &s[0])

	fmt.Println()

	// ========================================================================
	// 2. COMPARTILHAMENTO DE ARRAY SUBJACENTE
	// ========================================================================
	fmt.Println("--- 2. COMPARTILHAMENTO DE ARRAY ---")

	original := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Printf("Original: %v (len=%d, cap=%d)\n", original, len(original), cap(original))

	// Criando sub-slices
	sub1 := original[2:5]  // [2, 3, 4]
	sub2 := original[4:7]  // [4, 5, 6]

	fmt.Printf("sub1: %v (len=%d, cap=%d) [endereço: %p]\n", sub1, len(sub1), cap(sub1), &sub1[0])
	fmt.Printf("sub2: %v (len=%d, cap=%d) [endereço: %p]\n", sub2, len(sub2), cap(sub2), &sub2[0])

	// Todos compartilham o mesmo array subjacente!
	fmt.Println("\nModificando sub1[0] = 999:")
	sub1[0] = 999

	fmt.Printf("Original: %v (mudou!)\n", original)
	fmt.Printf("sub1: %v\n", sub1)
	fmt.Printf("sub2: %v (também mudou, pois sub2[0] é original[4])\n", sub2)

	fmt.Println()

	// ========================================================================
	// 3. CAPACITY E SUA IMPORTÂNCIA
	// ========================================================================
	fmt.Println("--- 3. CAPACITY (CAPACIDADE) ---")

	// Capacity determina até onde o slice pode crescer sem realocação
	arr := [10]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	s1 := arr[2:5] // índices 2, 3, 4

	fmt.Printf("Array: %v\n", arr)
	fmt.Printf("s1 = arr[2:5]: %v\n", s1)
	fmt.Printf("len(s1) = %d, cap(s1) = %d\n", len(s1), cap(s1))
	fmt.Printf("Por que cap=8? Porque vai do índice 2 até o fim do array (10-2=8)\n")

	// Capacity com slicing de 3 índices [low:high:max]
	s2 := arr[2:5:6] // length=3 (5-2), capacity=4 (6-2)
	fmt.Printf("\ns2 = arr[2:5:6]: %v\n", s2)
	fmt.Printf("len(s2) = %d, cap(s2) = %d\n", len(s2), cap(s2))
	fmt.Println("Slicing com 3 índices limita a capacidade")

	fmt.Println()

	// ========================================================================
	// 4. APPEND E REALOCAÇÃO
	// ========================================================================
	fmt.Println("--- 4. APPEND E REALOCAÇÃO ---")

	nums := make([]int, 3, 5) // len=3, cap=5
	fmt.Printf("Inicial: %v (len=%d, cap=%d) [%p]\n", nums, len(nums), cap(nums), nums)

	// Append dentro da capacidade
	nums = append(nums, 10)
	fmt.Printf("Append 1: %v (len=%d, cap=%d) [%p] (sem realocação)\n", nums, len(nums), cap(nums), nums)

	nums = append(nums, 20)
	fmt.Printf("Append 2: %v (len=%d, cap=%d) [%p] (sem realocação)\n", nums, len(nums), cap(nums), nums)

	// Append excedendo a capacidade - REALOCAÇÃO!
	nums = append(nums, 30)
	fmt.Printf("Append 3: %v (len=%d, cap=%d) [%p] (REALOCOU! novo endereço)\n", nums, len(nums), cap(nums), nums)
	fmt.Println("Quando capacity é excedida, Go aloca novo array (geralmente 2x maior)")

	fmt.Println()

	// ========================================================================
	// 5. PERIGO: SUB-SLICES E APPEND
	// ========================================================================
	fmt.Println("--- 5. PERIGO: SUB-SLICES E APPEND ---")

	base := []int{1, 2, 3, 4, 5}
	fmt.Printf("Base: %v (cap=%d)\n", base, cap(base))

	parte := base[0:3] // [1, 2, 3]
	fmt.Printf("Parte: %v (cap=%d)\n", parte, cap(parte))

	// Append em 'parte' pode afetar 'base' se não realocar!
	parte = append(parte, 99)
	fmt.Printf("\nApós append(parte, 99):\n")
	fmt.Printf("Parte: %v\n", parte)
	fmt.Printf("Base: %v (4º elemento mudou para 99!)\n", base)

	// Para evitar isso, force uma cópia
	fmt.Println("\nSolução: limitar capacity ou usar copy")
	base2 := []int{1, 2, 3, 4, 5}
	parte2 := base2[0:3:3] // limita capacity a 3
	parte2 = append(parte2, 99) // força realocação
	fmt.Printf("Base2: %v (não mudou)\n", base2)
	fmt.Printf("Parte2: %v\n", parte2)

	fmt.Println()

	// ========================================================================
	// 6. COPY - CÓPIA INDEPENDENTE
	// ========================================================================
	fmt.Println("--- 6. COPY - CRIANDO CÓPIA INDEPENDENTE ---")

	fonte := []int{10, 20, 30, 40, 50}
	destino := make([]int, len(fonte))

	n := copy(destino, fonte)
	fmt.Printf("Copiados %d elementos\n", n)
	fmt.Printf("Fonte: %v [%p]\n", fonte, fonte)
	fmt.Printf("Destino: %v [%p]\n", destino, destino)

	destino[0] = 999
	fmt.Printf("\nApós modificar destino:\n")
	fmt.Printf("Fonte: %v (não mudou)\n", fonte)
	fmt.Printf("Destino: %v\n", destino)

	fmt.Println()

	// ========================================================================
	// 7. VERIFICANDO SE SLICES COMPARTILHAM MEMÓRIA
	// ========================================================================
	fmt.Println("--- 7. VERIFICANDO COMPARTILHAMENTO ---")

	a := []int{1, 2, 3, 4, 5}
	b := a[1:4]           // compartilha memória
	c := make([]int, 3)
	copy(c, a[1:4])       // cópia independente

	fmt.Printf("a: %v [primeiro: %p]\n", a, &a[0])
	fmt.Printf("b: %v [primeiro: %p] ", b, &b[0])
	if &a[1] == &b[0] {
		fmt.Println("(compartilha memória com 'a')")
	}
	fmt.Printf("c: %v [primeiro: %p] ", c, &c[0])
	if &a[1] != &c[0] {
		fmt.Println("(NÃO compartilha memória)")
	}

	fmt.Println()

	// ========================================================================
	// 8. PERFORMANCE: PRÉ-ALOCAÇÃO
	// ========================================================================
	fmt.Println("--- 8. PERFORMANCE: PRÉ-ALOCAÇÃO ---")

	// Ruim: append sem pré-alocação (múltiplas realocações)
	var slow []int
	fmt.Printf("Sem pré-alocação: cap inicial = %d\n", cap(slow))
	for i := 0; i < 10; i++ {
		slow = append(slow, i)
		fmt.Printf("  i=%d: cap=%d\n", i, cap(slow))
	}

	// Bom: pré-alocar com capacidade conhecida
	fast := make([]int, 0, 10) // len=0, cap=10
	fmt.Printf("\nCom pré-alocação: cap inicial = %d\n", cap(fast))
	for i := 0; i < 10; i++ {
		fast = append(fast, i)
		// Sem realocações!
	}
	fmt.Printf("Final: cap=%d (sem realocações)\n", cap(fast))

	fmt.Println()

	// ========================================================================
	// 9. NIL SLICE VS EMPTY SLICE
	// ========================================================================
	fmt.Println("--- 9. NIL SLICE vs EMPTY SLICE ---")

	var nilSlice []int          // slice nil
	emptySlice := []int{}       // slice vazio
	madeSlice := make([]int, 0) // slice vazio com make

	fmt.Printf("nilSlice: %v (nil? %t, len=%d, cap=%d)\n",
		nilSlice, nilSlice == nil, len(nilSlice), cap(nilSlice))
	fmt.Printf("emptySlice: %v (nil? %t, len=%d, cap=%d)\n",
		emptySlice, emptySlice == nil, len(emptySlice), cap(emptySlice))
	fmt.Printf("madeSlice: %v (nil? %t, len=%d, cap=%d)\n",
		madeSlice, madeSlice == nil, len(madeSlice), cap(madeSlice))

	// Todos funcionam com append
	nilSlice = append(nilSlice, 1)
	emptySlice = append(emptySlice, 1)
	madeSlice = append(madeSlice, 1)
	fmt.Println("\nTodos funcionam com append normalmente!")

	fmt.Println()

	// ========================================================================
	// 10. MEMORY LEAK COM SUB-SLICES
	// ========================================================================
	fmt.Println("--- 10. MEMORY LEAK POTENCIAL ---")

	// Problema: slice pequeno mantém array grande na memória
	grande := make([]byte, 1000000) // 1MB
	pequeno := grande[0:10]         // apenas 10 bytes úteis

	fmt.Printf("Array grande: len=%d\n", len(grande))
	fmt.Printf("Slice pequeno: len=%d, cap=%d\n", len(pequeno), cap(pequeno))
	fmt.Println("Problema: 'pequeno' mantém o array de 1MB alocado!")

	// Solução: copiar os dados necessários
	pequenoIndependente := make([]byte, 10)
	copy(pequenoIndependente, grande[0:10])
	fmt.Printf("Solução: len=%d, cap=%d (array de 1MB pode ser liberado)\n",
		len(pequenoIndependente), cap(pequenoIndependente))

	fmt.Println()
}

// ============================================================================
// RESUMO: ARRAYS INTERNOS E SLICES
// ============================================================================
//
// ESTRUTURA DE UM SLICE:
//   - Ponteiro para array subjacente
//   - Length (len): elementos acessíveis
//   - Capacity (cap): tamanho do array subjacente
//
// COMPARTILHAMENTO:
//   - Sub-slices compartilham o mesmo array
//   - Modificar um pode afetar outros
//   - Use copy() para independência
//
// APPEND:
//   - Se len < cap: adiciona no array existente
//   - Se len == cap: aloca novo array (geralmente 2x)
//   - Sempre atribua resultado: s = append(s, x)
//
// CAPACITY:
//   - Determina quanto o slice pode crescer sem realocação
//   - Use slicing de 3 índices [low:high:max] para limitar
//   - Pré-aloque quando souber o tamanho: make([]T, 0, cap)
//
// ============================================================================
// BOAS PRÁTICAS
// ============================================================================
//
// 1. PRÉ-ALOQUE quando souber o tamanho aproximado
//    s := make([]int, 0, 100)
//
// 2. USE COPY para criar slices independentes
//    dest := make([]T, len(src))
//    copy(dest, src)
//
// 3. LIMITE CAPACITY de sub-slices se for appendar
//    sub := arr[i:j:j]
//
// 4. CUIDADO com memory leaks em sub-slices pequenos
//    Copie os dados se o array original for muito grande
//
// 5. VERIFIQUE addresses (&slice[0]) para debug
//    Confirma se dois slices compartilham memória
//
// 6. ENTENDA quando append realoca
//    Pode quebrar compartilhamento de memória
//
// ============================================================================
