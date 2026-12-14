package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"slices"
	"text/tabwriter"

	"encoding/json"
	"strconv"
	"fintual/internal/domain"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	// start empty Portfolio
	portfolio := domain.Portfolio{ID: 1}
	// ? maybe write in a json to save the data,
	// 	 or not, I don't want to spend that much time and effort in this

	// start stocks
	stocks, err := loadStocks("../../stocks.json")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("A simple CLI thing built for Fintual")

	for {
		printMenu()

		switch readOption(reader) {
		case "1":
			buyStock(reader, stocks, &portfolio)
		case "2":
			printPortfolio(portfolio)
		case "3":
			showSearch(reader, stocks)
		case "4":
			showStock(reader, stocks)
		case "5":
			printAllocation(portfolio)
		case "6", "q":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option")
		}
	}
}

func loadStocks(path string) ([]domain.Stock, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var stocks []domain.Stock
	if err := json.Unmarshal(data, &stocks); err != nil {
		return nil, err
	}
	return stocks, nil
}

func printMenu() {
	fmt.Println("\n--- Menú ---")
	fmt.Println("1) Buy stock")
	fmt.Println("2) See portfolio data")
	fmt.Println("3) Search stocks")
	fmt.Println("4) Obtain stock information")
	fmt.Println("5) Portfolio allocation")
	fmt.Println("6 | q) Exit")
	fmt.Print("Choose an option: ")
}

// option 1
func buyStock(reader *bufio.Reader, stocks []domain.Stock, portfolio *domain.Portfolio) {
	stockID := readStockID(reader, "Stock ID: ")
	// search stock
	stock, err := searchStock(stocks, stockID)
	if err != nil {
		fmt.Println(err)
		return
	}

	stocksAmount := readStockID(reader, "Amount of stocks: ")

	if err := portfolio.AddStock(stock, stocksAmount); err != nil {
		fmt.Println(err)
	}
}

// option 3
func showSearch(reader *bufio.Reader, stocks []domain.Stock) {
	fmt.Print("Search by name or code: ")
	query := readOption(reader)
	if query == "" {
		fmt.Println("Write something to search")
		return
	}

	results := searchStocksByText(stocks, query)
	if len(results) == 0 {
		fmt.Printf("No stocks found for %q\n", query)
		return
	}

	for _, s := range results {
		fmt.Printf("%d) %s (%s) - %.2f %s\n", s.ID, s.Name, s.Code, s.Price, s.Currency)
	}
}

// option 4
func showStock(reader *bufio.Reader, stocks []domain.Stock) {
	stockID := readStockID(reader, "Stock ID: ")
	// search stock
	stock, err := searchStock(stocks, stockID)
	if err != nil {
		fmt.Println(err)
		return
	}

	printStock(stock)
}

// option 5
func printAllocation(portfolio domain.Portfolio) {
	if len(portfolio.Holdings) == 0 {
		fmt.Println("Your portfolio is empty")
		return
	}

	for _, a := range portfolio.Allocation() {
		fmt.Printf("%s: %.2f%%\n", a.Stock.Name, a.Percent)
	}
}

func readOption(reader *bufio.Reader) string {
	text, err := reader.ReadString('\n')
	if err != nil { // p. ej. Ctrl+D (EOF)
		fmt.Println()
		os.Exit(0)
	}
	return strings.TrimSpace(text)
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

// this is all to allow searches with accents
var accentReplacer = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
)

// normalize lowercases the text and removes accents
func normalize(text string) string {
	return accentReplacer.Replace(strings.ToLower(text))
}

// text searcher, for option 3.
func searchStocksByText(stocks []domain.Stock, query string) []domain.Stock {
	query = normalize(query)

	var results []domain.Stock
	for _, s := range stocks {
		if strings.Contains(normalize(s.Name), query) ||
			strings.Contains(normalize(s.Code), query) {
			results = append(results, s)
		}
	}
	return results
}

// portfolio table, for option 2
func printPortfolio(p domain.Portfolio) {
	if len(p.Holdings) == 0 {
		fmt.Println("Your portfolio is empty")
		return
	}

	fmt.Printf("\n--- Portfolio %d ---\n", p.ID)
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "ID\tCODE\tNAME\tAMOUNT\tPRICE\tVALUE")
	for _, h := range p.Holdings {
		s := h.Stock
		value := float64(h.Amount) * s.Price
		fmt.Fprintf(w, "%d\t%s\t%s\t%d\t%.2f %s\t%.2f %s\n",
			s.ID, s.Code, s.Name, h.Amount, s.Price, s.Currency, value, s.Currency)
	}
	w.Flush()
}

// stock details, for option 4
func printStock(s domain.Stock) {
	fmt.Printf("\n--- %s (%s) ---\n", s.Name, s.Code)
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintf(w, "ID:\t%d\n", s.ID)
	fmt.Fprintf(w, "Exchange:\t%s\n", s.Exchange)
	fmt.Fprintf(w, "Sector:\t%s\n", s.Sector)
	fmt.Fprintf(w, "Price:\t%.2f %s\n", s.Price, s.Currency)
	fmt.Fprintf(w, "Previous close:\t%.2f %s\n", s.PreviousClose, s.Currency)
	fmt.Fprintf(w, "Change:\t%+.2f (%+.2f%%)\n", s.Change, s.ChangePercent)
	fmt.Fprintf(w, "Last updated:\t%s\n", s.LastUpdated.Format("2006-01-02 15:04 MST"))
	w.Flush()
}
