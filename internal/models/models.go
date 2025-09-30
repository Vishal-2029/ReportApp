package models

import (
	"time"
)

// Account represents a trading account
type Account struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:255" json:"name"`
	CreatedAt time.Time `json:"created_at"`
	Deals     []Deal    `gorm:"foreignKey:AccountID" json:"deals"` // relationship: Account has many Deals
}

// Symbol represents instrument metadata
type Symbol struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	Ticker    string `gorm:"size:100;uniqueIndex" json:"ticker"`
	Name      string `gorm:"size:255" json:"name"`
	Exchange  string `gorm:"size:100" json:"exchange"`
	Decimals  int    `json:"decimals"`
	CreatedAt time.Time
}

// Deal represents a trade (entry/exit aggregated as single record)
type Deal struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	AccountID  uint      `json:"account_id"`
	SymbolID   uint      `json:"symbol_id"`
	Symbol     Symbol    `gorm:"foreignKey:SymbolID" json:"symbol"` // Deal belongs to Symbol
	Side       string    `gorm:"size:10" json:"side"`               // "buy" or "sell"
	Qty        float64   `json:"qty"`                               // trade quantity
	PriceEntry float64   `json:"price_entry"`
	PriceExit  float64   `json:"price_exit"`
	Profit     float64   `json:"profit"`        // can be computed/stored
	OpenedAt   time.Time `json:"opened_at"`
	ClosedAt   time.Time `json:"closed_at"`
	CreatedAt  time.Time `json:"created_at"`
}

// Report is computed (not persisted) summary for an account
type Report struct {
	Account         Account
	TotalTrades     int
	TotalVolume     float64
	TotalProfit     float64
	AvgProfitPerTrade float64
	WinRate         float64 // 0..100 %
	// optional: include per-symbol aggregates, top winners/losers, etc.
}
