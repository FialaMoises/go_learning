package main

import "fmt"

// ============================================================================
// PONTEIROS EM GO
// ============================================================================
// Ponteiro é uma variável que armazena o ENDEREÇO DE MEMÓRIA de outra variável
//
// OPERADORES:
// & (address-of): Retorna o endereço de memória de uma variável
// * (dereference): Acessa o valor armazenado no endereço
//
// POR QUE USAR PONTEIROS?
// 1. Modificar valores originais em funções
// 2. Evitar cópias de structs grandes (performance)
// 3. Compartilhar dados entre diferentes partes do código
// ============================================================================

func main() {
	fmt.Println("=== GUIA COMPLETO DE PONTEIROS EM GO ===\n")

	// ========================================================================
	// 1. CONCEITOS BÁSICOS
	// ========================================================================
	fmt.Println("--- 1. CONCEITOS BÁSICOS ---")

	// Variável normal
	numero := 42
	fmt.Printf("Valor: %d\n", numero)
	fmt.Printf("Endereço de memória: %p\n", &numero)

	// Ponteiro - armazena o endereço de memória
	var ponteiro *int     // ponteiro para int (valor inicial: nil)
	ponteiro = &numero    // & obtém o endereço de 'numero'

	fmt.Printf("\nPonteiro armazena: %p\n", ponteiro)
	fmt.Printf("Valor no endereço: %d\n", *ponteiro) // * acessa o valor

	// Ponteiro nil (não aponta para nada)
	var ponteiroNil *int
	fmt.Printf("\nPonteiro nil: %v\n", ponteiroNil)
	fmt.Printf("É nil? %t\n", ponteiroNil == nil)

	fmt.Println()

	// ========================================================================
	// 2. OPERADORES & E *
	// ========================================================================
	fmt.Println("--- 2. OPERADORES & (ADDRESS) E * (DEREFERENCE) ---")

	valor := 100

	// & = "endereço de" (address-of)
	endereco := &valor
	fmt.Printf("valor = %d\n", valor)
	fmt.Printf("&valor (endereço) = %p\n", endereco)

	// * = "valor em" (dereference)
	fmt.Printf("*endereco (valor no endereço) = %d\n", *endereco)

	// Modificando o valor através do ponteiro
	*endereco = 200
	fmt.Printf("\nApós *endereco = 200:\n")
	fmt.Printf("valor = %d (mudou!)\n", valor)
	fmt.Printf("*endereco = %d\n", *endereco)

	fmt.Println()

	// ========================================================================
	// 3. PONTEIROS EM FUNÇÕES - PASSAGEM POR VALOR VS PONTEIRO
	// ========================================================================
	fmt.Println("--- 3. PASSAGEM POR VALOR vs PONTEIRO ---")

	// Função que recebe valor (cria cópia)
	modificarPorValor := func(n int) {
		n = 999
		fmt.Printf("  Dentro da função (por valor): n = %d\n", n)
	}

	// Função que recebe ponteiro (modifica original)
	modificarPorPonteiro := func(n *int) {
		*n = 999
		fmt.Printf("  Dentro da função (por ponteiro): *n = %d\n", *n)
	}

	// Testando passagem por valor
	x := 10
	fmt.Printf("Antes: x = %d\n", x)
	modificarPorValor(x)
	fmt.Printf("Depois (por valor): x = %d (não mudou!)\n\n", x)

	// Testando passagem por ponteiro
	y := 10
	fmt.Printf("Antes: y = %d\n", y)
	modificarPorPonteiro(&y)
	fmt.Printf("Depois (por ponteiro): y = %d (mudou!)\n", y)

	fmt.Println()

	// ========================================================================
	// 4. PONTEIROS COM STRUCTS
	// ========================================================================
	fmt.Println("--- 4. PONTEIROS COM STRUCTS ---")

	type Pessoa struct {
		Nome  string
		Idade int
	}

	// Criando struct normalmente
	p1 := Pessoa{Nome: "João", Idade: 25}
	fmt.Printf("p1: %+v\n", p1)

	// Criando ponteiro para struct
	p2 := &Pessoa{Nome: "Maria", Idade: 30}
	fmt.Printf("p2 (ponteiro): %+v\n", p2)

	// Go permite acessar campos sem desreferenciar explicitamente
	fmt.Printf("p2.Nome: %s (não precisa *p2.Nome)\n", p2.Nome)

	// Modificando struct através de ponteiro
	p2.Idade = 31
	fmt.Printf("Após modificação: %+v\n", p2)

	// Função que modifica struct por valor (não modifica original)
	modificarPessoaValor := func(p Pessoa) {
		p.Idade = 100
	}

	// Função que modifica struct por ponteiro (modifica original)
	modificarPessoaPonteiro := func(p *Pessoa) {
		p.Idade = 100
	}

	pessoa1 := Pessoa{Nome: "Carlos", Idade: 20}
	pessoa2 := Pessoa{Nome: "Ana", Idade: 20}

	fmt.Printf("\nAntes: pessoa1 = %+v\n", pessoa1)
	modificarPessoaValor(pessoa1)
	fmt.Printf("Após (por valor): pessoa1 = %+v (não mudou!)\n", pessoa1)

	fmt.Printf("\nAntes: pessoa2 = %+v\n", pessoa2)
	modificarPessoaPonteiro(&pessoa2)
	fmt.Printf("Após (por ponteiro): pessoa2 = %+v (mudou!)\n", pessoa2)

	fmt.Println()

	// ========================================================================
	// 5. NEW - ALOCANDO MEMÓRIA
	// ========================================================================
	fmt.Println("--- 5. FUNÇÃO NEW ---")

	// new() aloca memória e retorna ponteiro
	// new(Type) retorna *Type inicializado com valor zero
	ponteiroInt := new(int)
	fmt.Printf("new(int): %p, valor: %d\n", ponteiroInt, *ponteiroInt)

	*ponteiroInt = 42
	fmt.Printf("Após modificar: %d\n", *ponteiroInt)

	// Com struct
	ponteiroStruct := new(Pessoa)
	fmt.Printf("new(Pessoa): %+v\n", ponteiroStruct)
	ponteiroStruct.Nome = "Pedro"
	ponteiroStruct.Idade = 35
	fmt.Printf("Após modificar: %+v\n", ponteiroStruct)

	// Diferença entre new e &
	p3 := new(Pessoa)                        // new aloca com valor zero
	p4 := &Pessoa{Nome: "Rita", Idade: 28}   // & com inicialização
	fmt.Printf("new(Pessoa): %+v\n", p3)
	fmt.Printf("&Pessoa{...}: %+v\n", p4)

	fmt.Println()

	// ========================================================================
	// 6. MÚLTIPLOS PONTEIROS PARA MESMA VARIÁVEL
	// ========================================================================
	fmt.Println("--- 6. MÚLTIPLOS PONTEIROS ---")

	original := 50
	ponteiro1 := &original
	ponteiro2 := &original
	ponteiro3 := ponteiro1 // copia o ponteiro

	fmt.Printf("original = %d\n", original)
	fmt.Printf("*ponteiro1 = %d\n", *ponteiro1)
	fmt.Printf("*ponteiro2 = %d\n", *ponteiro2)
	fmt.Printf("*ponteiro3 = %d\n", *ponteiro3)

	// Modificando através de um ponteiro afeta todos
	*ponteiro1 = 100
	fmt.Printf("\nApós *ponteiro1 = 100:\n")
	fmt.Printf("original = %d\n", original)
	fmt.Printf("*ponteiro2 = %d\n", *ponteiro2)
	fmt.Printf("*ponteiro3 = %d\n", *ponteiro3)

	fmt.Println()

	// ========================================================================
	// 7. PONTEIROS COM ARRAYS E SLICES
	// ========================================================================
	fmt.Println("--- 7. PONTEIROS COM ARRAYS E SLICES ---")

	// Array - tipo de valor
	arr := [3]int{1, 2, 3}
	ponteiroArray := &arr
	fmt.Printf("Array: %v\n", arr)
	fmt.Printf("Ponteiro para array: %v\n", ponteiroArray)

	(*ponteiroArray)[0] = 999
	fmt.Printf("Após modificar: %v\n", arr)

	// Slice - já é uma referência!
	slice := []int{10, 20, 30}

	modificarSlice := func(s []int) {
		s[0] = 999 // modifica o original (slice já é referência)
	}

	fmt.Printf("\nSlice antes: %v\n", slice)
	modificarSlice(slice)
	fmt.Printf("Slice depois: %v (modificou sem ponteiro!)\n", slice)

	fmt.Println()

	// ========================================================================
	// 8. PONTEIRO PARA PONTEIRO
	// ========================================================================
	fmt.Println("--- 8. PONTEIRO PARA PONTEIRO ---")

	num := 42
	ptr1 := &num       // ponteiro para int
	ptr2 := &ptr1      // ponteiro para ponteiro para int

	fmt.Printf("num = %d\n", num)
	fmt.Printf("*ptr1 = %d\n", *ptr1)
	fmt.Printf("**ptr2 = %d\n", **ptr2) // dois * para acessar o valor

	**ptr2 = 100
	fmt.Printf("\nApós **ptr2 = 100:\n")
	fmt.Printf("num = %d\n", num)

	fmt.Println()

	// ========================================================================
	// 9. QUANDO USAR PONTEIROS
	// ========================================================================
	fmt.Println("--- 9. QUANDO USAR PONTEIROS ---")

	type Pequeno struct {
		X int
	}

	type Grande struct {
		Dados [1000]int
	}

	// Pequeno: pode passar por valor (cópia barata)
	processarPequeno := func(p Pequeno) {
		fmt.Printf("Processando pequeno: %v\n", p.X)
	}

	// Grande: melhor passar por ponteiro (evita cópia)
	processarGrande := func(g *Grande) {
		fmt.Printf("Processando grande (via ponteiro)\n")
	}

	peq := Pequeno{X: 10}
	gra := Grande{}

	processarPequeno(peq)
	processarGrande(&gra)

	fmt.Println()

	// ========================================================================
	// 10. ARMADILHAS COMUNS
	// ========================================================================
	fmt.Println("--- 10. ARMADILHAS COMUNS ---")

	// ERRO: Desreferenciar ponteiro nil
	var ptrNil *int
	// fmt.Println(*ptrNil) // PANIC! runtime error: invalid memory address

	// CORRETO: Verificar se é nil antes
	if ptrNil != nil {
		fmt.Println(*ptrNil)
	} else {
		fmt.Println("Ponteiro é nil, não pode desreferenciar")
	}

	// CUIDADO: Ponteiros em loops
	valores := []int{1, 2, 3}
	ponteiros := []*int{}

	// ERRADO: todos ponteiros apontam para mesma variável
	for _, v := range valores {
		ponteiros = append(ponteiros, &v) // v é reutilizado!
	}
	fmt.Printf("Errado: ")
	for _, p := range ponteiros {
		fmt.Printf("%d ", *p) // todos apontam para último valor
	}
	fmt.Println()

	// CORRETO: criar nova variável em cada iteração
	ponteiros = []*int{}
	for _, v := range valores {
		temp := v // cria nova variável
		ponteiros = append(ponteiros, &temp)
	}
	fmt.Printf("Correto: ")
	for _, p := range ponteiros {
		fmt.Printf("%d ", *p)
	}
	fmt.Println()

	fmt.Println()
}

// ============================================================================
// RESUMO: PONTEIROS EM GO
// ============================================================================
//
// OPERADORES:
// - & (address-of): Obtém o endereço de memória
// - * (dereference): Acessa o valor no endereço
//
// DECLARAÇÃO:
// - var p *int         // ponteiro para int (nil)
// - p := &variavel     // ponteiro para variavel
// - p := new(Type)     // aloca memória e retorna ponteiro
//
// QUANDO USAR:
// ✅ Modificar valores originais em funções
// ✅ Evitar cópias de structs grandes (performance)
// ✅ Compartilhar dados entre diferentes partes
// ✅ Structs com métodos que modificam o receiver
//
// QUANDO NÃO USAR:
// ❌ Tipos pequenos (int, bool, etc) - cópia é barata
// ❌ Slices, maps, channels - já são referências
// ❌ Quando não precisa modificar o original
//
// ============================================================================
// DIFERENÇAS: GO vs C/C++
// ============================================================================
//
// GO TEM:
// ✅ Garbage collector (não precisa free)
// ✅ Ponteiros seguros (não pode fazer aritmética)
// ✅ Sintaxe simplificada (. em vez de ->)
// ✅ Verificação de nil em runtime
//
// GO NÃO TEM:
// ❌ Aritmética de ponteiros (p + 1)
// ❌ Ponteiros void (void*)
// ❌ Conversão automática entre ponteiros
// ❌ Ponteiros para ponteiros complexos
//
// ============================================================================
// BOAS PRÁTICAS
// ============================================================================
//
// 1. SEMPRE verifique se ponteiro != nil antes de desreferenciar
// 2. USE ponteiros para structs grandes (> 100 bytes)
// 3. RETORNE ponteiros de funções factory
// 4. NÃO use ponteiros para tipos pequenos sem necessidade
// 5. CUIDADO com ponteiros em loops (capture correta da variável)
// 6. PREFIRA valor quando não precisa modificar
// 7. USE ponteiros em receivers de métodos que modificam
//
// ============================================================================
