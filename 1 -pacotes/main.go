package main

// ============================================================================
// GUIA DE PACOTES EM GO
// ============================================================================
// Pacotes são a forma do Go organizar e reutilizar código.
// Todo arquivo .go pertence a um pacote.
// O pacote "main" é especial - é o ponto de entrada do programa.

import (
	// Importação da biblioteca padrão (standard library)
	"fmt"

	// Importação de pacote local (do nosso próprio projeto)
	// "modulo" é o nome definido no go.mod
	// "auxiliar" é a pasta dentro do projeto
	"modulo/auxiliar"

	// Importação de pacote externo (de terceiros)
	// Este pacote precisa ser instalado: go get github.com/badoux/checkmail
	"github.com/badoux/checkmail"
)

// ============================================================================
// VARIÁVEIS GLOBAIS vs LOCAIS
// ============================================================================

// Variável global (nível de pacote) - PRIVADA
// Começa com letra minúscula = só acessível dentro deste pacote
var mensagemPrivada = "Esta variável é privada do pacote main"

// Variável global (nível de pacote) - PÚBLICA
// Começa com letra MAIÚSCULA = acessível de outros pacotes
var MensagemPublica = "Esta variável pode ser acessada de qualquer lugar"

// ============================================================================
// FUNÇÃO MAIN - PONTO DE ENTRADA DO PROGRAMA
// ============================================================================
func main() {
	fmt.Println("=== GUIA DE PACOTES EM GO ===\n")

	// ------------------------------------------------------------------------
	// 1. USANDO FUNÇÕES DE PACOTE LOCAL
	// ------------------------------------------------------------------------
	fmt.Println("--- 1. USANDO PACOTE LOCAL (auxiliar) ---")

	// Chamando função PÚBLICA do pacote auxiliar
	// ImprimirMensagem() começa com maiúscula = é pública/exportada
	auxiliar.ImprimirMensagem()

	// Tentativa de chamar função privada resultaria em ERRO:
	// auxiliar.escrever2() // ERRO! escrever2() é privada (minúscula)

	// Chamando outras funções públicas do pacote auxiliar
	soma := auxiliar.Somar(10, 5)
	fmt.Printf("Soma 10 + 5 = %d\n", soma)

	// Função de auxiliar2.go - mesmo pacote, arquivo diferente
	subtracao := auxiliar.Subtrair(10, 5)
	fmt.Printf("Subtração 10 - 5 = %d\n", subtracao)

	multiplicacao := auxiliar.Multiplicar(4, 3)
	fmt.Printf("Multiplicação 4 * 3 = %d\n", multiplicacao)

	divisao, erro := auxiliar.Dividir(10, 2)
	if erro != nil {
		fmt.Println("Erro:", erro)
	} else {
		fmt.Printf("Divisão 10 / 2 = %.2f\n", divisao)
	}

	mensagem := auxiliar.ObterSaudacao("João")
	fmt.Println(mensagem)

	fmt.Println()

	// ------------------------------------------------------------------------
	// 2. USANDO PACOTE EXTERNO (de terceiros)
	// ------------------------------------------------------------------------
	fmt.Println("--- 2. USANDO PACOTE EXTERNO (checkmail) ---")

	// Validando formato de email válido
	emailValido := "usuario@example.com"
	erro := checkmail.ValidateFormat(emailValido)
	if erro != nil {
		fmt.Printf("Email '%s' é inválido: %v\n", emailValido, erro)
	} else {
		fmt.Printf("Email '%s' é válido!\n", emailValido)
	}

	// Validando formato de email inválido
	emailInvalido := "12312"
	erro2 := checkmail.ValidateFormat(emailInvalido)
	if erro2 != nil {
		fmt.Printf("Email '%s' é inválido: %v\n", emailInvalido, erro2)
	} else {
		fmt.Printf("Email '%s' é válido!\n", emailInvalido)
	}

	fmt.Println()

	// ------------------------------------------------------------------------
	// 3. ACESSANDO VARIÁVEIS PÚBLICAS DE OUTROS PACOTES
	// ------------------------------------------------------------------------
	fmt.Println("--- 3. VARIÁVEIS PÚBLICAS ---")

	// Acessando variável pública do pacote auxiliar
	fmt.Println("Do pacote auxiliar:", auxiliar.VersaoPacote)

	// Acessando variável privada do próprio pacote main
	fmt.Println("Variável privada do main:", mensagemPrivada)

	// Acessando variável pública do próprio pacote main
	fmt.Println("Variável pública do main:", MensagemPublica)

	fmt.Println()

	// ------------------------------------------------------------------------
	// 4. USANDO CONSTANTES DE OUTROS PACOTES
	// ------------------------------------------------------------------------
	fmt.Println("--- 4. CONSTANTES PÚBLICAS ---")

	fmt.Println("Nome do pacote:", auxiliar.NomePacote)
	fmt.Println("Número máximo:", auxiliar.NumeroMaximo)

	fmt.Println()
}

// ============================================================================
// EXPLICAÇÃO: REGRAS DE VISIBILIDADE (PUBLIC vs PRIVATE)
// ============================================================================
//
// Em Go, a visibilidade é controlada pela PRIMEIRA LETRA do nome:
//
// LETRA MAIÚSCULA (A-Z):
// - Função, variável, constante, tipo, etc. são PÚBLICOS (exportados)
// - Podem ser acessados de outros pacotes
// - Exemplos: ImprimirMensagem(), VersaoPacote, Pessoa
//
// LETRA MINÚSCULA (a-z):
// - Função, variável, constante, tipo, etc. são PRIVADOS (não exportados)
// - Só podem ser acessados dentro do mesmo pacote
// - Exemplos: escrever2(), mensagemPrivada, calcularTotal()
//
// ============================================================================
// TIPOS DE VARIÁVEIS: ESCOPO
// ============================================================================
//
// 1. VARIÁVEL LOCAL:
//    - Declarada dentro de uma função
//    - Só existe enquanto a função está executando
//    - Só pode ser acessada dentro da função
//    Exemplo:
//      func exemplo() {
//          x := 10  // variável local
//      }
//
// 2. VARIÁVEL GLOBAL (NÍVEL DE PACOTE):
//    - Declarada fora de qualquer função
//    - Existe durante toda a execução do programa
//    - Se começar com MAIÚSCULA: acessível de outros pacotes
//    - Se começar com minúscula: acessível só dentro do pacote
//    Exemplo:
//      var Total int = 100  // global pública
//      var total int = 100  // global privada
//
// ============================================================================
// ORGANIZAÇÃO DE PACOTES - BOAS PRÁTICAS
// ============================================================================
//
// 1. Um pacote por diretório
// 2. Todos os arquivos .go no mesmo diretório devem ter o mesmo package
// 3. Nome do pacote deve ser curto e descritivo (geralmente igual ao nome da pasta)
// 4. O pacote "main" é especial - sempre contém func main()
// 5. Organize código relacionado no mesmo pacote
//
// Estrutura típica:
//   projeto/
//   ├── go.mod                 (define o módulo)
//   ├── main.go                (pacote main)
//   ├── auxiliar/              (pasta do pacote)
//   │   ├── auxiliar.go        (pacote auxiliar)
//   │   └── auxiliar2.go       (pacote auxiliar - mesmo pacote!)
//   └── outro/
//       └── outro.go           (pacote outro)
//
// ============================================================================
// IMPORTANDO PACOTES
// ============================================================================
//
// 1. PACOTES DA STANDARD LIBRARY:
//    import "fmt"
//    import "strings"
//
// 2. PACOTES LOCAIS (do seu projeto):
//    import "nome-do-modulo/nome-do-pacote"
//    Exemplo: import "modulo/auxiliar"
//
// 3. PACOTES EXTERNOS (de terceiros):
//    import "github.com/usuario/repositorio"
//    Instalar com: go get github.com/usuario/repositorio
//
// 4. MÚLTIPLAS IMPORTAÇÕES:
//    import (
//        "fmt"
//        "strings"
//        "modulo/auxiliar"
//    )
//
// 5. ALIAS DE IMPORTAÇÃO:
//    import aux "modulo/auxiliar"
//    // Agora usa: aux.ImprimirMensagem()
//
// 6. IMPORTAÇÃO APENAS PARA SIDE-EFFECTS:
//    import _ "github.com/lib/pq"
//    // Executa apenas o init() do pacote
//
// ============================================================================
