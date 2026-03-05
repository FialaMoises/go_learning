package main

import "fmt"

func main() {
	fmt.Println("=== GUIA COMPLETO DE OPERADORES EM GO ===\n")

	// ============================================================================
	// 1. OPERADORES ARITMÉTICOS
	// ============================================================================
	// Utilizados para realizar operações matemáticas básicas
	fmt.Println("--- 1. OPERADORES ARITMÉTICOS ---")

	a := 10
	b := 3

	// + (Adição): Soma dois valores
	soma := a + b
	fmt.Printf("%d + %d = %d\n", a, b, soma)

	// - (Subtração): Subtrai o segundo valor do primeiro
	subtracao := a - b
	fmt.Printf("%d - %d = %d\n", a, b, subtracao)

	// * (Multiplicação): Multiplica dois valores
	multiplicacao := a * b
	fmt.Printf("%d * %d = %d\n", a, b, multiplicacao)

	// / (Divisão): Divide o primeiro valor pelo segundo
	// ATENÇÃO: Divisão entre inteiros retorna inteiro (trunca decimais)
	divisao := a / b
	fmt.Printf("%d / %d = %d (divisão inteira)\n", a, b, divisao)

	// Para divisão com decimais, use float
	divisaoFloat := float64(a) / float64(b)
	fmt.Printf("%d / %d = %.2f (divisão float)\n", a, b, divisaoFloat)

	// % (Módulo/Resto): Retorna o resto da divisão
	modulo := a % b
	fmt.Printf("%d %% %d = %d (resto da divisão)\n", a, b, modulo)

	fmt.Println()

	// ============================================================================
	// 2. OPERADORES DE ATRIBUIÇÃO
	// ============================================================================
	// Utilizados para atribuir valores às variáveis
	fmt.Println("--- 2. OPERADORES DE ATRIBUIÇÃO ---")

	// = (Atribuição simples): Atribui um valor à variável
	x := 10
	fmt.Printf("x = %d\n", x)

	// += (Adição e atribuição): x = x + valor
	x += 5
	fmt.Printf("x += 5 → x = %d\n", x)

	// -= (Subtração e atribuição): x = x - valor
	x -= 3
	fmt.Printf("x -= 3 → x = %d\n", x)

	// *= (Multiplicação e atribuição): x = x * valor
	x *= 2
	fmt.Printf("x *= 2 → x = %d\n", x)

	// /= (Divisão e atribuição): x = x / valor
	x /= 4
	fmt.Printf("x /= 4 → x = %d\n", x)

	// %= (Módulo e atribuição): x = x % valor
	x %= 3
	fmt.Printf("x %%= 3 → x = %d\n", x)

	fmt.Println()

	// ============================================================================
	// 3. OPERADORES RELACIONAIS (COMPARAÇÃO)
	// ============================================================================
	// Utilizados para comparar valores. Retornam true ou false
	fmt.Println("--- 3. OPERADORES RELACIONAIS ---")

	n1 := 10
	n2 := 5
	n3 := 10

	// == (Igual a): Verifica se dois valores são iguais
	fmt.Printf("%d == %d: %t\n", n1, n2, n1 == n2)
	fmt.Printf("%d == %d: %t\n", n1, n3, n1 == n3)

	// != (Diferente de): Verifica se dois valores são diferentes
	fmt.Printf("%d != %d: %t\n", n1, n2, n1 != n2)

	// > (Maior que): Verifica se o primeiro é maior que o segundo
	fmt.Printf("%d > %d: %t\n", n1, n2, n1 > n2)

	// >= (Maior ou igual a): Verifica se o primeiro é maior ou igual ao segundo
	fmt.Printf("%d >= %d: %t\n", n1, n3, n1 >= n3)

	// < (Menor que): Verifica se o primeiro é menor que o segundo
	fmt.Printf("%d < %d: %t\n", n2, n1, n2 < n1)

	// <= (Menor ou igual a): Verifica se o primeiro é menor ou igual ao segundo
	fmt.Printf("%d <= %d: %t\n", n2, n1, n2 <= n1)

	fmt.Println()

	// ============================================================================
	// 4. OPERADORES LÓGICOS
	// ============================================================================
	// Utilizados para combinar expressões booleanas
	fmt.Println("--- 4. OPERADORES LÓGICOS ---")

	verdadeiro := true
	falso := false

	// && (E lógico): Retorna true se AMBAS as condições forem verdadeiras
	fmt.Printf("true && true: %t\n", verdadeiro && verdadeiro)
	fmt.Printf("true && false: %t\n", verdadeiro && falso)
	fmt.Printf("false && false: %t\n", falso && falso)

	// || (OU lógico): Retorna true se PELO MENOS UMA condição for verdadeira
	fmt.Printf("true || false: %t\n", verdadeiro || falso)
	fmt.Printf("false || false: %t\n", falso || falso)
	fmt.Printf("true || true: %t\n", verdadeiro || verdadeiro)

	// ! (NÃO lógico): Inverte o valor booleano
	fmt.Printf("!true: %t\n", !verdadeiro)
	fmt.Printf("!false: %t\n", !falso)

	// Exemplo prático: Validação de idade e carteira
	idade := 20
	temCarteira := true
	podeDirigir := idade >= 18 && temCarteira
	fmt.Printf("\nIdade: %d, Tem carteira: %t → Pode dirigir: %t\n", idade, temCarteira, podeDirigir)

	fmt.Println()

	// ============================================================================
	// 5. OPERADORES BITWISE (MANIPULAÇÃO DE BITS)
	// ============================================================================
	// Operam diretamente nos bits dos valores
	fmt.Println("--- 5. OPERADORES BITWISE ---")

	bit1 := 6  // 0110 em binário
	bit2 := 3  // 0011 em binário

	// & (E bit a bit): Retorna 1 se ambos os bits forem 1
	fmt.Printf("%d & %d = %d (0110 & 0011 = 0010)\n", bit1, bit2, bit1&bit2)

	// | (OU bit a bit): Retorna 1 se pelo menos um dos bits for 1
	fmt.Printf("%d | %d = %d (0110 | 0011 = 0111)\n", bit1, bit2, bit1|bit2)

	// ^ (XOR bit a bit): Retorna 1 se os bits forem diferentes
	fmt.Printf("%d ^ %d = %d (0110 ^ 0011 = 0101)\n", bit1, bit2, bit1^bit2)

	// &^ (AND NOT): Limpa os bits que estão em 1 no segundo operando
	fmt.Printf("%d &^ %d = %d (0110 &^ 0011 = 0100)\n", bit1, bit2, bit1&^bit2)

	// << (Deslocamento à esquerda): Move os bits para a esquerda
	fmt.Printf("%d << 1 = %d (0110 << 1 = 1100)\n", bit1, bit1<<1)

	// >> (Deslocamento à direita): Move os bits para a direita
	fmt.Printf("%d >> 1 = %d (0110 >> 1 = 0011)\n", bit1, bit1>>1)

	fmt.Println()

	// ============================================================================
	// 6. OPERADORES DE INCREMENTO E DECREMENTO
	// ============================================================================
	// Utilizados para aumentar ou diminuir em 1 o valor de uma variável
	fmt.Println("--- 6. INCREMENTO E DECREMENTO ---")

	contador := 5
	fmt.Printf("Valor inicial: %d\n", contador)

	// ++ (Incremento): Adiciona 1 ao valor
	contador++
	fmt.Printf("Após contador++: %d\n", contador)

	// -- (Decremento): Subtrai 1 do valor
	contador--
	fmt.Printf("Após contador--: %d\n", contador)

	// IMPORTANTE: Em Go, ++ e -- são STATEMENTS, não expressões
	// Isso significa que você NÃO pode fazer: x = y++
	// Deve ser usado em linha separada

	// DIFERENÇA ENTRE ++, += e += N
	fmt.Println("\n--- Comparação: ++ vs += vs += N ---")

	num := 10
	fmt.Printf("Valor inicial: %d\n", num)

	// ++ incrementa SEMPRE em 1
	num++
	fmt.Printf("Após num++: %d (incrementou +1)\n", num)

	// += incrementa em 1 (equivalente a ++)
	num += 1
	fmt.Printf("Após num += 1: %d (incrementou +1)\n", num)

	// += N incrementa em N (valor customizado)
	num += 3
	fmt.Printf("Após num += 3: %d (incrementou +3)\n", num)

	// RESUMO:
	// num++     → sempre adiciona 1 (fixo)
	// num += 1  → adiciona 1 (equivalente a ++)
	// num += 3  → adiciona 3 (ou qualquer outro valor)

	fmt.Println()

	// ============================================================================
	// 7. OPERADOR DE ENDEREÇO E PONTEIRO
	// ============================================================================
	// Utilizados para trabalhar com ponteiros (referências de memória)
	fmt.Println("--- 7. OPERADORES DE PONTEIRO ---")

	valor := 42

	// & (Endereço de): Retorna o endereço de memória da variável
	ponteiroValor := &valor
	fmt.Printf("Valor: %d\n", valor)
	fmt.Printf("Endereço de memória: %p\n", ponteiroValor)

	// * (Desreferência): Acessa o valor armazenado no endereço
	fmt.Printf("Valor através do ponteiro: %d\n", *ponteiroValor)

	// Alterando valor através do ponteiro
	*ponteiroValor = 100
	fmt.Printf("Novo valor: %d\n", valor)

	fmt.Println()

	// ============================================================================
	// 8. OPERADOR DE CONCATENAÇÃO (STRINGS)
	// ============================================================================
	// O operador + também funciona para concatenar strings
	fmt.Println("--- 8. CONCATENAÇÃO DE STRINGS ---")

	nome := "Go"
	versao := "1.23"
	mensagem := "Linguagem " + nome + " versão " + versao
	fmt.Println(mensagem)

	fmt.Println()

	// ============================================================================
	// 9. OPERADOR DE CHANNEL (COMUNICAÇÃO ENTRE GOROUTINES)
	// ============================================================================
	// <- é usado para enviar e receber dados de channels
	fmt.Println("--- 9. OPERADOR DE CHANNEL ---")

	// Criando um channel
	canal := make(chan string)

	// Enviando valor em uma goroutine
	go func() {
		canal <- "Olá do canal!" // <- envia valor para o canal
	}()

	// Recebendo valor do canal
	mensagemCanal := <-canal // <- recebe valor do canal
	fmt.Println(mensagemCanal)

	fmt.Println()

	// ============================================================================
	// 10. OPERADOR TERNÁRIO - NÃO EXISTE EM GO!
	// ============================================================================
	fmt.Println("--- 10. OPERADOR TERNÁRIO (NÃO EXISTE!) ---")

	// Em outras linguagens você faria:
	// resultado := (idade >= 18) ? "Maior de idade" : "Menor de idade"

	// Em Go, você DEVE usar if-else:
	idadePessoa := 20
	var statusIdade string

	if idadePessoa >= 18 {
		statusIdade = "Maior de idade"
	} else {
		statusIdade = "Menor de idade"
	}
	fmt.Printf("Idade %d: %s\n", idadePessoa, statusIdade)

	// ALTERNATIVA 1: If inline (quando você pode declarar a variável)
	statusIdade2 := func() string {
		if idadePessoa >= 18 {
			return "Maior de idade"
		}
		return "Menor de idade"
	}()
	fmt.Printf("Usando função anônima: %s\n", statusIdade2)

	// ALTERNATIVA 2: Função auxiliar (para lógica reutilizável)
	verificarIdade := func(idade int) string {
		if idade >= 18 {
			return "Maior de idade"
		}
		return "Menor de idade"
	}
	fmt.Printf("Usando função auxiliar: %s\n", verificarIdade(15))

	fmt.Println("\nPor que Go não tem operador ternário?")
	fmt.Println("→ Para manter o código simples e legível")
	fmt.Println("→ Evita código condensado e difícil de entender")
	fmt.Println("→ O if-else é mais explícito e claro")

	fmt.Println()

	// ============================================================================
	// OBSERVAÇÕES IMPORTANTES
	// ============================================================================
	fmt.Println("--- OBSERVAÇÕES IMPORTANTES ---")
	fmt.Println("1. Go é fortemente tipado - não permite operações entre tipos diferentes")
	fmt.Println("   Exemplo: int16 + int32 = ERRO (precisa converter)")

	fmt.Println("\n2. Divisão entre inteiros sempre retorna inteiro (trunca decimais)")

	fmt.Println("\n3. Operadores ++ e -- são statements, não expressões")
	fmt.Println("   Válido: x++")
	fmt.Println("   Inválido: y = x++ ou ++x")

	fmt.Println("\n4. Go NÃO tem operador ternário (? :)")
	fmt.Println("   Use if-else ao invés disso")

	fmt.Println("\n5. Operadores bitwise são úteis para:")
	fmt.Println("   - Manipulação de flags")
	fmt.Println("   - Otimização de performance")
	fmt.Println("   - Trabalhar com protocolos de baixo nível")

	// Exemplo de conversão de tipos
	fmt.Println("\n--- EXEMPLO: CONVERSÃO DE TIPOS ---")
	var intPequeno int16 = 100
	var intGrande int32 = 50
	// soma := intPequeno + intGrande // ERRO: tipos incompatíveis
	somaConvertida := int32(intPequeno) + intGrande // Converte intPequeno para int32
	fmt.Printf("int16(%d) + int32(%d) = %d\n", intPequeno, intGrande, somaConvertida)
}
