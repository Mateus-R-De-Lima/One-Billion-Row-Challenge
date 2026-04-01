package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Measurement struct {
	Min   float64
	Max   float64
	Sum   float64
	Count int64
}

func main() {

	start := time.Now() // Registrar o tempo de início do processamento

	//1 - Abrir o arquivo de measurements.txt
	measurements, err := os.Open("measurements.txt")
	//2 - Verificar se houve erro ao abrir o arquivo
	if err != nil {
		panic(err) // Panic é usado aqui para simplificar o exemplo, mas em um código de produção, é melhor lidar com erros de forma mais elegante.
	}

	defer measurements.Close() // Garantir que o arquivo seja fechado após o uso

	// 3 - Crio um map para armazenar os dados das medições, onde a chave é o local e o valor é uma struct Measurement que contém as informações da medição.
	dados := make(map[string]Measurement)

	scanner := bufio.NewScanner(measurements)
	for scanner.Scan() {

		// Aqui você pode processar cada linha do arquivo, por exemplo, parseando os dados e armazenando em uma estrutura de dados.
		// Exemplo:
		// measurement := parseMeasurement(line)
		// // Armazenar ou processar a medição conforme necessário
		rowData := scanner.Text()
		// Exemplo de como encontrar o índice do ponto e vírgula para separar os dados
		semicolon := strings.Index(rowData, ";")
		rawLocation := rowData[:semicolon]
		rawTemp := rowData[semicolon+1:]

		// Converter a temperatura de string para float64
		temp, _ := strconv.ParseFloat(rawTemp, 64)

		measurement, ok := dados[rawLocation]

		// Verificar se já existe uma medição para o local, se não existir, criar uma nova, caso contrário, atualizar a existente
		if !ok {
			measurement = Measurement{
				Min:   temp,
				Max:   temp,
				Sum:   temp,
				Count: 1,
			}
		} else {
			measurement.Sum += temp
			measurement.Count++
			measurement.Min = min(measurement.Min, temp)
			measurement.Max = max(measurement.Max, temp)
		}

		dados[rawLocation] = measurement
	}

	locations := make([]string, 0, len(dados))
	for name := range dados {
		locations = append(locations, name)
	}
	sort.Strings(locations)

	fmt.Printf("{")
	for _, name := range locations {
		measurement := dados[name]
		fmt.Printf("%s=%.1f/%.1f/%.1f, ",
			name,
			measurement.Min,
			measurement.Sum/float64(measurement.Count),
			measurement.Max,
		)
	}
	fmt.Printf("}")

	fmt.Printf("\nTempo de processamento: %s\n", time.Since(start)) // Exibir o tempo total de processamento

}
