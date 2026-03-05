package main

import "fmt"

// ============================================
// TIPOS DE DADOS CUSTOMIZADOS (Structs e Interfaces)
// ============================================

// Interface - define um contrato que outros tipos devem implementar
type Forma interface {
	Area() float64
}

// Struct - tipo composto que agrupa campos relacionados
type Retangulo struct {
	largura, altura float64
}

// Método - função associada a um tipo struct
func (r Retangulo) Area() float64 {
	return r.largura * r.altura
}

func main() {
	fmt.Println("=== TIPOS DE DADOS EM GO ===\n")

	// ============================================
	// 1. TIPOS NUMÉRICOS INTEIROS
	// ============================================
	fmt.Println("--- 1. TIPOS NUMÉRICOS INTEIROS ---")

	// int - tamanho depende da arquitetura (32 ou 64 bits)
	var inteiro int = 42
	fmt.Printf("int: %d (tipo padrão para inteiros)\n", inteiro)

	// int8, int16, int32, int64 - inteiros com sinal de tamanho fixo
	var int8Exemplo int8 = 127       // -128 a 127
	var int16Exemplo int16 = 32767   // -32768 a 32767
	var int32Exemplo int32 = 2147483647
	var int64Exemplo int64 = 9223372036854775807
	fmt.Printf("int8: %d, int16: %d, int32: %d, int64: %d\n",
		int8Exemplo, int16Exemplo, int32Exemplo, int64Exemplo)

	// uint - inteiros sem sinal (apenas valores positivos)
	var uint8Exemplo uint8 = 255    // 0 a 255
	var uint16Exemplo uint16 = 65535
	var uint32Exemplo uint32 = 4294967295
	fmt.Printf("uint8: %d, uint16: %d, uint32: %d\n",
		uint8Exemplo, uint16Exemplo, uint32Exemplo)

	// Inferência de tipo - Go deduz automaticamente o tipo
	numero := 100 // Go infere como int
	fmt.Printf("Inferência de tipo: %d (tipo: int)\n\n", numero)

	// ============================================
	// 2. TIPOS NUMÉRICOS DE PONTO FLUTUANTE
	// ============================================
	fmt.Println("--- 2. TIPOS DE PONTO FLUTUANTE ---")

	// float32 - precisão simples (32 bits)
	var float32Exemplo float32 = 3.14159
	fmt.Printf("float32: %.5f (precisão limitada)\n", float32Exemplo)

	// float64 - precisão dupla (64 bits) - tipo padrão para decimais
	var pontoFlutuante float64 = 3.141592653589793
	fmt.Printf("float64: %.15f (maior precisão)\n\n", pontoFlutuante)

	// ============================================
	// 3. TIPOS NUMÉRICOS COMPLEXOS
	// ============================================
	fmt.Println("--- 3. TIPOS COMPLEXOS ---")

	// complex64 - número complexo com float32
	var complexo64 complex64 = 1 + 2i
	fmt.Printf("complex64: %v\n", complexo64)

	// complex128 - número complexo com float64 (tipo padrão)
	var complexo complex128 = 3 + 4i
	fmt.Printf("complex128: %v (parte real: %.0f, parte imaginária: %.0f)\n\n",
		complexo, real(complexo), imag(complexo))

	// ============================================
	// 4. TIPOS DE TEXTO E CARACTERES
	// ============================================
	fmt.Println("--- 4. TIPOS DE TEXTO E CARACTERES ---")

	// string - sequência imutável de caracteres UTF-8
	var texto string = "Olá, Go!"
	fmt.Printf("string: %s (tamanho: %d bytes)\n", texto, len(texto))

	// rune - representa um caractere Unicode (alias para int32)
	var char rune = 'A' // aspas simples para rune
	fmt.Printf("rune: '%c' (valor Unicode: %d)\n", char, char)

	// byte - representa um byte (alias para uint8)
	var b byte = 65 // equivalente a 'A' em ASCII
	fmt.Printf("byte: %d (caractere: '%c')\n\n", b, b)

	// ============================================
	// 5. TIPO BOOLEANO
	// ============================================
	fmt.Println("--- 5. TIPO BOOLEANO ---")

	// bool - true ou false
	var booleano bool = true
	verdadeiro := false // inferência de tipo
	fmt.Printf("bool declarado: %t\n", booleano)
	fmt.Printf("bool inferido: %t\n\n", verdadeiro)

	// ============================================
	// 6. TIPOS COMPOSTOS - ARRAYS
	// ============================================
	fmt.Println("--- 6. ARRAYS (tamanho fixo) ---")

	// Array - coleção de tamanho fixo de elementos do mesmo tipo
	var array [5]int = [5]int{1, 2, 3, 4, 5}
	fmt.Printf("Array: %v (tamanho: %d, fixo)\n", array, len(array))

	// Declaração curta de array
	arrayFixo := [3]string{"Go", "Python", "Java"}
	fmt.Printf("Array de strings: %v\n\n", arrayFixo)

	// ============================================
	// 7. TIPOS COMPOSTOS - SLICES
	// ============================================
	fmt.Println("--- 7. SLICES (tamanho dinâmico) ---")

	// Slice - estrutura dinâmica construída sobre arrays
	slice := []string{"Go", "é", "incrível!"}
	fmt.Printf("Slice: %v (tamanho: %d, capacidade: %d)\n",
		slice, len(slice), cap(slice))

	// Adicionando elementos ao slice
	slice = append(slice, "Muito", "flexível!")
	fmt.Printf("Slice após append: %v\n\n", slice)

	// ============================================
	// 8. TIPOS COMPOSTOS - MAPS
	// ============================================
	fmt.Println("--- 8. MAPS (chave-valor) ---")

	// Map - coleção não ordenada de pares chave-valor
	var mapa map[string]int = map[string]int{
		"um":   1,
		"dois": 2,
		"três": 3,
	}
	fmt.Printf("Map: %v\n", mapa)
	fmt.Printf("Valor da chave 'dois': %d\n\n", mapa["dois"])

	// ============================================
	// 9. TIPOS COMPOSTOS - STRUCTS
	// ============================================
	fmt.Println("--- 9. STRUCTS (estruturas personalizadas) ---")

	// Struct anônimo - definido inline
	var structPessoa struct {
		nome  string
		idade int
	} = struct {
		nome  string
		idade int
	}{
		nome:  "Alice",
		idade: 30,
	}
	fmt.Printf("Struct Pessoa: {nome: %s, idade: %d}\n\n",
		structPessoa.nome, structPessoa.idade)

	// ============================================
	// 10. TIPOS DE FUNÇÃO
	// ============================================
	fmt.Println("--- 10. FUNÇÕES COMO TIPOS ---")

	// Função anônima atribuída a uma variável
	var funcao func(int, int) int = func(a int, b int) int {
		return a + b
	}
	resultado := funcao(5, 10)
	fmt.Printf("Resultado da função: %d (5 + 10)\n\n", resultado)

	// ============================================
	// 11. INTERFACES E POLIMORFISMO
	// ============================================
	fmt.Println("--- 11. INTERFACES ---")

	// Interface permite polimorfismo - diferentes tipos com mesmo comportamento
	var forma Forma = Retangulo{largura: 5, altura: 10}
	area := forma.Area()
	fmt.Printf("Área do retângulo: %.2f (5 x 10)\n\n", area)

	// ============================================
	// 12. PONTEIROS
	// ============================================
	fmt.Println("--- 12. PONTEIROS ---")

	// Ponteiro - armazena o endereço de memória de uma variável
	var valorOriginal int = 42
	var ponteiro *int = &valorOriginal // & obtém o endereço
	fmt.Printf("Valor original: %d\n", valorOriginal)
	fmt.Printf("Endereço de memória: %p\n", ponteiro)
	fmt.Printf("Valor apontado: %d\n", *ponteiro) // * desreferencia o ponteiro

	// Modificando através do ponteiro
	*ponteiro = 100
	fmt.Printf("Valor após modificação pelo ponteiro: %d\n\n", valorOriginal)

	// ============================================
	// 13. TIPO ERROR (TRATAMENTO DE ERROS)
	// ============================================
	fmt.Println("--- 13. TIPO ERROR ---")

	// error - interface built-in para representar condições de erro
	// Definição: type error interface { Error() string }

	// Criando erros com fmt.Errorf
	var erro error = fmt.Errorf("ocorreu um erro ao processar dados")
	fmt.Printf("Erro criado: %v\n", erro)

	// Função que retorna error
	dividir := func(a, b float64) (float64, error) {
		if b == 0 {
			return 0, fmt.Errorf("divisão por zero não permitida")
		}
		return a / b, nil
	}

	// Testando função com erro
	resultado1, err1 := dividir(10, 2)
	if err1 != nil {
		fmt.Printf("Erro: %v\n", err1)
	} else {
		fmt.Printf("Resultado 10/2: %.2f\n", resultado1)
	}

	// Testando divisão por zero
	resultado2, err2 := dividir(10, 0)
	if err2 != nil {
		fmt.Printf("Erro capturado: %v\n", err2)
	} else {
		fmt.Printf("Resultado: %.2f\n", resultado2)
	}

	// Verificando se error é nil (sem erro)
	var erroNulo error = nil
	fmt.Printf("Error nulo: %v (é nil: %t)\n\n", erroNulo, erroNulo == nil)

	// ============================================
	// 14. TIPO ZERO (VALORES PADRÃO)
	// ============================================
	fmt.Println("--- 14. VALORES ZERO (padrão) ---")

	var inteiroZero int
	var floatZero float64
	var stringZero string
	var boolZero bool
	var sliceZero []int
	var mapZero map[string]int
	var erroZero error

	fmt.Printf("int: %d, float64: %.1f, string: '%s', bool: %t\n",
		inteiroZero, floatZero, stringZero, boolZero)
	fmt.Printf("slice: %v (nil: %t), map: %v (nil: %t)\n",
		sliceZero, sliceZero == nil, mapZero, mapZero == nil)
	fmt.Printf("error: %v (nil: %t)\n", erroZero, erroZero == nil)
}
