# 🚀 Go Learning - Guia Completo de Estudos

Repositório dedicado ao aprendizado da linguagem Go (Golang), contendo guias didáticos, exemplos práticos e exercícios organizados por tópicos.

## 📖 Sobre

Este repositório documenta minha jornada de aprendizado em Go, desde conceitos básicos até tópicos avançados. Cada pasta contém exemplos de código comentados e explicações detalhadas em português.

## 🎯 Objetivo

- Aprender Go de forma estruturada e progressiva
- Criar material de referência para consulta futura
- Compartilhar conhecimento com a comunidade
- Praticar com exemplos do mundo real

## 📚 Conteúdo

### 📦 Fundamentos

#### 1. [Pacotes](./1-pacotes)
- Organização de código em Go
- Importação de pacotes (local, standard library, externos)
- Visibilidade (público vs privado)
- Múltiplos arquivos no mesmo pacote
- **Conceitos:** `package`, `import`, exportação

#### 2. [Variáveis](./2-variaveis)
- Declaração de variáveis (`var`, `:=`)
- Tipos de dados básicos
- Escopo de variáveis
- Constantes
- **Conceitos:** inferência de tipos, zero values

#### 3. [Tipos de Dados](./3-tipos-de-dados)
- Tipos numéricos (int, float, complex)
- Strings e runes
- Booleanos
- Conversão de tipos
- **Conceitos:** tipos primitivos, type casting

#### 4. [Funções](./4-funcoes)
- Declaração e chamada de funções
- Parâmetros e retornos
- Múltiplos retornos
- Funções como valores
- **Conceitos:** first-class functions

#### 5. [Operadores](./5-operadores)
- Aritméticos (+, -, *, /, %)
- Relacionais (==, !=, <, >, <=, >=)
- Lógicos (&&, ||, !)
- Bitwise (&, |, ^, <<, >>)
- Incremento/Decremento (++, --)
- **Conceitos:** precedência, operador ternário (não existe!)

### 🏗️ Estruturas de Dados

#### 6. [Structs](./6-structs)
- Definição e inicialização
- Campos e métodos
- Ponteiros para structs
- Struct anônima
- Composição vs herança
- **Conceitos:** tipos customizados, value vs reference

#### 7. [Herança (Composição/Embedding)](./7-heranca(nao-é-heranca))
- Embedding de structs
- "Herança" através de composição
- Múltiplos embeddings
- Promoção de campos e métodos
- **Conceitos:** composition over inheritance

#### 8. [Arrays e Slices](./8-array-e-slices.go)
- Arrays (tamanho fixo)
- Slices (tamanho dinâmico)
- Operações: append, copy, slicing
- Length vs Capacity
- **Conceitos:** value type vs reference type

#### 9. [Ponteiros](./9-ponteiros)
- Operadores & (address) e * (dereference)
- Passagem por valor vs ponteiro
- Ponteiros com structs
- `new()` vs `&`
- **Conceitos:** memória, referências

#### 10. [Arrays Internos](./10-arrays-internos)
- Como slices funcionam internamente
- Array subjacente (underlying array)
- Compartilhamento de memória
- Append e realocação
- **Conceitos:** performance, memory leaks

#### 11. [Maps](./11-maps)
- Declaração e inicialização
- Operações básicas (adicionar, acessar, deletar)
- Verificação de existência
- Iteração (ordem aleatória!)
- Maps como sets
- **Conceitos:** hash tables, key-value pairs

### 🔄 Controle de Fluxo

#### 12. [Estruturas de Controle (If/Else)](./12-estruturas-de-controle)
- If, else, else if
- If com declaração
- Operadores de comparação
- Operadores lógicos
- **Conceitos:** sem parênteses, chaves obrigatórias

#### 13. [Switch](./13-switch)
- Switch básico
- Múltiplos valores por case
- Switch sem expressão
- Type switch
- Fallthrough
- **Conceitos:** sem break automático

#### 14. [Loops](./14-Loops)
- For tradicional
- For como while
- For infinito
- For range (arrays, slices, maps, strings)
- Break, continue, labels
- **Conceitos:** Go tem APENAS for

### 🔧 Funções Avançadas

#### 15. [Funções com Retorno Nomeado](./15-funcoes-com-retorno-nomeado)
- Named returns
- Naked return
- Defer com retorno nomeado
- **Conceitos:** documentação, legibilidade

#### 16. [Funções Variádicas](./16-funcao-variaticas)
- Parâmetros variádicos (`...tipo`)
- Desempacotar slices
- **Conceitos:** número variável de argumentos

#### 17. [Funções Anônimas](./17-funcoes-anonimas)
- Lambdas
- IIFE (Immediately Invoked Function Expression)
- Closures
- Funções como parâmetros
- **Conceitos:** first-class functions, callbacks

#### 18. [Funções Recursivas](./18-funcoes-recursivas)
- Recursão básica
- Condição de parada
- Exemplos: fatorial, fibonacci
- **Conceitos:** stack, base case

#### 19. [Defer](./19-defer)
- Adiar execução
- Ordem de execução (LIFO)
- Limpeza de recursos
- **Conceitos:** defer, panic, recover

#### 20. [Panic e Recover](./20-panic-e-recover)
- Tratamento de erros excepcionais
- Panic vs errors
- Recover de panics
- **Conceitos:** error handling

#### 21. [Closure](./21-closure)
- Captura de variáveis
- Estado privado
- Factory functions
- **Conceitos:** escopo léxico

#### 22. [Funções com Ponteiros](./22-funcoes-com-ponteiros)
- Receiver por valor vs ponteiro
- Modificar valores originais
- **Conceitos:** mutabilidade

#### 23. [Função Init](./23-funcao-init)
- Inicialização automática
- Execução antes da main
- Múltiplas funções init
- **Conceitos:** lifecycle

### 🎨 Programação Orientada a Objetos

#### 24. [Métodos](./24-metodos)
- Métodos em structs
- Receiver por valor
- Receiver por ponteiro
- **Conceitos:** OOP em Go

#### 25. [Interfaces](./25-interfaces)
- Definição de interfaces
- Implementação implícita
- Polimorfismo
- Composição de interfaces
- **Conceitos:** duck typing, contratos

#### 26. [Interfaces como Tipo Genérico](./26-interfaces-tipo-generico)
- `interface{}` e `any`
- Type assertion
- Type switch
- **Conceitos:** type safety, generics

## 🛠️ Como Usar

### Pré-requisitos

- Go 1.18+ instalado ([Download](https://golang.org/dl/))
- Editor de código (VS Code, GoLand, etc.)

### Executando os Exemplos

```bash
# Clone o repositório
git clone <seu-repositorio>
cd go_learning

# Entre em qualquer pasta de exemplo
cd 1-pacotes

# Execute o código
go run main.go
```

### Explorando o Código

Cada pasta contém:
- 📄 Arquivo `.go` com código comentado
- 💡 Explicações detalhadas dos conceitos
- ✅ Exemplos práticos funcionais
- 📝 Resumos e boas práticas

## 📖 Recursos Adicionados

### Características dos Guias

✅ **Didáticos** - Explicações passo a passo
✅ **Comentados** - Código abundantemente comentado
✅ **Práticos** - Exemplos que você pode executar
✅ **Completos** - 10+ seções por tópico
✅ **Em Português** - Todo conteúdo em PT-BR

### Padrão de Cada Arquivo

```go
// ============================================================================
// TÍTULO DO TÓPICO
// ============================================================================
// Introdução e explicação do conceito
// Por que é importante
// Quando usar

func main() {
    // Exemplos organizados em seções
    // 1. Básico
    // 2. Intermediário
    // 3. Avançado
    // ...
    // 10. Boas práticas
}

// ============================================================================
// RESUMO
// ============================================================================
// Referência rápida
// Sintaxe
// Quando usar/evitar
```

## 🎓 Recursos de Aprendizado

### Documentação Oficial
- [Go.dev](https://go.dev/)
- [Go Documentation](https://go.dev/doc/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go by Example](https://gobyexample.com/)

### Livros Recomendados
- "The Go Programming Language" - Alan Donovan & Brian Kernighan
- "Learning Go" - Jon Bodner
- "Concurrency in Go" - Katherine Cox-Buday

### Comunidades
- [Go Forum](https://forum.golangbridge.org/)
- [r/golang](https://reddit.com/r/golang)
- [Gophers Slack](https://gophers.slack.com/)

## 🗺️ Roadmap de Estudos

### ✅ Concluído
- [x] Fundamentos da linguagem
- [x] Estruturas de dados básicas
- [x] Controle de fluxo
- [x] Funções e closures
- [x] Structs e interfaces

### 🚧 Em Progresso
- [ ] Concorrência (Goroutines e Channels)
- [ ] Testes e Benchmarks
- [ ] Context e Cancelamento
- [ ] Módulos e Dependências

### 📅 Próximos Passos
- [ ] HTTP e REST APIs
- [ ] Banco de Dados
- [ ] gRPC
- [ ] Microserviços
- [ ] Deploy e Produção

## 💡 Dicas de Estudo

1. **Pratique diariamente** - Mesmo que por 30 minutos
2. **Escreva código** - Não apenas leia
3. **Resolva problemas** - Use [Exercism](https://exercism.org/tracks/go) ou [LeetCode](https://leetcode.com/)
4. **Leia código de outros** - Explore projetos open source
5. **Construa projetos** - Aplique o conhecimento em projetos reais

## 🤝 Contribuindo

Sugestões, correções e melhorias são bem-vindas! Sinta-se à vontade para:

1. Abrir uma issue
2. Propor melhorias
3. Compartilhar feedback

## 📝 Notas

- Todo código está em português para facilitar o aprendizado
- Exemplos são simples e focados no conceito
- Prioriza clareza sobre performance
- Segue convenções e boas práticas do Go

## 📜 Licença

Este projeto está sob a licença MIT. Sinta-se livre para usar como referência nos seus estudos.

## 🙏 Agradecimentos

- Comunidade Go pela excelente documentação
- Todos os recursos e tutoriais que consultei
- Você, por estar aprendendo Go!

---

**Feito com ❤️ e muito ☕ enquanto aprendendo Go**

*Última atualização: Março 2026*