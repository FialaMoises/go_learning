package auxiliar

// ============================================================================
// PACOTE AUXILIAR - EXEMPLO DE FUNÇÕES E VARIÁVEIS PÚBLICAS/PRIVADAS
// ============================================================================
// Este pacote demonstra a diferença entre exportação pública e privada

import "fmt"

// ============================================================================
// VARIÁVEIS E CONSTANTES PÚBLICAS (Exportadas)
// ============================================================================

// VersaoPacote é uma variável pública (começa com maiúscula)
var VersaoPacote = "1.0.0"

// NomePacote é uma constante pública
const NomePacote = "Pacote Auxiliar"

// NumeroMaximo é uma constante pública
const NumeroMaximo = 1000

// ============================================================================
// VARIÁVEIS E CONSTANTES PRIVADAS (Não exportadas)
// ============================================================================

// mensagemInterna é privada (começa com minúscula)
var mensagemInterna = "Essa mensagem só é acessível dentro do pacote auxiliar"

// ============================================================================
// FUNÇÕES PÚBLICAS (Exportadas - começam com MAIÚSCULA)
// ============================================================================

// ImprimirMensagem é uma função PÚBLICA que pode ser chamada de outros pacotes
// Esta é a função principal demonstrada no exemplo
func ImprimirMensagem() {
	fmt.Println("Esta é uma mensagem do pacote auxiliar!")

	// Pode chamar função privada dentro do mesmo pacote
	escrever2()

	// Pode acessar variável privada dentro do mesmo pacote
	fmt.Println(mensagemInterna)
}

// Somar é uma função pública que soma dois números
// Retorna a soma de a e b
func Somar(a, b int) int {
	return a + b
}

// ObterSaudacao é uma função pública que retorna uma saudação personalizada
// Recebe um nome e retorna uma mensagem de saudação
func ObterSaudacao(nome string) string {
	return fmt.Sprintf("Olá, %s! Bem-vindo ao pacote auxiliar.", nome)
}

// Multiplicar é uma função pública que multiplica dois números
func Multiplicar(a, b int) int {
	return calcularMultiplicacao(a, b) // chama função privada
}

// ============================================================================
// FUNÇÕES PRIVADAS (Não exportadas - começam com minúscula)
// ============================================================================

// escrever2 é uma função PRIVADA que só pode ser chamada dentro deste pacote
// Se tentar chamar de outro pacote, resultará em erro de compilação
func escrever2() {
	fmt.Println("Esta é a função escrever2 do pacote auxiliar!")
	fmt.Println("Eu sou uma função privada - só acessível dentro do pacote auxiliar")
}

// calcularMultiplicacao é uma função privada auxiliar
func calcularMultiplicacao(x, y int) int {
	resultado := 0
	for i := 0; i < y; i++ {
		resultado += x
	}
	return resultado
}

// ============================================================================
// RESUMO: REGRAS DE VISIBILIDADE
// ============================================================================
//
// PÚBLICO (Exportado) - Primeira letra MAIÚSCULA:
// - ImprimirMensagem()
// - Somar()
// - ObterSaudacao()
// - VersaoPacote
// - NomePacote
//
// PRIVADO (Não exportado) - Primeira letra minúscula:
// - escrever2()
// - calcularMultiplicacao()
// - mensagemInterna
//
// ============================================================================
