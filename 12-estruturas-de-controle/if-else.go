package main

import "fmt"

// ============================================================================
// ESTRUTURAS DE CONTROLE - IF/ELSE EM GO
// ============================================================================
// Estruturas de controle permitem tomar decisões no código
//
// CARACTERÍSTICAS EM GO:
// - Parênteses são OPCIONAIS em volta da condição
// - Chaves {} são OBRIGATÓRIAS (mesmo com uma linha)
// - Pode declarar variável no if (escopo limitado)
// - Não há operador ternário (? :)
// ============================================================================

func main() {
	fmt.Println("=== ESTRUTURAS DE CONTROLE: IF/ELSE ===\n")

	// ========================================================================
	// 1. IF BÁSICO
	// ========================================================================
	fmt.Println("--- 1. IF BÁSICO ---")

	idade := 18

	// Sem parênteses (estilo Go)
	if idade >= 18 {
		fmt.Println("Maior de idade")
	}

	// Com parênteses (funciona, mas não é idiomático)
	if (idade >= 18) {
		fmt.Println("Maior de idade (com parênteses)")
	}

	// Chaves são OBRIGATÓRIAS
	// if idade >= 18
	//     fmt.Println("ERRO!") // Não compila sem chaves!

	fmt.Println()

	// ========================================================================
	// 2. IF-ELSE
	// ========================================================================
	fmt.Println("--- 2. IF-ELSE ---")

	nota := 7.5

	if nota >= 7.0 {
		fmt.Println("Aprovado!")
	} else {
		fmt.Println("Reprovado")
	}

	// else DEVE estar na mesma linha da chave }
	// if nota >= 7.0 {
	//     fmt.Println("Aprovado")
	// }
	// else { // ERRO! else deve estar na linha do }
	//     fmt.Println("Reprovado")
	// }

	fmt.Println()

	// ========================================================================
	// 3. IF-ELSE IF-ELSE
	// ========================================================================
	fmt.Println("--- 3. IF-ELSE IF-ELSE ---")

	pontos := 85

	if pontos >= 90 {
		fmt.Println("Conceito: A")
	} else if pontos >= 80 {
		fmt.Println("Conceito: B")
	} else if pontos >= 70 {
		fmt.Println("Conceito: C")
	} else if pontos >= 60 {
		fmt.Println("Conceito: D")
	} else {
		fmt.Println("Conceito: F")
	}

	fmt.Println()

	// ========================================================================
	// 4. IF COM DECLARAÇÃO (SHORT STATEMENT)
	// ========================================================================
	fmt.Println("--- 4. IF COM DECLARAÇÃO ---")

	// Pode declarar variável antes da condição
	// Sintaxe: if declaração; condição { }
	// Escopo da variável é limitado ao if/else

	if numero := 42; numero%2 == 0 {
		fmt.Printf("%d é par\n", numero)
	} else {
		fmt.Printf("%d é ímpar\n", numero)
	}

	// numero não existe aqui fora!
	// fmt.Println(numero) // ERRO: undefined

	// Exemplo prático: verificar se existe em map
	usuarios := map[string]int{
		"João": 25,
		"Maria": 30,
	}

	if idade, existe := usuarios["João"]; existe {
		fmt.Printf("João tem %d anos\n", idade)
	} else {
		fmt.Println("João não encontrado")
	}

	fmt.Println()

	// ========================================================================
	// 5. OPERADORES LÓGICOS
	// ========================================================================
	fmt.Println("--- 5. OPERADORES LÓGICOS ---")

	temCarteira := true
	idadeMotorista := 20

	// AND (&&)
	if idadeMotorista >= 18 && temCarteira {
		fmt.Println("Pode dirigir")
	}

	// OR (||)
	isAdmin := false
	isModerador := true

	if isAdmin || isModerador {
		fmt.Println("Tem permissões especiais")
	}

	// NOT (!)
	ativo := false
	if !ativo {
		fmt.Println("Usuário inativo")
	}

	// Combinando
	temperatura := 25
	chovendo := false

	if temperatura > 20 && !chovendo {
		fmt.Println("Bom dia para passear!")
	}

	fmt.Println()

	// ========================================================================
	// 6. OPERADORES DE COMPARAÇÃO
	// ========================================================================
	fmt.Println("--- 6. OPERADORES DE COMPARAÇÃO ---")

	a := 10
	b := 20

	if a == b {
		fmt.Println("a é igual a b")
	}

	if a != b {
		fmt.Println("a é diferente de b")
	}

	if a < b {
		fmt.Println("a é menor que b")
	}

	if a <= b {
		fmt.Println("a é menor ou igual a b")
	}

	if a > b {
		fmt.Println("a é maior que b")
	} else {
		fmt.Println("a não é maior que b")
	}

	if a >= b {
		fmt.Println("a é maior ou igual a b")
	}

	fmt.Println()

	// ========================================================================
	// 7. IF ANINHADOS
	// ========================================================================
	fmt.Println("--- 7. IF ANINHADOS ---")

	saldo := 1000.0
	valorCompra := 500.0
	limiteCredito := 300.0

	if saldo >= valorCompra {
		fmt.Println("Compra aprovada com saldo")
	} else {
		// If aninhado
		diferenca := valorCompra - saldo
		if diferenca <= limiteCredito {
			fmt.Println("Compra aprovada com crédito")
		} else {
			fmt.Println("Saldo insuficiente")
		}
	}

	fmt.Println()

	// ========================================================================
	// 8. NÃO HÁ OPERADOR TERNÁRIO
	// ========================================================================
	fmt.Println("--- 8. SEM OPERADOR TERNÁRIO ---")

	// Em outras linguagens:
	// resultado = (x > 0) ? "positivo" : "negativo"

	// Em Go, use if-else:
	x := 5
	var resultado string

	if x > 0 {
		resultado = "positivo"
	} else {
		resultado = "negativo"
	}
	fmt.Printf("x é %s\n", resultado)

	// Alternativa: função anônima imediata (não recomendado para casos simples)
	resultado2 := func() string {
		if x > 0 {
			return "positivo"
		}
		return "negativo"
	}()
	fmt.Printf("x é %s\n", resultado2)

	fmt.Println()

	// ========================================================================
	// 9. COMPARANDO STRINGS
	// ========================================================================
	fmt.Println("--- 9. COMPARANDO STRINGS ---")

	nome := "João"
	senha := "12345"

	if nome == "João" && senha == "12345" {
		fmt.Println("Login bem-sucedido")
	} else {
		fmt.Println("Credenciais inválidas")
	}

	// Comparação lexicográfica
	str1 := "abc"
	str2 := "abd"

	if str1 < str2 {
		fmt.Printf("%s vem antes de %s\n", str1, str2)
	}

	fmt.Println()

	// ========================================================================
	// 10. BOAS PRÁTICAS
	// ========================================================================
	fmt.Println("--- 10. BOAS PRÁTICAS ---")

	// ✅ BOM: Condições positivas são mais claras
	estaAtivo := true
	if estaAtivo {
		fmt.Println("Usuário ativo")
	}

	// ❌ EVITE: Dupla negação confusa
	naoEstaInativo := true
	if !naoEstaInativo { // confuso!
		fmt.Println("Algo...")
	}

	// ✅ BOM: Use variáveis para condições complexas
	podeFazerOperacao := idade >= 18 && temCarteira && estaAtivo
	if podeFazerOperacao {
		fmt.Println("Operação permitida")
	}

	// ✅ BOM: Return early (evita aninhamento)
	verificarAcesso := func(user string, pass string) {
		if user == "" {
			fmt.Println("Usuário vazio")
			return
		}
		if pass == "" {
			fmt.Println("Senha vazia")
			return
		}
		fmt.Println("Acesso permitido")
	}

	verificarAcesso("admin", "123")

	fmt.Println()
}

// ============================================================================
// RESUMO: IF/ELSE EM GO
// ============================================================================
//
// SINTAXE:
//   if condição { }
//   if condição { } else { }
//   if condição { } else if condição { } else { }
//   if declaração; condição { }
//
// REGRAS:
//   - Parênteses () são OPCIONAIS
//   - Chaves {} são OBRIGATÓRIAS
//   - else DEVE estar na linha do }
//   - Condição deve ser booleana
//
// OPERADORES:
//   Comparação: ==, !=, <, <=, >, >=
//   Lógicos: && (AND), || (OR), ! (NOT)
//
// ============================================================================
