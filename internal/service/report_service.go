package service

import (
	"math"

	"github.com/Vishal-2029/internal/models"
	"github.com/Vishal-2029/internal/repo"
)

type ReportService struct {
	repo *repo.Repository
}

func NewReportService(r *repo.Repository) *ReportService {
	return &ReportService{repo: r}
}

// GenerateAccountReport computes summary metrics for account's trade history.
func (s *ReportService) GenerateAccountReport(accountID uint) (*models.Report, error) {
	acc, err := s.repo.GetAccountWithDeals(accountID)
	if err != nil {
		return nil, err
	}

	r := &models.Report{
		Account: *acc,
	}

	deals := acc.Deals
	if len(deals) == 0 {
		return r, nil
	}

	totalTrades := 0
	totalVolume := 0.0
	totalProfit := 0.0
	winCount := 0

	for _, d := range deals {
		totalTrades += 1
		// volume = quantity * entry price (or exit) — choose business rule
		totalVolume += math.Abs(d.Qty) * ((d.PriceEntry + d.PriceExit) / 2.0)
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
		winRate = (float64(winCount) / float64(totalTrades)) * 100.0
	}

	// Add more example derived metric: avg holding time
	var totalHoldSeconds float64
	for _, d := range deals {
		if !d.OpenedAt.IsZero() && !d.ClosedAt.IsZero() {
			totalHoldSeconds += d.ClosedAt.Sub(d.OpenedAt).Seconds()
		}
	}
	avgHolding := 0.0
	if totalTrades > 0 {
		avgHolding = totalHoldSeconds / float64(totalTrades) // seconds
	}

	// Populate report
	r.TotalTrades = totalTrades
	r.TotalVolume = totalVolume
	r.TotalProfit = totalProfit
	r.AvgProfitPerTrade = avgProfit
	r.WinRate = winRate

	// If you want, add fields for avg holding time, top winners etc.
	_ = avgHolding // keep or add to Report struct if needed

	return r, nil
}
