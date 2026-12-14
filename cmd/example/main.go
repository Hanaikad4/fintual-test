package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"slices"

	"encoding/json"
	"strconv"
	"fintual/internal/domain"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	// start empty Portfolio
	portfolio := domain.Portfolio{ID: 1}

	// start stocks
	data, err := os.ReadFile("../../stocks.json")
	if err != nil {
		fmt.Println(err)
		return
	}

	var stocks []domain.Stock
	if err := json.Unmarshal(data, &stocks); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Fintual")

	for {
		fmt.Println("\n--- Menú ---")
		fmt.Println("1) Buy stock")
		fmt.Println("2) See portfolio data")
		fmt.Println("3) Search stocks")
		fmt.Println("4) Obtain stock information")
		fmt.Println("5) Portfolio allocation")
		fmt.Println("6) Exit")
		fmt.Print("Choose an option: ")

		switch readOption(reader) {
		case "1":
			stockID := readStockID(reader, "Stock ID: ")
			// search stock
			stock, err := searchStock(stocks, stockID)
			if err != nil {
				fmt.Println(err)
				break
			}

			stocksAmount := readStockID(reader, "Amount of stocks: ")

			if err := portfolio.AddStock(stock, stocksAmount); err != nil {
				fmt.Println(err)
			}
		case "2":
			fmt.Println(portfolio)
		case "3":
			// search text
		case "4":
			// ask stock id
			// bring data
		case "5":
			// funtion to find portfolio allocation
		case "6":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Opción no válida")
		}
	}
}

func readOption(reader *bufio.Reader) string {
	texto, err := reader.ReadString('\n')
	if err != nil { // p. ej. Ctrl+D (EOF)
		fmt.Println()
		os.Exit(0)
	}
	return strings.TrimSpace(texto)
}

func readStockID(reader *bufio.Reader, prompt string) int {
	for {
		fmt.Print(prompt)
		n, err := strconv.Atoi(readOption(reader))
		if err == nil {
			return n
		}
		fmt.Println("Not a number, try again")
	}
}

// stock searcher, for option 1 and 4
func searchStock(stocks []domain.Stock, stockID int) (domain.Stock, error) {
	i := slices.IndexFunc(stocks, func(s domain.Stock) bool {
		return s.ID == stockID
	})
	if i == -1 {
		return domain.Stock{}, fmt.Errorf("stock with ID %d not found", stockID)
	}
	return stocks[i], nil
}
