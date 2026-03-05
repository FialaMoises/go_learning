package main

import (
	"fmt"
	"sort"
)

// ============================================================================
// MAPS EM GO
// ============================================================================
// Map é uma estrutura de dados que associa chaves (keys) a valores (values)
// Similar a: HashMap (Java), dict (Python), object (JavaScript)
//
// CARACTERÍSTICAS:
// - Chaves únicas (não pode repetir)
// - Acesso rápido por chave (O(1) em média)
// - Não ordenado (ordem de iteração é aleatória)
// - Tipo de referência (como slices)
// - Precisa ser inicializado com make ou literal
// ============================================================================

func main() {
	fmt.Println("=== GUIA COMPLETO DE MAPS EM GO ===\n")

	// ========================================================================
	// 1. CRIANDO MAPS
	// ========================================================================
	fmt.Println("--- 1. CRIANDO MAPS ---")

	// Declaração com make
	var map1 map[string]int // map nil (não pode usar!)
	fmt.Printf("Map nil: %v (nil? %t)\n", map1, map1 == nil)

	map2 := make(map[string]int) // map vazio (pronto para usar)
	fmt.Printf("Map vazio com make: %v (nil? %t)\n", map2, map2 == nil)

	// Map literal com valores
	map3 := map[string]int{
		"um":   1,
		"dois": 2,
		"três": 3,
	}
	fmt.Printf("Map literal: %v\n", map3)

	// Map com make e capacidade inicial (otimização)
	map4 := make(map[string]int, 10) // capacidade inicial de 10
	fmt.Printf("Map com capacidade: %v\n", map4)

	fmt.Println()

	// ========================================================================
	// 2. OPERAÇÕES BÁSICAS
	// ========================================================================
	fmt.Println("--- 2. OPERAÇÕES BÁSICAS ---")

	usuarios := make(map[string]int)

	// ADICIONAR/ATUALIZAR elementos
	usuarios["João"] = 25
	usuarios["Maria"] = 30
	usuarios["Pedro"] = 28
	fmt.Printf("Após adicionar: %v\n", usuarios)

	// ACESSAR elementos
	idade := usuarios["João"]
	fmt.Printf("Idade do João: %d\n", idade)

	// ATUALIZAR elementos
	usuarios["João"] = 26
	fmt.Printf("Após atualizar João: %v\n", usuarios)

	// ACESSAR chave inexistente retorna valor zero
	inexistente := usuarios["Carlos"] // retorna 0 (zero value de int)
	fmt.Printf("Chave inexistente: %d\n", inexistente)

	// DELETAR elementos
	delete(usuarios, "Pedro")
	fmt.Printf("Após deletar Pedro: %v\n", usuarios)

	// TAMANHO do map
	fmt.Printf("Tamanho: %d elementos\n", len(usuarios))

	fmt.Println()

	// ========================================================================
	// 3. VERIFICANDO SE CHAVE EXISTE
	// ========================================================================
	fmt.Println("--- 3. VERIFICANDO EXISTÊNCIA DE CHAVE ---")

	notas := map[string]float64{
		"João":  8.5,
		"Maria": 9.0,
		"Ana":   0.0, // nota zero (válida)
	}

	// Problema: não dá pra distinguir "não existe" de "valor zero"
	nota := notas["Pedro"]
	fmt.Printf("Nota de Pedro: %.1f (mas não existe!)\n", nota)

	// Solução: usar a segunda variável de retorno
	nota, existe := notas["João"]
	fmt.Printf("João - nota: %.1f, existe? %t\n", nota, existe)

	nota, existe = notas["Pedro"]
	fmt.Printf("Pedro - nota: %.1f, existe? %t\n", nota, existe)

	// Caso especial: Ana tem nota 0
	nota, existe = notas["Ana"]
	fmt.Printf("Ana - nota: %.1f, existe? %t\n", nota, existe)

	// Idioma comum: verificar antes de usar
	if nota, ok := notas["Maria"]; ok {
		fmt.Printf("Maria encontrada com nota: %.1f\n", nota)
	} else {
		fmt.Println("Maria não encontrada")
	}

	fmt.Println()

	// ========================================================================
	// 4. ITERANDO SOBRE MAPS
	// ========================================================================
	fmt.Println("--- 4. ITERANDO SOBRE MAPS ---")

	cores := map[string]string{
		"vermelho": "#FF0000",
		"verde":    "#00FF00",
		"azul":     "#0000FF",
		"amarelo":  "#FFFF00",
	}

	// Iterar com for range (ordem aleatória!)
	fmt.Println("Iteração (ordem aleatória):")
	for chave, valor := range cores {
		fmt.Printf("  %s = %s\n", chave, valor)
	}

	// Só chaves
	fmt.Println("\nSó chaves:")
	for chave := range cores {
		fmt.Printf("  %s\n", chave)
	}

	// Só valores (ignorar chave com _)
	fmt.Println("\nSó valores:")
	for _, valor := range cores {
		fmt.Printf("  %s\n", valor)
	}

	fmt.Println()

	// ========================================================================
	// 5. ORDEM DE ITERAÇÃO (ALEATÓRIA!)
	// ========================================================================
	fmt.Println("--- 5. ORDEM ALEATÓRIA ---")

	numeros := map[int]string{
		1: "um",
		2: "dois",
		3: "três",
		4: "quatro",
		5: "cinco",
	}

	fmt.Println("Executar 3 vezes (ordem pode variar):")
	for tentativa := 1; tentativa <= 3; tentativa++ {
		fmt.Printf("  Tentativa %d: ", tentativa)
		for k := range numeros {
			fmt.Printf("%d ", k)
		}
		fmt.Println()
	}

	// Para iterar em ordem, precisa ordenar as chaves
	fmt.Println("\nOrdenado (manualmente):")
	chaves := make([]int, 0, len(numeros))
	for k := range numeros {
		chaves = append(chaves, k)
	}
	sort.Ints(chaves) // ordena o slice de chaves

	for _, k := range chaves {
		fmt.Printf("  %d: %s\n", k, numeros[k])
	}

	fmt.Println()

	// ========================================================================
	// 6. MAPS SÃO REFERÊNCIAS
	// ========================================================================
	fmt.Println("--- 6. MAPS SÃO REFERÊNCIAS ---")

	original := map[string]int{"a": 1, "b": 2}
	copia := original // não cria cópia, compartilha memória!

	fmt.Printf("Original: %v\n", original)
	fmt.Printf("Copia: %v\n", copia)

	copia["c"] = 3
	fmt.Println("\nApós adicionar 'c' na cópia:")
	fmt.Printf("Original: %v (mudou!)\n", original)
	fmt.Printf("Copia: %v\n", copia)

	// Para criar cópia independente, precisa copiar manualmente
	independente := make(map[string]int)
	for k, v := range original {
		independente[k] = v
	}
	independente["d"] = 4
	fmt.Println("\nApós copiar manualmente:")
	fmt.Printf("Original: %v (não mudou)\n", original)
	fmt.Printf("Independente: %v\n", independente)

	fmt.Println()

	// ========================================================================
	// 7. MAPS ANINHADOS
	// ========================================================================
	fmt.Println("--- 7. MAPS ANINHADOS ---")

	// Map de maps (tabela bidimensional)
	alunos := map[string]map[string]float64{
		"João": {
			"Matemática": 8.5,
			"Português":  7.0,
		},
		"Maria": {
			"Matemática": 9.0,
			"Português":  8.5,
		},
	}

	fmt.Println("Notas dos alunos:")
	for aluno, materias := range alunos {
		fmt.Printf("  %s:\n", aluno)
		for materia, nota := range materias {
			fmt.Printf("    %s: %.1f\n", materia, nota)
		}
	}

	// Adicionando novo aluno
	alunos["Pedro"] = map[string]float64{
		"Matemática": 7.5,
		"Português":  8.0,
	}

	// Adicionando nova matéria para aluno existente
	alunos["João"]["Ciências"] = 9.0

	fmt.Printf("\nApós adições: %v\n", alunos)

	fmt.Println()

	// ========================================================================
	// 8. MAP COMO SET (CONJUNTO)
	// ========================================================================
	fmt.Println("--- 8. MAP COMO SET ---")

	// Go não tem tipo Set nativo, mas pode usar map[T]bool ou map[T]struct{}

	// Usando bool
	setComBool := make(map[string]bool)
	setComBool["maçã"] = true
	setComBool["banana"] = true
	setComBool["laranja"] = true

	fmt.Printf("Set com bool: %v\n", setComBool)

	// Verificar se existe
	if setComBool["maçã"] {
		fmt.Println("'maçã' está no set")
	}

	// Usando struct{} (mais eficiente - não usa memória para valor)
	setComStruct := make(map[string]struct{})
	setComStruct["a"] = struct{}{}
	setComStruct["b"] = struct{}{}
	setComStruct["c"] = struct{}{}

	fmt.Printf("Set com struct{}: %v\n", setComStruct)

	// Verificar existência
	if _, existe := setComStruct["a"]; existe {
		fmt.Println("'a' está no set")
	}

	fmt.Println()

	// ========================================================================
	// 9. TIPOS DE CHAVES VÁLIDAS
	// ========================================================================
	fmt.Println("--- 9. TIPOS DE CHAVES VÁLIDAS ---")

	// Chaves devem ser COMPARÁVEIS (com ==)

	// ✅ Válido: tipos básicos
	mapInt := map[int]string{1: "um", 2: "dois"}
	mapFloat := map[float64]string{1.5: "um e meio"}
	mapString := map[string]int{"a": 1}
	mapBool := map[bool]string{true: "sim", false: "não"}

	fmt.Printf("map[int]: %v\n", mapInt)
	fmt.Printf("map[float64]: %v\n", mapFloat)
	fmt.Printf("map[string]: %v\n", mapString)
	fmt.Printf("map[bool]: %v\n", mapBool)

	// ✅ Válido: structs (se todos os campos forem comparáveis)
	type Ponto struct {
		X, Y int
	}
	mapStruct := map[Ponto]string{
		{1, 2}: "ponto A",
		{3, 4}: "ponto B",
	}
	fmt.Printf("map[Ponto]: %v\n", mapStruct)

	// ❌ Inválido: slices, maps, funções (não são comparáveis)
	// var mapInvalido map[[]int]string // ERRO de compilação!
	// var mapInvalido2 map[map[int]int]string // ERRO!

	fmt.Println()

	// ========================================================================
	// 10. FUNÇÕES COM MAPS
	// ========================================================================
	fmt.Println("--- 10. FUNÇÕES COM MAPS ---")

	// Maps são referências, então funções modificam o original
	adicionarElemento := func(m map[string]int, chave string, valor int) {
		m[chave] = valor
	}

	meuMap := map[string]int{"a": 1}
	fmt.Printf("Antes: %v\n", meuMap)

	adicionarElemento(meuMap, "b", 2)
	fmt.Printf("Depois: %v (modificou o original!)\n", meuMap)

	// Retornar map de função
	criarMap := func() map[string]int {
		return map[string]int{
			"x": 10,
			"y": 20,
		}
	}

	novoMap := criarMap()
	fmt.Printf("Map retornado: %v\n", novoMap)

	fmt.Println()
}

// ============================================================================
// RESUMO: MAPS EM GO
// ============================================================================
//
// DECLARAÇÃO:
//   var m map[K]V           // nil map (NÃO pode usar!)
//   m := make(map[K]V)      // map vazio (pronto para usar)
//   m := map[K]V{...}       // map literal com valores
//
// OPERAÇÕES:
//   m[k] = v                // adicionar/atualizar
//   v := m[k]               // acessar (retorna zero se não existe)
//   v, ok := m[k]           // acessar com verificação
//   delete(m, k)            // remover
//   len(m)                  // tamanho
//
// ITERAÇÃO:
//   for k, v := range m     // chave e valor
//   for k := range m        // só chaves
//   for _, v := range m     // só valores
//   ORDEM É ALEATÓRIA!
//
// CARACTERÍSTICAS:
//   - Tipo de referência (compartilha memória)
//   - Não ordenado
//   - Chaves devem ser comparáveis
//   - Valores podem ser qualquer tipo
//   - Acesso O(1) em média
//
// ============================================================================
// BOAS PRÁTICAS
// ============================================================================
//
// 1. SEMPRE inicialize antes de usar
//    m := make(map[K]V) ou m := map[K]V{}
//
// 2. USE a segunda variável para verificar existência
//    if v, ok := m[k]; ok { ... }
//
// 3. NÃO confie na ordem de iteração
//    Se precisa de ordem, ordene as chaves manualmente
//
// 4. USE map[T]struct{} para sets (mais eficiente que bool)
//
// 5. PRÉ-ALOQUE se souber o tamanho aproximado
//    m := make(map[K]V, 1000)
//
// 6. CUIDADO: maps não são thread-safe
//    Use sync.Map ou mutex para concorrência
//
// 7. PARA copiar, itere manualmente
//    Não há função copy() para maps
//
// ============================================================================
