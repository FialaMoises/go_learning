package main

import "fmt"

// ============================================================================
// DEFINIÇÃO DE STRUCTS
// ============================================================================
// Struct é uma coleção de campos (fields) que permite agrupar dados relacionados
// Equivalente a classes em outras linguagens, mas sem herança

// Struct básica - campos são privados (começam com letra minúscula)
type usuario struct {
	nome   string
	idade  uint8
	altura float64
}

// Struct com campos públicos (começam com letra MAIÚSCULA)
// Campos públicos podem ser acessados de outros pacotes
type Pessoa struct {
	Nome      string
	Idade     int
	Email     string
	Ativo     bool
}

// Struct com diferentes tipos de dados
type Produto struct {
	ID          int
	Nome        string
	Preco       float64
	EmEstoque   bool
	Categorias  []string  // slice de strings
	Dimensoes   Dimensao  // struct aninhada
}

// Struct aninhada (nested struct)
type Dimensao struct {
	Largura float64
	Altura  float64
	Peso    float64
}

// Struct com tags (útil para JSON, banco de dados, etc)
type Cliente struct {
	ID    int    `json:"id" db:"client_id"`
	Nome  string `json:"nome" db:"client_name"`
	Email string `json:"email" db:"client_email"`
}

// Struct vazia (ocupa 0 bytes de memória)
type Vazio struct{}

// ============================================================================
// MÉTODOS DE STRUCT
// ============================================================================
// Métodos são funções associadas a um tipo específico

// Método com receiver por valor (não modifica o original)
func (p Pessoa) ExibirInfo() string {
	return fmt.Sprintf("%s tem %d anos", p.Nome, p.Idade)
}

// Método com receiver por ponteiro (pode modificar o original)
func (p *Pessoa) FazerAniversario() {
	p.Idade++
}

// Método que retorna múltiplos valores
func (p Produto) CalcularDesconto(percentual float64) (float64, string) {
	desconto := p.Preco * (percentual / 100)
	precoFinal := p.Preco - desconto
	mensagem := fmt.Sprintf("Desconto de %.0f%% aplicado", percentual)
	return precoFinal, mensagem
}

func main() {
	fmt.Println("=== GUIA COMPLETO DE STRUCTS EM GO ===\n")

	// ========================================================================
	// 1. CRIANDO E INICIALIZANDO STRUCTS
	// ========================================================================
	fmt.Println("--- 1. FORMAS DE CRIAR STRUCTS ---")

	// FORMA 1: Declaração e atribuição campo por campo
	var u1 usuario
	u1.nome = "João"
	u1.idade = 30
	u1.altura = 1.75
	fmt.Printf("Forma 1 - %s, %d anos, %.2fm\n", u1.nome, u1.idade, u1.altura)

	// FORMA 2: Inicialização com valores nomeados (recomendado)
	u2 := usuario{
		nome:   "Maria",
		idade:  25,
		altura: 1.68,
	}
	fmt.Printf("Forma 2 - %s, %d anos, %.2fm\n", u2.nome, u2.idade, u2.altura)

	// FORMA 3: Inicialização sem nomear campos (ordem importa!)
	// Não recomendado - menos legível e frágil
	u3 := usuario{"Pedro", 35, 1.80}
	fmt.Printf("Forma 3 - %s, %d anos, %.2fm\n", u3.nome, u3.idade, u3.altura)

	// FORMA 4: Inicialização parcial (campos não especificados ficam com valor zero)
	u4 := usuario{
		nome: "Ana",
		// idade e altura terão valores zero (0 e 0.0)
	}
	fmt.Printf("Forma 4 - %s, %d anos, %.2fm\n", u4.nome, u4.idade, u4.altura)

	// FORMA 5: Valor zero de struct (todos os campos com valor zero)
	var u5 usuario // string="", uint8=0, float64=0.0
	fmt.Printf("Forma 5 - '%s', %d anos, %.2fm\n", u5.nome, u5.idade, u5.altura)

	fmt.Println()

	// ========================================================================
	// 2. PONTEIROS PARA STRUCTS
	// ========================================================================
	fmt.Println("--- 2. PONTEIROS PARA STRUCTS ---")

	// Criando ponteiro para struct
	p1 := &Pessoa{
		Nome:  "Carlos",
		Idade: 28,
		Email: "carlos@email.com",
		Ativo: true,
	}
	fmt.Printf("Ponteiro: %s, %d anos\n", p1.Nome, p1.Idade)
	// Go permite acessar campos através do ponteiro sem desreferenciar (*)

	// Modificando através do ponteiro
	p1.Idade = 29
	fmt.Printf("Após modificação: %s, %d anos\n", p1.Nome, p1.Idade)

	// Comparação: valor vs ponteiro
	p2 := Pessoa{Nome: "Rita", Idade: 30}
	p3 := &p2 // p3 aponta para p2

	p3.Nome = "Rita Silva" // Modifica p2 através do ponteiro
	fmt.Printf("p2 após modificação via p3: %s\n", p2.Nome)

	fmt.Println()

	// ========================================================================
	// 3. STRUCTS ANINHADAS
	// ========================================================================
	fmt.Println("--- 3. STRUCTS ANINHADAS ---")

	produto := Produto{
		ID:         1,
		Nome:       "Notebook",
		Preco:      3500.00,
		EmEstoque:  true,
		Categorias: []string{"Eletrônicos", "Informática"},
		Dimensoes: Dimensao{
			Largura: 35.5,
			Altura:  2.5,
			Peso:    1.8,
		},
	}

	fmt.Printf("Produto: %s (ID: %d)\n", produto.Nome, produto.ID)
	fmt.Printf("Preço: R$ %.2f\n", produto.Preco)
	fmt.Printf("Dimensões: %.1fcm x %.1fcm, %.1fkg\n",
		produto.Dimensoes.Largura,
		produto.Dimensoes.Altura,
		produto.Dimensoes.Peso)
	fmt.Printf("Categorias: %v\n", produto.Categorias)

	fmt.Println()

	// ========================================================================
	// 4. STRUCT ANÔNIMA (Anonymous Struct)
	// ========================================================================
	fmt.Println("--- 4. STRUCT ANÔNIMA ---")

	// Útil para dados temporários que não serão reutilizados
	config := struct {
		Host string
		Port int
		SSL  bool
	}{
		Host: "localhost",
		Port: 8080,
		SSL:  false,
	}
	fmt.Printf("Servidor: %s:%d (SSL: %t)\n", config.Host, config.Port, config.SSL)

	fmt.Println()

	// ========================================================================
	// 5. MÉTODOS DE STRUCT
	// ========================================================================
	fmt.Println("--- 5. MÉTODOS DE STRUCT ---")

	pessoa := Pessoa{
		Nome:  "Lucas",
		Idade: 22,
		Email: "lucas@email.com",
		Ativo: true,
	}

	// Chamando método com receiver por valor
	info := pessoa.ExibirInfo()
	fmt.Println(info)

	// Chamando método com receiver por ponteiro
	fmt.Printf("Idade antes: %d\n", pessoa.Idade)
	pessoa.FazerAniversario()
	fmt.Printf("Idade depois: %d\n", pessoa.Idade)

	// Método que retorna múltiplos valores
	precoFinal, msg := produto.CalcularDesconto(10)
	fmt.Printf("%s - Preço final: R$ %.2f\n", msg, precoFinal)

	fmt.Println()

	// ========================================================================
	// 6. COMPARAÇÃO DE STRUCTS
	// ========================================================================
	fmt.Println("--- 6. COMPARAÇÃO DE STRUCTS ---")

	p4 := Pessoa{Nome: "João", Idade: 30, Email: "joao@email.com", Ativo: true}
	p5 := Pessoa{Nome: "João", Idade: 30, Email: "joao@email.com", Ativo: true}
	p6 := Pessoa{Nome: "Maria", Idade: 30, Email: "maria@email.com", Ativo: true}

	// Structs podem ser comparados com == se todos os campos forem comparáveis
	fmt.Printf("p4 == p5: %t\n", p4 == p5)
	fmt.Printf("p4 == p6: %t\n", p4 == p6)

	// ATENÇÃO: Structs com slices, maps ou funções NÃO podem ser comparados com ==
	// produto1 == produto2 // ERRO! Produto contém slice (Categorias)

	fmt.Println()

	// ========================================================================
	// 7. COMPOSIÇÃO (EMBEDDING)
	// ========================================================================
	fmt.Println("--- 7. COMPOSIÇÃO / EMBEDDING ---")

	// Em Go não há herança, mas há composição (embedding)
	type Endereco struct {
		Rua    string
		Cidade string
		Estado string
	}

	type Funcionario struct {
		Pessoa   // embedding - Funcionario "herda" campos de Pessoa
		Endereco // embedding - Funcionario "herda" campos de Endereco
		Cargo    string
		Salario  float64
	}

	func1 := Funcionario{
		Pessoa: Pessoa{
			Nome:  "Sandra",
			Idade: 32,
			Email: "sandra@empresa.com",
			Ativo: true,
		},
		Endereco: Endereco{
			Rua:    "Av. Principal, 100",
			Cidade: "São Paulo",
			Estado: "SP",
		},
		Cargo:   "Desenvolvedora",
		Salario: 8000.00,
	}

	// Acesso direto aos campos "herdados"
	fmt.Printf("Funcionário: %s\n", func1.Nome) // de Pessoa
	fmt.Printf("Cargo: %s\n", func1.Cargo)
	fmt.Printf("Cidade: %s\n", func1.Cidade) // de Endereco

	// Também pode acessar através do tipo embedding
	fmt.Printf("Email: %s\n", func1.Pessoa.Email)

	// Métodos do tipo embedding também são acessíveis
	fmt.Println(func1.ExibirInfo()) // método de Pessoa

	fmt.Println()

	// ========================================================================
	// 8. STRUCT COMO PARÂMETRO DE FUNÇÃO
	// ========================================================================
	fmt.Println("--- 8. STRUCT COMO PARÂMETRO ---")

	// Passagem por valor (cria cópia)
	aumentarIdadeValor := func(p Pessoa) {
		p.Idade += 10
		fmt.Printf("  Dentro da função (valor): %d\n", p.Idade)
	}

	// Passagem por ponteiro (modifica original)
	aumentarIdadePonteiro := func(p *Pessoa) {
		p.Idade += 10
		fmt.Printf("  Dentro da função (ponteiro): %d\n", p.Idade)
	}

	teste := Pessoa{Nome: "Teste", Idade: 20}

	fmt.Printf("Antes: %d\n", teste.Idade)
	aumentarIdadeValor(teste)
	fmt.Printf("Depois de passar por valor: %d (não mudou!)\n", teste.Idade)

	aumentarIdadePonteiro(&teste)
	fmt.Printf("Depois de passar por ponteiro: %d (mudou!)\n", teste.Idade)

	fmt.Println()

	// ========================================================================
	// 9. STRUCT VAZIA E TAMANHO
	// ========================================================================
	fmt.Println("--- 9. STRUCT VAZIA ---")

	// Struct vazia não ocupa memória (0 bytes)
	// Útil para criar sets ou sinalização em channels
	type Conjunto map[string]Vazio

	conjunto := make(Conjunto)
	conjunto["item1"] = Vazio{}
	conjunto["item2"] = Vazio{}

	fmt.Printf("Conjunto contém 'item1': %t\n", func() bool {
		_, existe := conjunto["item1"]
		return existe
	}())

	fmt.Println()

	// ========================================================================
	// 10. CONSTRUTOR (FACTORY FUNCTION)
	// ========================================================================
	fmt.Println("--- 10. FUNÇÃO CONSTRUTORA ---")

	// Go não tem construtores, mas podemos criar factory functions
	NovaPessoa := func(nome string, idade int) *Pessoa {
		return &Pessoa{
			Nome:  nome,
			Idade: idade,
			Ativo: true, // valor padrão
		}
	}

	p7 := NovaPessoa("Roberto", 45)
	fmt.Printf("Nova pessoa: %s, %d anos, Ativo: %t\n", p7.Nome, p7.Idade, p7.Ativo)

	fmt.Println()

	// ========================================================================
	// OBSERVAÇÕES IMPORTANTES
	// ========================================================================
	fmt.Println("--- OBSERVAÇÕES IMPORTANTES ---")
	fmt.Println("1. Campos com letra MINÚSCULA são privados (só dentro do pacote)")
	fmt.Println("2. Campos com letra MAIÚSCULA são públicos (acessíveis de outros pacotes)")
	fmt.Println("3. Structs são tipos de VALOR (não referência)")
	fmt.Println("4. Use ponteiros quando quiser modificar a struct original")
	fmt.Println("5. Structs com slices/maps NÃO podem ser comparados com ==")
	fmt.Println("6. Go usa COMPOSIÇÃO ao invés de herança (embedding)")
	fmt.Println("7. Métodos podem ter receiver por VALOR ou PONTEIRO")
	fmt.Println("8. Struct vazia (struct{}) ocupa 0 bytes")
}
