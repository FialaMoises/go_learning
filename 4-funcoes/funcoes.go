package main

import (
	"fmt"
	"strings"
)

// ============================================================================
// 1. FUNÇÕES BÁSICAS
// ============================================================================

// Somar realiza a soma de dois números inteiros
func Somar(a, b int) int {
	return a + b
}

// Subtrair realiza a subtração de dois números inteiros
func Subtrair(a, b int) int {
	return a - b
}

// Multiplicar realiza a multiplicação de dois números inteiros
func Multiplicar(a, b int) int {
	return a * b
}

// Dividir realiza a divisão de dois números inteiros
// Retorna o resultado e um booleano indicando se a operação foi bem-sucedida
func Dividir(a, b int) (int, bool) {
	if b == 0 {
		return 0, false
	}
	return a / b, true
}

// ============================================================================
// 2. FUNÇÕES COM MÚLTIPLOS RETORNOS
// ============================================================================

// OperacoesBasicas realiza as 4 operações básicas entre dois números
// Retorna: soma, subtração, multiplicação e divisão
func OperacoesBasicas(a, b int) (int, int, int, float64) {
	soma := a + b
	subtracao := a - b
	multiplicacao := a * b
	divisao := float64(a) / float64(b)
	return soma, subtracao, multiplicacao, divisao
}

// ============================================================================
// 3. FUNÇÕES COM RETORNOS NOMEADOS
// ============================================================================

// Calcular realiza operações matemáticas e retorna valores nomeados
func Calcular(a, b int) (soma int, subtracao int, multiplicacao int) {
	soma = a + b
	subtracao = a - b
	multiplicacao = a * b
	return // retorno implícito dos valores nomeados
}

// ============================================================================
// 4. FUNÇÕES VARIÁDICAS (número variável de parâmetros)
// ============================================================================

// SomarTodos soma todos os números passados como argumentos
func SomarTodos(numeros ...int) int {
	total := 0
	for _, num := range numeros {
		total += num
	}
	return total
}

// ConcatenarStrings concatena todas as strings passadas com um separador
func ConcatenarStrings(separador string, textos ...string) string {
	return strings.Join(textos, separador)
}

// ============================================================================
// 5. FUNÇÕES COMO VALORES (First-class functions)
// ============================================================================

// AplicarOperacao aplica uma função de operação a dois números
func AplicarOperacao(a, b int, operacao func(int, int) int) int {
	return operacao(a, b)
}

// ============================================================================
// 6. FUNÇÕES ANÔNIMAS
// ============================================================================

// ExecutarFuncaoAnonima demonstra o uso de funções anônimas
func ExecutarFuncaoAnonima() {
	// Função anônima atribuída a uma variável
	dobrar := func(n int) int {
		return n * 2
	}
	fmt.Println("Dobro de 5:", dobrar(5))

	// Função anônima executada imediatamente (IIFE)
	resultado := func(x, y int) int {
		return x * y
	}(3, 4)
	fmt.Println("Resultado imediato:", resultado)
}

// ============================================================================
// 7. CLOSURES (Funções que capturam variáveis do escopo externo)
// ============================================================================

// CriarContador retorna uma função closure que incrementa um contador
func CriarContador() func() int {
	contador := 0
	return func() int {
		contador++
		return contador
	}
}

// CriarMultiplicador retorna uma função que multiplica por um fator específico
func CriarMultiplicador(fator int) func(int) int {
	return func(n int) int {
		return n * fator
	}
}

// ============================================================================
// 8. FUNÇÕES RECURSIVAS
// ============================================================================

// Fatorial calcula o fatorial de um número usando recursão
func Fatorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * Fatorial(n-1)
}

// Fibonacci retorna o n-ésimo número da sequência de Fibonacci
func Fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return Fibonacci(n-1) + Fibonacci(n-2)
}

// ============================================================================
// 9. FUNÇÕES COM DEFER
// ============================================================================

// DemonstrarDefer mostra o uso de defer (execução adiada)
func DemonstrarDefer() {
	defer fmt.Println("3. Isso é executado por último (defer)")
	fmt.Println("1. Isso é executado primeiro")
	fmt.Println("2. Isso é executado segundo")
}

// ============================================================================
// 10. FUNÇÕES COM PONTEIROS
// ============================================================================

// IncrementarPorValor tenta incrementar um valor (não funciona)
func IncrementarPorValor(n int) {
	n++
}

// IncrementarPorReferencia incrementa um valor usando ponteiro
func IncrementarPorReferencia(n *int) {
	*n++
}

// ============================================================================
// 11. MÉTODOS (funções associadas a tipos)
// ============================================================================

// Pessoa representa uma pessoa com nome e idade
type Pessoa struct {
	Nome  string
	Idade int
}

// Apresentar é um método que retorna uma apresentação da pessoa
func (p Pessoa) Apresentar() string {
	return fmt.Sprintf("Olá, meu nome é %s e tenho %d anos", p.Nome, p.Idade)
}

// FazerAniversario é um método que incrementa a idade (por valor)
func (p Pessoa) FazerAniversario() {
	p.Idade++ // Não altera o objeto original
}

// FazerAniversarioRef é um método que incrementa a idade (por referência)
func (p *Pessoa) FazerAniversarioRef() {
	p.Idade++ // Altera o objeto original
}

// ============================================================================
// 12. FUNÇÕES QUE RETORNAM FUNÇÕES
// ============================================================================

// CriarSaudacao retorna uma função personalizada de saudação
func CriarSaudacao(prefixo string) func(string) string {
	return func(nome string) string {
		return fmt.Sprintf("%s, %s!", prefixo, nome)
	}
}

// ============================================================================
// FUNÇÃO MAIN - DEMONSTRAÇÃO DE TODOS OS EXEMPLOS
// ============================================================================

func main() {
	fmt.Println("=== EXEMPLOS DE FUNÇÕES EM GO ===\n")

	// 1. Funções básicas
	fmt.Println("--- 1. FUNÇÕES BÁSICAS ---")
	fmt.Println("Soma 10 + 5 =", Somar(10, 5))
	fmt.Println("Subtração 10 - 5 =", Subtrair(10, 5))
	fmt.Println("Multiplicação 10 * 5 =", Multiplicar(10, 5))

	if resultado, ok := Dividir(10, 2); ok {
		fmt.Println("Divisão 10 / 2 =", resultado)
	}

	if _, ok := Dividir(10, 0); !ok {
		fmt.Println("Divisão por zero não permitida")
	}
	fmt.Println()

	// 2. Múltiplos retornos
	fmt.Println("--- 2. MÚLTIPLOS RETORNOS ---")
	soma, sub, mult, div := OperacoesBasicas(20, 4)
	fmt.Printf("20 e 4: soma=%d, sub=%d, mult=%d, div=%.2f\n", soma, sub, mult, div)
	fmt.Println()

	// 3. Retornos nomeados
	fmt.Println("--- 3. RETORNOS NOMEADOS ---")
	s, sb, m := Calcular(8, 3)
	fmt.Printf("8 e 3: soma=%d, sub=%d, mult=%d\n", s, sb, m)
	fmt.Println()

	// 4. Funções variádicas
	fmt.Println("--- 4. FUNÇÕES VARIÁDICAS ---")
	fmt.Println("Soma de 1, 2, 3, 4, 5 =", SomarTodos(1, 2, 3, 4, 5))
	fmt.Println("Concatenar:", ConcatenarStrings(" - ", "Go", "Python", "JavaScript"))
	fmt.Println()

	// 5. Funções como valores
	fmt.Println("--- 5. FUNÇÕES COMO VALORES ---")
	fmt.Println("10 + 5 =", AplicarOperacao(10, 5, Somar))
	fmt.Println("10 * 5 =", AplicarOperacao(10, 5, Multiplicar))
	fmt.Println()

	// 6. Funções anônimas
	fmt.Println("--- 6. FUNÇÕES ANÔNIMAS ---")
	ExecutarFuncaoAnonima()
	fmt.Println()

	// 7. Closures
	fmt.Println("--- 7. CLOSURES ---")
	contador := CriarContador()
	fmt.Println("Contador:", contador()) // 1
	fmt.Println("Contador:", contador()) // 2
	fmt.Println("Contador:", contador()) // 3

	triplicar := CriarMultiplicador(3)
	fmt.Println("Triplicar 5:", triplicar(5))
	fmt.Println()

	// 8. Recursão
	fmt.Println("--- 8. FUNÇÕES RECURSIVAS ---")
	fmt.Println("Fatorial de 5:", Fatorial(5))
	fmt.Println("Fibonacci de 7:", Fibonacci(7))
	fmt.Println()

	// 9. Defer
	fmt.Println("--- 9. DEFER ---")
	DemonstrarDefer()
	fmt.Println()

	// 10. Ponteiros
	fmt.Println("--- 10. PONTEIROS ---")
	valor := 10
	fmt.Println("Valor original:", valor)
	IncrementarPorValor(valor)
	fmt.Println("Após incrementar por valor:", valor)
	IncrementarPorReferencia(&valor)
	fmt.Println("Após incrementar por referência:", valor)
	fmt.Println()

	// 11. Métodos
	fmt.Println("--- 11. MÉTODOS ---")
	pessoa := Pessoa{Nome: "João", Idade: 25}
	fmt.Println(pessoa.Apresentar())

	pessoa.FazerAniversario()
	fmt.Println("Após aniversário (por valor):", pessoa.Idade)

	pessoa.FazerAniversarioRef()
	fmt.Println("Após aniversário (por referência):", pessoa.Idade)
	fmt.Println()

	// 12. Funções que retornam funções
	fmt.Println("--- 12. FUNÇÕES QUE RETORNAM FUNÇÕES ---")
	saudacaoFormal := CriarSaudacao("Bom dia")
	saudacaoInformal := CriarSaudacao("E aí")
	fmt.Println(saudacaoFormal("Maria"))
	fmt.Println(saudacaoInformal("Pedro"))
}
