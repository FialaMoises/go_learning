package auxiliar

// ============================================================================
// AUXILIAR2.GO - MÚLTIPLOS ARQUIVOS NO MESMO PACOTE
// ============================================================================
// Este arquivo demonstra que você pode ter MÚLTIPLOS arquivos .go no mesmo pacote
// Todos os arquivos na pasta "auxiliar" fazem parte do MESMO pacote
//
// IMPORTANTE:
// - auxiliar.go e auxiliar2.go compartilham o MESMO package auxiliar
// - Funções e variáveis privadas de um arquivo podem ser acessadas no outro
// - Tudo é compilado junto como um único pacote
// ============================================================================

import "fmt"

// ============================================================================
// FUNÇÕES PÚBLICAS
// ============================================================================

// Subtrair é uma função pública definida em auxiliar2.go
// Demonstra que funções públicas podem estar em qualquer arquivo do pacote
func Subtrair(a, b int) int {
	return a - b
}

// Dividir é outra função pública
func Dividir(a, b int) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("divisão por zero não permitida")
	}
	return float64(a) / float64(b), nil
}

// ============================================================================
// FUNÇÕES PRIVADAS
// ============================================================================

// escrever2 é uma função PRIVADA definida em auxiliar2.go
// Mesmo sendo privada FORA do pacote, ela pode ser chamada de auxiliar.go
// porque ambos os arquivos pertencem ao mesmo pacote!
func escrever2() {
	fmt.Println("Esta é a função escrever2 do pacote auxiliar!")
	fmt.Println("Eu sou privada FORA do pacote, mas pública DENTRO dele")
	fmt.Println("Por isso auxiliar.go pode me chamar!")
}

// auxiliar3 é outra função privada
func auxiliar3() {
	fmt.Println("Função auxiliar3 - também privada")
}

// ============================================================================
// EXPLICAÇÃO: MÚLTIPLOS ARQUIVOS NO MESMO PACOTE
// ============================================================================
//
// REGRAS:
// 1. Todos os arquivos .go em um diretório devem ter o mesmo "package"
// 2. Funções/variáveis públicas de qualquer arquivo são acessíveis externamente
// 3. Funções/variáveis privadas são compartilhadas ENTRE os arquivos do pacote
// 4. Não há diferença onde você define as funções dentro do pacote
//
// EXEMPLO DESTE PACOTE:
//
// auxiliar.go contém:
//   - ImprimirMensagem() [pública]
//   - Somar() [pública]
//   - ObterSaudacao() [pública]
//   - calcularMultiplicacao() [privada]
//
// auxiliar2.go contém:
//   - Subtrair() [pública]
//   - Dividir() [pública]
//   - escrever2() [privada - mas acessível em auxiliar.go!]
//   - auxiliar3() [privada]
//
// Do ponto de vista de quem IMPORTA o pacote:
//   import "modulo/auxiliar"
//
// Pode acessar:
//   ✅ auxiliar.ImprimirMensagem()  (de auxiliar.go)
//   ✅ auxiliar.Somar()             (de auxiliar.go)
//   ✅ auxiliar.Subtrair()          (de auxiliar2.go)
//   ✅ auxiliar.Dividir()           (de auxiliar2.go)
//
// NÃO pode acessar:
//   ❌ auxiliar.escrever2()              (privada)
//   ❌ auxiliar.calcularMultiplicacao()  (privada)
//   ❌ auxiliar.auxiliar3()              (privada)
//
// ============================================================================
