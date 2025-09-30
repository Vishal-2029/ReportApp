## Report App

    A simple Go application that generates trade reports for demo trading accounts using HTML templates and GORM (MySQL/SQLite).

## Project Structure
```
    report-app/
    ├─ cmd/
    │  └─ main.go                # Application entry point, HTTP server & seed data
    ├─ internal/
    │  ├─ db/
    │  │  └─ db.go               # Database connection
    │  ├─ models/
    │  │  └─ models.go           # Account, Symbol, Deal models
    │  ├─ repo/
    │  │  └─ repo.go             # Repository for DB operations (optional)
    │  ├─ service/
    │  │  └─ report_service.go   # Business logic for report calculations
    │  └─ web/
    │     └─ templates/
    │        ├─ report.html           # Detailed report (trades table)
    │        └─ report_summary.html   # Report summary (metrics)
    └─ go.mod
```
## Features

 1.  Seeded Demo Data
    
    10 demo accounts (Demo Account 1 → Demo Account 10)
    
    3 symbols (EURUSD, GBPUSD, USDJPY)
    
    Multiple deals for each account (buy/sell trades)

 2.  Account Listing

    /accounts → displays all accounts with IDs and links to report summary

 3.  Report Summary

    /report-summary?account_id=X → displays:
    
       - Account ID, Name, CreatedAt
        
       - Total Trades
        
      - Total Volume
        
      - Total Profit
        
      - Average Profit per Trade
        
      - Win Rate

## Requirements

    Go 1.21+
    
    GORM (gorm.io/gorm)
    
    MySQL or SQLite (for DB)

## Getting Started

  - Clone the repository

      `git clone https://github.com/yourusername/report-app.git
      cd report-app`


  - Install dependencies

      `go mod tidy`


  - Configure Database

      `Edit internal/db/db.go to connect to your DB (MySQL/SQLite).`


  - Run the application

      `go run cmd/main.go`


  - Open in browser

      `/accounts → view all accounts`
      
      `/report-summary?account_id=1 → view summary report for account ID 1`


## Next Steps / Enhancements

    Add detailed report HTML with trade table + summary in one page
    
    Add filtering by date range for deals
    
    Add export to CSV / PDF
    
    Connect real trading data API for live reports
