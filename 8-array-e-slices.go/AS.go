package main

import (
	"fmt"
	"reflect"
)

// ============================================================================
// ARRAYS E SLICES EM GO
// ============================================================================
// Arrays e Slices são estruturas para armazenar coleções de elementos.
//
// ARRAY:
// - Tamanho FIXO definido em tempo de compilação
// - Tipo de valor (value type)
// - Menos flexível, mais eficiente em memória
//
// SLICE:
// - Tamanho DINÂMICO (pode crescer/diminuir)
// - Tipo de referência (reference type)
// - Mais flexível, mais usado na prática
//
// ============================================================================

func main() {
	fmt.Println("=== GUIA COMPLETO DE ARRAYS E SLICES EM GO ===\n")

	// ========================================================================
	// 1. ARRAYS - TAMANHO FIXO
	// ========================================================================
	fmt.Println("--- 1. ARRAYS (TAMANHO FIXO) ---")

	// Declaração de array - tamanho faz parte do tipo!
	var array1 [5]int // array de 5 inteiros, todos inicializados com 0
	fmt.Printf("Array declarado: %v (tipo: %T)\n", array1, array1)

	// Inicialização com valores
	array2 := [5]int{10, 20, 30, 40, 50}
	fmt.Printf("Array inicializado: %v\n", array2)

	// Inicialização parcial (resto fica com valor zero)
	array3 := [5]int{1, 2, 3} // últimos 2 elementos = 0
	fmt.Printf("Array parcial: %v\n", array3)

	// Deixar o Go inferir o tamanho automaticamente
	array4 := [...]int{100, 200, 300, 400} // [...] = tamanho automático
	fmt.Printf("Array com tamanho inferido: %v (tamanho: %d)\n", array4, len(array4))

	// Acessando elementos por índice (começa em 0)
	fmt.Printf("Primeiro elemento: %d\n", array2[0])
	fmt.Printf("Último elemento: %d\n", array2[4])

	// Modificando elementos
	array2[2] = 999
	fmt.Printf("Após modificação: %v\n", array2)

	// Arrays são tipos de VALOR - cópia completa ao atribuir
	arrayOriginal := [3]int{1, 2, 3}
	arrayCopia := arrayOriginal // faz CÓPIA completa
	arrayCopia[0] = 999
	fmt.Printf("Original: %v, Cópia: %v (não afetou o original!)\n", arrayOriginal, arrayCopia)

	// Arrays multidimensionais (matriz)
	matriz := [3][3]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}
	fmt.Printf("Matriz 3x3: %v\n", matriz)
	fmt.Printf("Elemento [1][2]: %d\n", matriz[1][2])

	fmt.Println()

	// ========================================================================
	// 2. SLICES - TAMANHO DINÂMICO
	// ========================================================================
	fmt.Println("--- 2. SLICES (TAMANHO DINÂMICO) ---")

	// Declaração de slice (sem especificar tamanho)
	var slice1 []int // slice vazio (nil)
	fmt.Printf("Slice declarado: %v (nil? %t)\n", slice1, slice1 == nil)

	// Inicialização com valores
	slice2 := []int{1, 2, 3, 4, 5}
	fmt.Printf("Slice inicializado: %v\n", slice2)

	// Criando slice com make (length e capacity)
	slice3 := make([]int, 3)      // length 3, capacity 3, valores = 0
	slice4 := make([]int, 3, 10)  // length 3, capacity 10
	fmt.Printf("Slice com make (len=3): %v\n", slice3)
	fmt.Printf("Slice com make (len=3, cap=10): %v (cap: %d)\n", slice4, cap(slice4))

	// Length vs Capacity
	fmt.Printf("slice2 - len: %d, cap: %d\n", len(slice2), cap(slice2))

	// Acessando e modificando elementos (igual array)
	slice2[0] = 100
	fmt.Printf("Após modificação: %v\n", slice2)

	// Slices são tipos de REFERÊNCIA - compartilham memória
	sliceOriginal := []int{1, 2, 3}
	sliceReferencia := sliceOriginal // compartilha mesma memória
	sliceReferencia[0] = 999
	fmt.Printf("Original: %v, Referência: %v (afetou o original!)\n", sliceOriginal, sliceReferencia)

	fmt.Println()

	// ========================================================================
	// 3. OPERAÇÕES COM SLICES
	// ========================================================================
	fmt.Println("--- 3. OPERAÇÕES COM SLICES ---")

	numeros := []int{10, 20, 30, 40, 50}

	// APPEND - adicionar elementos ao final
	numeros = append(numeros, 60)
	fmt.Printf("Após append(60): %v\n", numeros)

	// Append múltiplos valores
	numeros = append(numeros, 70, 80, 90)
	fmt.Printf("Após append múltiplo: %v\n", numeros)

	// Append de outro slice (usar ... para "desempacotar")
	maisNumeros := []int{100, 110, 120}
	numeros = append(numeros, maisNumeros...)
	fmt.Printf("Após append de slice: %v\n", numeros)

	// SLICING - criar sub-slices [inicio:fim]
	original := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Printf("Original: %v\n", original)

	sub1 := original[2:5]    // índices 2, 3, 4 (5 não incluído)
	fmt.Printf("original[2:5]: %v\n", sub1)

	sub2 := original[:4]     // do início até índice 3
	fmt.Printf("original[:4]: %v\n", sub2)

	sub3 := original[6:]     // do índice 6 até o fim
	fmt.Printf("original[6:]: %v\n", sub3)

	sub4 := original[:]      // cópia completa (mas compartilha memória!)
	fmt.Printf("original[:]: %v\n", sub4)

	// IMPORTANTE: Sub-slices compartilham a mesma memória!
	sub1[0] = 999
	fmt.Printf("Após modificar sub-slice: original=%v, sub1=%v\n", original, sub1)

	// COPY - copiar elementos entre slices (cópia real)
	fonte := []int{1, 2, 3, 4, 5}
	destino := make([]int, len(fonte))
	copy(destino, fonte) // copia fonte para destino
	destino[0] = 999
	fmt.Printf("Fonte: %v, Destino: %v (não afetou!)\n", fonte, destino)

	fmt.Println()

	// ========================================================================
	// 4. DIFERENÇAS: ARRAY vs SLICE
	// ========================================================================
	fmt.Println("--- 4. ARRAY vs SLICE ---")

	// Tipo: Tamanho faz parte do tipo do array
	arr5 := [5]int{1, 2, 3, 4, 5}
	arr3 := [3]int{1, 2, 3}
	// arr5 = arr3 // ERRO! Tipos diferentes: [5]int != [3]int
	fmt.Printf("Array [5]int: %T\n", arr5)
	fmt.Printf("Array [3]int: %T\n", arr3)

	// Slice: Tamanho não faz parte do tipo
	sli1 := []int{1, 2, 3}
	sli2 := []int{1, 2, 3, 4, 5}
	fmt.Printf("Slice 1: %T\n", sli1)
	fmt.Printf("Slice 2: %T (mesmo tipo!)\n", sli2)

	// Arrays são valores, slices são referências
	fmt.Println("\nComportamento de cópia:")
	arrayA := [3]int{1, 2, 3}
	arrayB := arrayA // CÓPIA
	arrayB[0] = 999
	fmt.Printf("Array A: %v, Array B: %v\n", arrayA, arrayB)

	sliceA := []int{1, 2, 3}
	sliceB := sliceA // REFERÊNCIA
	sliceB[0] = 999
	fmt.Printf("Slice A: %v, Slice B: %v\n", sliceA, sliceB)

	fmt.Println()

	// ========================================================================
	// 5. SLICE DE ARRAY
	// ========================================================================
	fmt.Println("--- 5. CRIANDO SLICE DE ARRAY ---")

	arrayBase := [10]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	sliceDoArray := arrayBase[2:7] // cria slice do array
	fmt.Printf("Array: %v\n", arrayBase)
	fmt.Printf("Slice do array [2:7]: %v\n", sliceDoArray)

	// Modificar slice afeta o array original!
	sliceDoArray[0] = 999
	fmt.Printf("Após modificar slice: array=%v, slice=%v\n", arrayBase, sliceDoArray)

	fmt.Println()

	// ========================================================================
	// 6. LENGTH E CAPACITY
	// ========================================================================
	fmt.Println("--- 6. LENGTH (len) vs CAPACITY (cap) ---")

	// Length: número de elementos no slice
	// Capacity: tamanho do array subjacente a partir do primeiro elemento

	s := make([]int, 5, 10) // len=5, cap=10
	fmt.Printf("Inicial: %v, len=%d, cap=%d\n", s, len(s), cap(s))

	s = append(s, 1, 2, 3) // adiciona 3 elementos
	fmt.Printf("Após append: %v, len=%d, cap=%d\n", s, len(s), cap(s))

	// Quando capacity é excedida, Go aloca novo array (maior)
	s2 := make([]int, 2, 2)
	fmt.Printf("s2 inicial: len=%d, cap=%d\n", len(s2), cap(s2))
	s2 = append(s2, 1) // excede capacity
	fmt.Printf("s2 após append: len=%d, cap=%d (dobrou!)\n", len(s2), cap(s2))

	fmt.Println()

	// ========================================================================
	// 7. ITERANDO SOBRE ARRAYS E SLICES
	// ========================================================================
	fmt.Println("--- 7. ITERANDO (FOR LOOP) ---")

	frutas := []string{"Maçã", "Banana", "Laranja", "Uva", "Morango"}

	// Forma 1: For tradicional com índice
	fmt.Println("For tradicional:")
	for i := 0; i < len(frutas); i++ {
		fmt.Printf("  [%d] %s\n", i, frutas[i])
	}

	// Forma 2: For range (índice e valor)
	fmt.Println("For range (índice + valor):")
	for indice, fruta := range frutas {
		fmt.Printf("  [%d] %s\n", indice, fruta)
	}

	// Forma 3: For range (só valor, ignorar índice com _)
	fmt.Println("For range (só valor):")
	for _, fruta := range frutas {
		fmt.Printf("  - %s\n", fruta)
	}

	// Forma 4: For range (só índice)
	fmt.Println("For range (só índice):")
	for indice := range frutas {
		fmt.Printf("  Índice: %d\n", indice)
	}

	fmt.Println()

	// ========================================================================
	// 8. SLICES MULTIDIMENSIONAIS
	// ========================================================================
	fmt.Println("--- 8. SLICES MULTIDIMENSIONAIS ---")

	// Slice de slices (matriz dinâmica)
	matrizDinamica := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9, 10}, // tamanhos diferentes são permitidos!
	}

	fmt.Println("Matriz dinâmica:")
	for i, linha := range matrizDinamica {
		fmt.Printf("  Linha %d: %v\n", i, linha)
	}

	// Criando matriz com make
	linhas := 3
	colunas := 4
	matriz2D := make([][]int, linhas)
	for i := range matriz2D {
		matriz2D[i] = make([]int, colunas)
	}
	fmt.Printf("Matriz 3x4 criada com make: %v\n", matriz2D)

	fmt.Println()

	// ========================================================================
	// 9. TRUQUES E OPERAÇÕES ÚTEIS
	// ========================================================================
	fmt.Println("--- 9. OPERAÇÕES ÚTEIS ---")

	lista := []int{10, 20, 30, 40, 50}

	// Remover elemento por índice (exemplo: remover índice 2)
	indiceRemover := 2
	lista = append(lista[:indiceRemover], lista[indiceRemover+1:]...)
	fmt.Printf("Após remover índice 2: %v\n", lista)

	// Inserir elemento no meio (índice 2)
	lista = []int{10, 20, 30, 40, 50} // resetar
	indiceInserir := 2
	valorInserir := 999
	lista = append(lista[:indiceInserir], append([]int{valorInserir}, lista[indiceInserir:]...)...)
	fmt.Printf("Após inserir 999 no índice 2: %v\n", lista)

	// Limpar slice (manter capacity)
	lista = lista[:0]
	fmt.Printf("Slice limpo: %v, len=%d, cap=%d\n", lista, len(lista), cap(lista))

	// Verificar se slice está vazio
	lista2 := []int{}
	var lista3 []int
	fmt.Printf("lista2 vazio? %t (len=%d)\n", len(lista2) == 0, len(lista2))
	fmt.Printf("lista3 nil? %t\n", lista3 == nil)

	// Reverter slice
	reverter := []int{1, 2, 3, 4, 5}
	for i, j := 0, len(reverter)-1; i < j; i, j = i+1, j-1 {
		reverter[i], reverter[j] = reverter[j], reverter[i]
	}
	fmt.Printf("Slice revertido: %v\n", reverter)

	fmt.Println()

	// ========================================================================
	// 10. COMPARAÇÃO E VERIFICAÇÃO
	// ========================================================================
	fmt.Println("--- 10. COMPARAÇÃO ---")

	// Arrays podem ser comparados com ==
	arrA := [3]int{1, 2, 3}
	arrB := [3]int{1, 2, 3}
	arrC := [3]int{1, 2, 4}
	fmt.Printf("arrA == arrB: %t\n", arrA == arrB)
	fmt.Printf("arrA == arrC: %t\n", arrA == arrC)

	// Slices NÃO podem ser comparados com == (exceto com nil)
	slcA := []int{1, 2, 3}
	// slcB := []int{1, 2, 3}
	// slcA == slcB // ERRO! Não compila

	fmt.Printf("slcA == nil: %t\n", slcA == nil)

	// Para comparar slices, use reflect.DeepEqual ou loop manual
	slcB := []int{1, 2, 3}
	slcC := []int{1, 2, 4}
	fmt.Printf("slcA equals slcB (DeepEqual): %t\n", reflect.DeepEqual(slcA, slcB))
	fmt.Printf("slcA equals slcC (DeepEqual): %t\n", reflect.DeepEqual(slcA, slcC))

	fmt.Println()

	// ========================================================================
	// RESUMO E BOAS PRÁTICAS
	// ========================================================================
	fmt.Println("--- RESUMO: QUANDO USAR ARRAY vs SLICE ---")
	fmt.Println("\nUse ARRAY quando:")
	fmt.Println("  ✓ Tamanho é fixo e conhecido em tempo de compilação")
	fmt.Println("  ✓ Precisa de performance máxima (stack allocation)")
	fmt.Println("  ✓ Quer garantir tamanho fixo (ex: coordenadas [3]float64)")
	fmt.Println("  Exemplos: [3]int, [256]byte, [4][4]float64")

	fmt.Println("\nUse SLICE quando:")
	fmt.Println("  ✓ Tamanho pode variar durante execução (99% dos casos)")
	fmt.Println("  ✓ Precisa adicionar/remover elementos dinamicamente")
	fmt.Println("  ✓ Trabalhar com coleções em geral")
	fmt.Println("  Exemplos: []string, []User, [][]int")

	fmt.Println("\n💡 DICA: Em Go, slices são muito mais comuns que arrays!")
}

// ============================================================================
// INTERNALS: COMO SLICES FUNCIONAM
// ============================================================================
//
// Um slice é uma estrutura com 3 campos:
//
// type slice struct {
//     ptr    *Type  // ponteiro para array subjacente
//     len    int    // número de elementos
//     cap    int    // capacidade do array subjacente
// }
//
// Exemplo:
//   s := make([]int, 3, 5)
//
//   Array subjacente: [0, 0, 0, _, _]
//                      ↑
//   Slice: {ptr, len: 3, cap: 5}
//
// Quando você faz:
//   s = append(s, 10)
//
// Se len < cap: adiciona no array existente
// Se len == cap: aloca novo array (geralmente 2x maior), copia dados
//
// ============================================================================
// BOAS PRÁTICAS
// ============================================================================
//
// 1. PREFIRA SLICES a arrays (mais flexível)
//
// 2. INICIALIZE com capacidade quando souber o tamanho aproximado:
//    s := make([]int, 0, 100) // evita realocações
//
// 3. CUIDADO com sub-slices mantendo referência ao array original:
//    Pode causar memory leak se array original é muito grande
//
// 4. USE COPY quando precisar de cópia independente:
//    dest := make([]int, len(src))
//    copy(dest, src)
//
// 5. VERIFIQUE se slice é nil vs vazio quando necessário:
//    var s []int        // nil
//    s := []int{}       // vazio mas não nil
//    s := make([]int, 0) // vazio mas não nil
//
// 6. NÃO confie que append modifica o slice original:
//    s = append(s, 1) // sempre atribua o resultado!
//
// ============================================================================
