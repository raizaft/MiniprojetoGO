package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)


func main() {
	numeros := []int{}
	scanner := bufio.NewScanner(os.Stdin)

	for {
		mostrarMenu()

		fmt.Print("Escolha uma opção: ")
		if !scanner.Scan() {
			fmt.Println("\nEntrada finalizada.")
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			numeros = addNumero(numeros, scanner)
		case "2":
			listarNumeros(numeros, scanner)
		case "3":
			numeros = removePorIndice(numeros, scanner)
		case "4":
			estatisticas(numeros)
		case "5":
			divisaoSegura(scanner)
		case "6":
			numeros = limparLista(numeros, scanner)
		case "7":
			numeros = ordenar(numeros, scanner)
		case "8":
			exibirPares(numeros)
		case "9":
			exportarLista(numeros, scanner)
		case "0":
			fmt.Println("\nAplicação encerrada. Até mais!")
			return
		default:
			fmt.Println("Opção inválida. Tente novamente.")
		}

		fmt.Println("\nPressione ENTER para continuar...")
		scanner.Scan()
	}
}

func mostrarMenu() {
	fmt.Println("\n--- Gerenciador de Numeros ---")
	fmt.Println("1) Adicionar número")
	fmt.Println("2) Listar números")
	fmt.Println("3) Remover por índice")
	fmt.Println("4) Estatísticas")
	fmt.Println("5) Divisão segura")
	fmt.Println("6) Limpar lista")
	fmt.Println("7) Ordenar lista (crescente/decrescente)")
	fmt.Println("8) Exibir apenas números pares")
	fmt.Println("9) Exportar lista para arquivo texto (.txt)")
	fmt.Println("0) Sair")
	fmt.Println("----------------------")
}

// 1. Adicionar número
func addNumero(numeros []int, scanner *bufio.Scanner) []int {
	fmt.Print("Digite um número inteiro (negativos não são permitidos): ")
	if !scanner.Scan() {
		fmt.Println("Entrada encerrada.")
		return numeros
	}
	text := strings.TrimSpace(scanner.Text())
	n, err := strconv.Atoi(text)
	if err != nil {
		fmt.Println("Valor inválido. Use um número inteiro.")
		return numeros
	}
	if n < 0 {
		fmt.Println("Números negativos não são permitidos.")
		return numeros
	}
	numeros = add(numeros, n)
	fmt.Println("Número adicionado.")
	return numeros
}

func add(numeros []int, n int) []int {
	return append(numeros, n)
}

// 2. Listar números
func listarNumeros(numeros []int, scanner *bufio.Scanner) {
	if len(numeros) == 0 {
		fmt.Println("A lista está vazia.")
		return
	}
	fmt.Println("Números armazenados:")
	for i, v := range numeros {
		fmt.Printf("[%d] %d\n", i, v)
	}
}

// 3. Remover por índice
func removePorIndice(numeros []int, scanner *bufio.Scanner) []int {
	if len(numeros) == 0 {
		fmt.Println("A lista está vazia. Nada para remover.")
		return numeros
	}
	fmt.Print("Digite o índice do elemento a remover: ")
	if !scanner.Scan() {
		fmt.Println("Entrada encerrada.")
		return numeros
	}
	texto := strings.TrimSpace(scanner.Text())
	idx, err := strconv.Atoi(texto)
	if err != nil {
		fmt.Println("Índice inválido.")
		return numeros
	}
	novaLista, err := removeByIndex(numeros, idx)
	if err != nil {
		fmt.Println("Erro:", err)
		return numeros
	}
	fmt.Println("Elemento removido.")
	return novaLista
}

func removeByIndex(numeros []int, idx int) ([]int, error) {
	if idx < 0 || idx >= len(numeros) {
		return numeros, fmt.Errorf("índice %d fora do intervalo", idx)
	}
	return append(numeros[:idx], numeros[idx+1:]...), nil
}

// 4. Estatísticas: Calcula mínimo, máximo e média dos números.
func estatisticas(numeros []int) {
	min, max, avg, err := calculaEstatisticas(numeros)
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	fmt.Printf("Mínimo: %d\n", min)
	fmt.Printf("Máximo: %d\n", max)
	fmt.Printf("Média: %.2f\n", avg)
}

func calculaEstatisticas(numeros []int) (min int, max int, avg float64, err error) {
	if len(numeros) == 0 {
		return 0, 0, 0, errors.New("a lista está vazia")
	}
	min = numeros[0]
	max = numeros[0]
	sum := 0
	for _, v := range numeros {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
		sum += v
	}
	avg = float64(sum) / float64(len(numeros))
	return min, max, avg, nil
}

// 5. Divisão segura: Realiza divisão entre dois números inteiros, tratando divisão por zero.
func divisaoSegura(scanner *bufio.Scanner) {
	fmt.Print("Digite o numerador (inteiro): ")
	if !scanner.Scan() {
		fmt.Println("Entrada encerrada.")
		return
	}
	aStr := strings.TrimSpace(scanner.Text())
	a, err := strconv.Atoi(aStr)
	if err != nil {
		fmt.Println("Numerador inválido.")
		return
	}
	fmt.Print("Digite o denominador (inteiro): ")
	if !scanner.Scan() {
		fmt.Println("Entrada encerrada.")
		return
	}
	bStr := strings.TrimSpace(scanner.Text())
	b, err := strconv.Atoi(bStr)
	if err != nil {
		fmt.Println("Denominador inválido.")
		return
	}
	result, err := divisao(a, b)
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	fmt.Printf("Resultado: %.4f\n", result)
}

func divisao(a, b int) (float64, error) {
	if b == 0 {
		return 0, errors.New("divisão por zero")
	}
	return float64(a) / float64(b), nil
}


// 6. Limpar lista
func limparLista(numeros []int, scanner *bufio.Scanner) []int {
	fmt.Print("Confirma limpar a lista? (s/n): ")
	if !scanner.Scan() {
		fmt.Println("Entrada encerrada.")
		return numeros
	}
	resp := strings.ToLower(strings.TrimSpace(scanner.Text()))
	if resp == "s" || resp == "sim" {
		numeros = limpar(numeros)
		fmt.Println("Lista esvaziada.")
	} else {
		fmt.Println("Operação cancelada.")
	}
	return numeros
}

func limpar(numeros []int) []int {
	return []int{}
}

// 7. Ordenar lista (crescente/decrescente)
func ordenar(numeros []int, scanner *bufio.Scanner) []int {
	if len(numeros) == 0 {
		fmt.Println("A lista está vazia.")
		return numeros
	}
	fmt.Print("Ordenar (1) Crescente ou (2) Decrescente? ")
	if !scanner.Scan() {
		fmt.Println("Entrada encerrada.")
		return numeros
	}
	escolha := strings.TrimSpace(scanner.Text())
	switch escolha {
	case "1":
		numeros = sortNumeros(numeros, true)
		fmt.Println("Ordenado em ordem crescente.")
	case "2":
		numeros = sortNumeros(numeros, false)
		fmt.Println("Ordenado em ordem decrescente.")
	default:
		fmt.Println("Opção inválida.")
	}
	return numeros
}

func sortNumeros(numeros []int, crescente bool) []int {
	ordenado := make([]int, len(numeros))
	copy(ordenado, numeros)
	if crescente {
		sort.Ints(ordenado)
	} else {
		sort.Sort(sort.Reverse(sort.IntSlice(ordenado)))
	}
	return ordenado
}

// 8. Exibir apenas números pares
func exibirPares(numeros []int) {
	pares := filtrarPares(numeros)
	if len(pares) == 0 {
		fmt.Println("Nenhum número par na lista.")
		return
	}
	fmt.Println("Números pares:")
	for i, v := range pares {
		fmt.Printf("[%d] %d\n", i, v)
	}
}

func filtrarPares(numeros []int) []int {
	pares := []int{}
	for _, v := range numeros {
		if v%2 == 0 {
			pares = append(pares, v)
		}
	}
	return pares
}

// 9. Exportar lista para arquivo texto (.txt)
func exportarLista(numeros []int, scanner *bufio.Scanner) {
	if len(numeros) == 0 {
		fmt.Println("A lista está vazia. Nada para exportar.")
		return
	}
	fmt.Print("Digite o nome do arquivo (ex: lista.txt): ")
	if !scanner.Scan() {
		fmt.Println("Entrada encerrada.")
		return
	}
	name := strings.TrimSpace(scanner.Text())
	if name == "" {
		fmt.Println("Nome de arquivo inválido.")
		return
	}
	if err := exportar(numeros, name); err != nil {
		fmt.Println("Erro ao exportar:", err)
		return
	}
	fmt.Printf("Lista exportada para %s\n", name)
}

func exportar(numeros []int, filename string) error {
	var lines []string
	for _, v := range numeros {
		lines = append(lines, strconv.Itoa(v))
	}
	content := strings.Join(lines, "\n")
	return os.WriteFile(filename, []byte(content), 0644)
}