package main

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/Vishal-2029/internal/db"
	"github.com/Vishal-2029/internal/models"
	"gorm.io/gorm"
)

func main() {
	gdb := db.Connect()

	// Seed 10 accounts with deals and symbols
	seedData(gdb)

	// Parse summary template
	summaryTmpl := template.Must(template.ParseFiles("internal/web/templates/report_summary.html"))

	// Accounts list handler
	http.HandleFunc("/accounts", func(w http.ResponseWriter, req *http.Request) {
		var accounts []models.Account
		if err := gdb.Find(&accounts).Error; err != nil {
			http.Error(w, "failed to get accounts: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<h1>Accounts</h1><table border='1'><tr><th>ID</th><th>Name</th><th>CreatedAt</th><th>Report Link</th></tr>"))
		for _, a := range accounts {
			link := "/report-summary?account_id=" + strconv.FormatUint(uint64(a.ID), 10)
			w.Write([]byte("<tr><td>" + strconv.FormatUint(uint64(a.ID), 10) + "</td><td>" + a.Name + "</td><td>" + a.CreatedAt.Format("2006-01-02 15:04") + "</td><td><a href='" + link + "'>View Report Summary</a></td></tr>"))
		}
		w.Write([]byte("</table>"))
	})

	// Report summary handler
	http.HandleFunc("/report-summary", func(w http.ResponseWriter, req *http.Request) {
		q := req.URL.Query().Get("account_id")
		if q == "" {
			http.Error(w, "account_id required", http.StatusBadRequest)
			return
		}
		id, err := strconv.ParseUint(q, 10, 64)
		if err != nil {
			http.Error(w, "invalid account_id", http.StatusBadRequest)
			return
		}

		// Fetch account with deals
		var acc models.Account
		if err := gdb.Preload("Deals").First(&acc, id).Error; err != nil {
			http.Error(w, "account not found", http.StatusNotFound)
			return
		}

		// Calculate report metrics
		totalTrades := len(acc.Deals)
		totalVolume := 0.0
		totalProfit := 0.0
		winCount := 0
		for _, d := range acc.Deals {
			totalVolume += d.Qty * ((d.PriceEntry + d.PriceExit) / 2)
			totalProfit += d.Profit
			if d.Profit > 0 {
				winCount++
			}
		}
		avgProfit := 0.0
		if totalTrades > 0 {
			avgProfit = totalProfit / float64(totalTrades)
		}
		winRate := 0.0
		if totalTrades > 0 {
			winRate = (float64(winCount) / float64(totalTrades)) * 100
		}

		reportData := struct {
			Account           models.Account
			TotalTrades       int
			TotalVolume       float64
			TotalProfit       float64
			AvgProfitPerTrade float64
			WinRate           float64
		}{
			Account:           acc,
			TotalTrades:       totalTrades,
			TotalVolume:       totalVolume,
			TotalProfit:       totalProfit,
			AvgProfitPerTrade: avgProfit,
			WinRate:           winRate,
		}

		if err := summaryTmpl.Execute(w, reportData); err != nil {
			http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
			return
		}
	})

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// ----------------------
// Seed function
// ----------------------
func seedData(gdb *gorm.DB) {
	var count int64
	gdb.Model(&models.Account{}).Count(&count)
	if count > 0 {
		return // already seeded
	}

	// Create 10 accounts
	accounts := []models.Account{}
	for i := 1; i <= 10; i++ {
		accounts = append(accounts, models.Account{
			Name:      "Demo Account " + strconv.Itoa(i),
			CreatedAt: time.Now(),
		})
	}
	gdb.Create(&accounts)

	// Create 3 symbols
	symbols := []models.Symbol{
		{Ticker: "EURUSD", Name: "Euro / USD"},
		{Ticker: "GBPUSD", Name: "GBP / USD"},
		{Ticker: "USDJPY", Name: "USD / JPY"},
	}
	gdb.Create(&symbols)

	// Add 2–3 deals per account
	for _, acc := range accounts {
		for j := 0; j < 3; j++ {
			sym := symbols[j%len(symbols)]
			side := "buy"
			if j%2 == 1 {
				side = "sell"
			}
			qty := 10000.0 + float64(j*5000)
			entry := 1.1000 + float64(j)*0.01
			exit := entry + 0.005
			if side == "sell" {
				exit = entry - 0.005
			}
			profit := (exit - entry) * qty
			if side == "sell" {
				profit = (entry - exit) * qty
			}

			deal := models.Deal{
				AccountID:  acc.ID,
				SymbolID:   sym.ID,
				Side:       side,
				Qty:        qty,
				PriceEntry: entry,
				PriceExit:  exit,
				Profit:     profit,
				OpenedAt:   time.Now().Add(time.Duration(-48+j*24) * time.Hour),
				ClosedAt:   time.Now().Add(time.Duration(-47+j*24) * time.Hour),
				CreatedAt:  time.Now(),
			}
			gdb.Create(&deal)
		}
	}
}
