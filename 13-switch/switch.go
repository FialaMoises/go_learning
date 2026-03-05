package main

import (
	"fmt"
	"time"
)

// ============================================================================
// SWITCH EM GO
// ============================================================================
// Switch é uma estrutura de controle para múltiplas condições
// Mais limpo e legível que múltiplos if-else
//
// DIFERENÇAS EM GO (vs C/Java):
// - Não precisa de break (não faz "fall through" automático)
// - Pode usar qualquer tipo comparável
// - Pode ter múltiplos valores por case
// - Pode ter switch sem expressão (switch true)
// - Pode ter type switch (verificar tipo de interface)
// ============================================================================

func main() {
	fmt.Println("=== SWITCH EM GO ===\n")

	// ========================================================================
	// 1. SWITCH BÁSICO
	// ========================================================================
	fmt.Println("--- 1. SWITCH BÁSICO ---")

	dia := 3

	switch dia {
	case 1:
		fmt.Println("Segunda-feira")
	case 2:
		fmt.Println("Terça-feira")
	case 3:
		fmt.Println("Quarta-feira")
	case 4:
		fmt.Println("Quinta-feira")
	case 5:
		fmt.Println("Sexta-feira")
	case 6:
		fmt.Println("Sábado")
	case 7:
		fmt.Println("Domingo")
	default:
		fmt.Println("Dia inválido")
	}

	fmt.Println()

	// ========================================================================
	// 2. MÚLTIPLOS VALORES POR CASE
	// ========================================================================
	fmt.Println("--- 2. MÚLTIPLOS VALORES ---")

	diaAtual := 6

	switch diaAtual {
	case 1, 2, 3, 4, 5:
		fmt.Println("Dia de semana")
	case 6, 7:
		fmt.Println("Final de semana")
	default:
		fmt.Println("Dia inválido")
	}

	fmt.Println()

	// ========================================================================
	// 3. SWITCH SEM EXPRESSÃO (SWITCH TRUE)
	// ========================================================================
	fmt.Println("--- 3. SWITCH SEM EXPRESSÃO ---")

	// Equivalente a if-else if-else, mas mais limpo
	hora := 14

	switch {
	case hora < 12:
		fmt.Println("Bom dia!")
	case hora < 18:
		fmt.Println("Boa tarde!")
	case hora < 22:
		fmt.Println("Boa noite!")
	default:
		fmt.Println("Boa madrugada!")
	}

	nota := 85
	switch {
	case nota >= 90:
		fmt.Println("Conceito: A")
	case nota >= 80:
		fmt.Println("Conceito: B")
	case nota >= 70:
		fmt.Println("Conceito: C")
	case nota >= 60:
		fmt.Println("Conceito: D")
	default:
		fmt.Println("Conceito: F")
	}

	fmt.Println()

	// ========================================================================
	// 4. SWITCH COM DECLARAÇÃO
	// ========================================================================
	fmt.Println("--- 4. SWITCH COM DECLARAÇÃO ---")

	// Pode declarar variável antes da expressão
	switch numero := 42; numero % 2 {
	case 0:
		fmt.Printf("%d é par\n", numero)
	case 1:
		fmt.Printf("%d é ímpar\n", numero)
	}

	// Exemplo prático: processar resultado de função
	switch resultado := calcular(); resultado {
	case 0:
		fmt.Println("Resultado é zero")
	case 1:
		fmt.Println("Resultado é um")
	default:
		fmt.Printf("Resultado é %d\n", resultado)
	}

	fmt.Println()

	// ========================================================================
	// 5. FALLTHROUGH (CONTINUAR PARA PRÓXIMO CASE)
	// ========================================================================
	fmt.Println("--- 5. FALLTHROUGH ---")

	// Em Go, switch NÃO faz fall through automaticamente
	// Use fallthrough explicitamente se necessário

	numero := 5

	switch numero {
	case 5:
		fmt.Println("É cinco")
		fallthrough // continua para o próximo case
	case 4:
		fmt.Println("É menor ou igual a 5")
		fallthrough
	case 3:
		fmt.Println("É menor ou igual a 4")
	}

	// CUIDADO: fallthrough é raro e geralmente não recomendado

	fmt.Println()

	// ========================================================================
	// 6. SWITCH COM STRINGS
	// ========================================================================
	fmt.Println("--- 6. SWITCH COM STRINGS ---")

	comando := "start"

	switch comando {
	case "start":
		fmt.Println("Iniciando sistema...")
	case "stop":
		fmt.Println("Parando sistema...")
	case "restart":
		fmt.Println("Reiniciando sistema...")
	case "status":
		fmt.Println("Verificando status...")
	default:
		fmt.Println("Comando desconhecido")
	}

	fmt.Println()

	// ========================================================================
	// 7. TYPE SWITCH (VERIFICAR TIPO)
	// ========================================================================
	fmt.Println("--- 7. TYPE SWITCH ---")

	// Type switch verifica o tipo de uma interface{}

	verificarTipo := func(valor interface{}) {
		switch v := valor.(type) {
		case int:
			fmt.Printf("É um int: %d\n", v)
		case string:
			fmt.Printf("É uma string: %s\n", v)
		case bool:
			fmt.Printf("É um bool: %t\n", v)
		case float64:
			fmt.Printf("É um float64: %.2f\n", v)
		case []int:
			fmt.Printf("É um slice de int: %v\n", v)
		default:
			fmt.Printf("Tipo desconhecido: %T\n", v)
		}
	}

	verificarTipo(42)
	verificarTipo("Hello")
	verificarTipo(true)
	verificarTipo(3.14)
	verificarTipo([]int{1, 2, 3})
	verificarTipo(struct{}{})

	fmt.Println()

	// ========================================================================
	// 8. SWITCH COM CONDIÇÕES COMPLEXAS
	// ========================================================================
	fmt.Println("--- 8. CONDIÇÕES COMPLEXAS ---")

	x := 15
	y := 20

	switch {
	case x > 20 && y > 20:
		fmt.Println("Ambos maiores que 20")
	case x > 10 || y > 10:
		fmt.Println("Pelo menos um maior que 10")
	case x == y:
		fmt.Println("São iguais")
	default:
		fmt.Println("Nenhuma condição atendida")
	}

	fmt.Println()

	// ========================================================================
	// 9. SWITCH COM TIME (DIA DA SEMANA)
	// ========================================================================
	fmt.Println("--- 9. SWITCH COM TIME ---")

	hoje := time.Now().Weekday()

	switch hoje {
	case time.Monday:
		fmt.Println("Hoje é segunda")
	case time.Tuesday:
		fmt.Println("Hoje é terça")
	case time.Wednesday:
		fmt.Println("Hoje é quarta")
	case time.Thursday:
		fmt.Println("Hoje é quinta")
	case time.Friday:
		fmt.Println("Hoje é sexta")
	case time.Saturday, time.Sunday:
		fmt.Println("É fim de semana!")
	}

	fmt.Println()

	// ========================================================================
	// 10. COMPARAÇÃO: SWITCH vs IF-ELSE
	// ========================================================================
	fmt.Println("--- 10. SWITCH vs IF-ELSE ---")

	status := 200

	// Com switch (mais limpo)
	fmt.Println("Com switch:")
	switch status {
	case 200:
		fmt.Println("OK")
	case 404:
		fmt.Println("Not Found")
	case 500:
		fmt.Println("Internal Server Error")
	default:
		fmt.Println("Status desconhecido")
	}

	// Com if-else (mais verboso)
	fmt.Println("\nCom if-else (equivalente):")
	if status == 200 {
		fmt.Println("OK")
	} else if status == 404 {
		fmt.Println("Not Found")
	} else if status == 500 {
		fmt.Println("Internal Server Error")
	} else {
		fmt.Println("Status desconhecido")
	}

	fmt.Println()
}

func calcular() int {
	return 42
}

// ============================================================================
// RESUMO: SWITCH EM GO
// ============================================================================
//
// SINTAXE BÁSICA:
//   switch expressão {
//   case valor1:
//       // código
//   case valor2, valor3:
//       // código
//   default:
//       // código
//   }
//
// VARIAÇÕES:
//   switch { }                    // sem expressão (switch true)
//   switch declaração; expr { }   // com declaração
//   switch v := x.(type) { }      // type switch
//
// CARACTERÍSTICAS:
//   ✅ Não precisa de break (não faz fall through)
//   ✅ Pode ter múltiplos valores por case
//   ✅ default é opcional
//   ✅ Cases podem ter qualquer expressão
//   ✅ fallthrough forçado se necessário
//
// QUANDO USAR:
//   - 3+ condições mutuamente exclusivas
//   - Verificar valor específico de variável
//   - Type switch para interfaces
//   - Substituir múltiplos if-else if
//
// ============================================================================
