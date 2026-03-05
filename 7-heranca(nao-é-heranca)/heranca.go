package main

import "fmt"

// ============================================================================
// "HERANÇA" EM GO - NA VERDADE É COMPOSIÇÃO/EMBEDDING
// ============================================================================
// Go NÃO tem herança tradicional como em Java, C++, Python, etc.
// Em vez disso, Go usa COMPOSIÇÃO através de EMBEDDING (incorporação).
//
// Por que Go não tem herança?
// - Simplicidade: Evita hierarquias complexas de classes
// - Flexibilidade: Composição é mais flexível que herança
// - Clareza: Fica explícito de onde vem cada comportamento
//
// Como "simular" herança? Usando EMBEDDING!
// ============================================================================

// ============================================================================
// EXEMPLO 1: EMBEDDING BÁSICO
// ============================================================================

// Pessoa é a struct "base" (equivalente à classe pai)
type Pessoa struct {
	Nome      string
	Idade     int
	Documento string
}

// Métodos da struct Pessoa
func (p Pessoa) Apresentar() string {
	return fmt.Sprintf("Olá, meu nome é %s e tenho %d anos", p.Nome, p.Idade)
}

func (p Pessoa) ObterDocumento() string {
	return fmt.Sprintf("Documento: %s", p.Documento)
}

// Funcionario "herda" de Pessoa usando EMBEDDING (sem nome de campo)
// Ao não dar nome ao campo Pessoa, os campos de Pessoa são "promovidos"
type Funcionario struct {
	Pessoa  // ← EMBEDDING: sem nome de campo!
	Cargo   string
	Salario float64
}

// Métodos específicos de Funcionario
func (f Funcionario) Trabalhar() string {
	return fmt.Sprintf("%s está trabalhando como %s", f.Nome, f.Cargo)
}

func (f Funcionario) ExibirSalario() string {
	return fmt.Sprintf("Salário: R$ %.2f", f.Salario)
}

// Método que "sobrescreve" (override) o método de Pessoa
func (f Funcionario) Apresentar() string {
	return fmt.Sprintf("Olá, sou %s, %s da empresa", f.Nome, f.Cargo)
}

// ============================================================================
// EXEMPLO 2: EMBEDDING COM NOME DE CAMPO (Composição Explícita)
// ============================================================================

// Estudante usa composição EXPLÍCITA (com nome de campo)
type Estudante struct {
	DadosPessoais Pessoa // ← COM nome de campo
	Curso         string
	Matricula     int
}

// ============================================================================
// EXEMPLO 3: MÚLTIPLOS EMBEDDINGS (Herança Múltipla simulada)
// ============================================================================

type Endereco struct {
	Rua    string
	Cidade string
	Estado string
}

func (e Endereco) EnderecoCompleto() string {
	return fmt.Sprintf("%s, %s - %s", e.Rua, e.Cidade, e.Estado)
}

type Contato struct {
	Email    string
	Telefone string
}

func (c Contato) Ligar() string {
	return fmt.Sprintf("Ligando para %s...", c.Telefone)
}

// Cliente "herda" de múltiplas structs (herança múltipla simulada)
type Cliente struct {
	Pessoa   // embedding 1
	Endereco // embedding 2
	Contato  // embedding 3
	Codigo   int
	Ativo    bool
}

// ============================================================================
// EXEMPLO 4: INTERFACES E POLIMORFISMO
// ============================================================================

// Interface para definir comportamento comum
type Trabalhador interface {
	Trabalhar() string
	ObterCargo() string
}

// Gerente também "herda" de Pessoa
type Gerente struct {
	Pessoa
	Cargo        string
	Departamento string
	Subordinados int
}

func (g Gerente) Trabalhar() string {
	return fmt.Sprintf("%s gerencia o departamento de %s", g.Nome, g.Departamento)
}

func (g Gerente) ObterCargo() string {
	return g.Cargo
}

func (f Funcionario) ObterCargo() string {
	return f.Cargo
}

// Função que aceita qualquer tipo que implemente Trabalhador
func DescreverTrabalho(t Trabalhador) {
	fmt.Println(t.Trabalhar())
	fmt.Printf("Cargo: %s\n", t.ObterCargo())
}

// ============================================================================
// EXEMPLO 5: PONTEIROS COM EMBEDDING
// ============================================================================

type Veiculo struct {
	Marca  string
	Modelo string
	Ano    int
}

func (v *Veiculo) Dirigir() {
	fmt.Printf("Dirigindo %s %s %d\n", v.Marca, v.Modelo, v.Ano)
}

type Carro struct {
	*Veiculo // embedding de PONTEIRO
	Portas   int
}

// ============================================================================
// FUNÇÃO MAIN - DEMONSTRAÇÕES
// ============================================================================

func main() {
	fmt.Println("=== 'HERANÇA' EM GO - COMPOSIÇÃO/EMBEDDING ===\n")

	// ========================================================================
	// 1. EMBEDDING BÁSICO
	// ========================================================================
	fmt.Println("--- 1. EMBEDDING BÁSICO ---")

	func1 := Funcionario{
		Pessoa: Pessoa{
			Nome:      "Maria Silva",
			Idade:     28,
			Documento: "123.456.789-00",
		},
		Cargo:   "Desenvolvedora",
		Salario: 8000.00,
	}

	// Acesso direto aos campos "herdados" de Pessoa
	fmt.Println("Nome:", func1.Nome)   // acesso direto!
	fmt.Println("Idade:", func1.Idade) // acesso direto!
	fmt.Println("Cargo:", func1.Cargo)

	// Também pode acessar explicitamente
	fmt.Println("Documento:", func1.Pessoa.Documento)

	// Chamando métodos "herdados"
	fmt.Println(func1.ObterDocumento()) // método de Pessoa

	// Chamando métodos próprios
	fmt.Println(func1.Trabalhar())
	fmt.Println(func1.ExibirSalario())

	// Método sobrescrito (override)
	fmt.Println("Apresentação (Funcionario):", func1.Apresentar())
	fmt.Println("Apresentação (Pessoa):", func1.Pessoa.Apresentar())

	fmt.Println()

	// ========================================================================
	// 2. COMPOSIÇÃO EXPLÍCITA (COM NOME DE CAMPO)
	// ========================================================================
	fmt.Println("--- 2. COMPOSIÇÃO EXPLÍCITA ---")

	estudante := Estudante{
		DadosPessoais: Pessoa{
			Nome:      "João Santos",
			Idade:     20,
			Documento: "987.654.321-00",
		},
		Curso:     "Engenharia de Software",
		Matricula: 20241234,
	}

	// Com nome de campo, PRECISA acessar explicitamente
	fmt.Println("Nome:", estudante.DadosPessoais.Nome) // não pode: estudante.Nome
	fmt.Println("Curso:", estudante.Curso)
	fmt.Println("Matrícula:", estudante.Matricula)

	// Métodos também precisam ser acessados explicitamente
	fmt.Println(estudante.DadosPessoais.Apresentar())

	fmt.Println()

	// ========================================================================
	// 3. MÚLTIPLOS EMBEDDINGS (Herança Múltipla Simulada)
	// ========================================================================
	fmt.Println("--- 3. MÚLTIPLOS EMBEDDINGS ---")

	cliente := Cliente{
		Pessoa: Pessoa{
			Nome:      "Carlos Oliveira",
			Idade:     35,
			Documento: "111.222.333-44",
		},
		Endereco: Endereco{
			Rua:    "Rua das Flores, 123",
			Cidade: "São Paulo",
			Estado: "SP",
		},
		Contato: Contato{
			Email:    "carlos@email.com",
			Telefone: "(11) 98765-4321",
		},
		Codigo: 1001,
		Ativo:  true,
	}

	// Acessando campos de TRÊS structs diferentes!
	fmt.Println("Nome:", cliente.Nome)     // de Pessoa
	fmt.Println("Cidade:", cliente.Cidade) // de Endereco
	fmt.Println("Email:", cliente.Email)   // de Contato
	fmt.Println("Código:", cliente.Codigo) // do próprio Cliente

	// Chamando métodos "herdados" de diferentes structs
	fmt.Println(cliente.Apresentar())       // de Pessoa
	fmt.Println(cliente.EnderecoCompleto()) // de Endereco
	fmt.Println(cliente.Ligar())            // de Contato

	fmt.Println()

	// ========================================================================
	// 4. POLIMORFISMO COM INTERFACES
	// ========================================================================
	fmt.Println("--- 4. POLIMORFISMO COM INTERFACES ---")

	func2 := Funcionario{
		Pessoa: Pessoa{
			Nome:  "Ana Costa",
			Idade: 30,
		},
		Cargo:   "Analista",
		Salario: 6000.00,
	}

	gerente := Gerente{
		Pessoa: Pessoa{
			Nome:  "Roberto Lima",
			Idade: 45,
		},
		Cargo:        "Gerente de TI",
		Departamento: "Tecnologia",
		Subordinados: 15,
	}

	// Ambos implementam a interface Trabalhador
	fmt.Println("Funcionário:")
	DescreverTrabalho(func2)

	fmt.Println("\nGerente:")
	DescreverTrabalho(gerente)

	fmt.Println()

	// ========================================================================
	// 5. EMBEDDING DE PONTEIROS
	// ========================================================================
	fmt.Println("--- 5. EMBEDDING DE PONTEIROS ---")

	veiculo := &Veiculo{
		Marca:  "Toyota",
		Modelo: "Corolla",
		Ano:    2023,
	}

	carro := Carro{
		Veiculo: veiculo,
		Portas:  4,
	}

	fmt.Printf("Carro: %s %s (%d portas)\n", carro.Marca, carro.Modelo, carro.Portas)
	carro.Dirigir() // método do Veiculo

	// Modificando através do ponteiro
	carro.Ano = 2024
	fmt.Printf("Ano atualizado: %d\n", veiculo.Ano)

	fmt.Println()

	// ========================================================================
	// 6. COMPARAÇÃO: EMBEDDING vs COMPOSIÇÃO EXPLÍCITA
	// ========================================================================
	fmt.Println("--- 6. EMBEDDING vs COMPOSIÇÃO EXPLÍCITA ---")

	// EMBEDDING (sem nome)
	func3 := Funcionario{
		Pessoa: Pessoa{Nome: "Pedro", Idade: 25},
		Cargo:  "Estagiário",
	}
	fmt.Println("Embedding - Acesso direto:", func3.Nome) // ✅ acesso direto

	// COMPOSIÇÃO EXPLÍCITA (com nome)
	est := Estudante{
		DadosPessoais: Pessoa{Nome: "Lucas", Idade: 19},
		Curso:         "Medicina",
	}
	fmt.Println("Composição - Acesso explícito:", est.DadosPessoais.Nome) // precisa especificar
	// est.Nome // ❌ ERRO! Não compila

	fmt.Println()
}

// ============================================================================
// RESUMO: EMBEDDING vs HERANÇA TRADICIONAL
// ============================================================================
//
// HERANÇA TRADICIONAL (Java, C++):
// - Classe filha "extends" classe pai
// - Hierarquia rígida: A → B → C
// - "is-a" relationship (Cachorro É UM Animal)
// - Sobrescrita de métodos virtual/override
// - Acesso a protected/private
//
// EMBEDDING EM GO:
// - Struct incorpora outra struct
// - Estrutura flexível e horizontal
// - "has-a" relationship (Funcionario TEM Pessoa)
// - "Sobrescrita" por shadowing (nome igual tem prioridade)
// - Só acessa campos/métodos públicos (maiúsculos)
//
// ============================================================================
// QUANDO USAR CADA ABORDAGEM?
// ============================================================================
//
// EMBEDDING (sem nome de campo):
// ✅ Quando quer promover campos/métodos automaticamente
// ✅ Simular herança de forma conveniente
// ✅ Evitar código repetitivo
// Exemplo: type Admin struct { User; ... }
//
// COMPOSIÇÃO EXPLÍCITA (com nome de campo):
// ✅ Quando quer deixar explícita a relação
// ✅ Evitar ambiguidade entre múltiplos embeddings
// ✅ Documentar melhor a intenção
// Exemplo: type Order struct { Customer User; ... }
//
// ============================================================================
// VANTAGENS DO EMBEDDING/COMPOSIÇÃO:
// ============================================================================
//
// 1. SIMPLICIDADE
//    - Não há hierarquias complexas de 5+ níveis
//    - Fácil entender de onde vem cada comportamento
//
// 2. FLEXIBILIDADE
//    - Pode "herdar" de múltiplas structs sem conflitos
//    - Composição é mais flexível que herança rígida
//
// 3. EXPLÍCITO
//    - Fica claro o que está sendo reusado
//    - Não há "magic" de herança profunda
//
// 4. INTERFACE-BASED
//    - Polimorfismo via interfaces, não herança
//    - Mais flexível: qualquer tipo pode implementar
//
// ============================================================================
// DESVANTAGENS / LIMITAÇÕES:
// ============================================================================
//
// 1. Não há polimorfismo automático
//    - Funcionario não é do tipo Pessoa
//    - Precisa usar interfaces para polimorfismo
//
// 2. Não há protected
//    - Só público (maiúscula) ou privado (minúscula)
//    - Não tem nível intermediário
//
// 3. "Sobrescrita" não é dinâmica
//    - Shadowing de métodos é estático, não virtual
//    - func.Pessoa.Apresentar() vs func.Apresentar()
//
// 4. Pode haver ambiguidade
//    - Se dois embeddings têm campo com mesmo nome
//    - Precisa especificar qual usar
//
// ============================================================================
// PADRÕES COMUNS EM GO:
// ============================================================================
//
// 1. EMBEDDING para comportamento compartilhado:
//    type BaseModel struct { ID, CreatedAt, UpdatedAt }
//    type User struct { BaseModel; Name string }
//
// 2. INTERFACES para polimorfismo:
//    type Reader interface { Read() }
//    Qualquer tipo com Read() é um Reader
//
// 3. COMPOSIÇÃO para "has-a":
//    type Car struct { Engine Engine; Wheels []Wheel }
//
// 4. SMALL INTERFACES:
//    Muitas interfaces pequenas > poucas grandes
//    io.Reader, io.Writer, etc.
//
// ============================================================================
