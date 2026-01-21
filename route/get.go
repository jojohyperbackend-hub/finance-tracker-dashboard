package route

import (
	"net/http"

	"finance-tracker/handler"
)

func RegisterGetRoutes(mux *http.ServeMux) {

	// Render dashboard HTML
	mux.HandleFunc("/dashboard", handler.RenderFinancePage)

	// API GET
	mux.HandleFunc("/income", handler.GetIncome)
	mux.HandleFunc("/expense", handler.GetExpense)
	mux.HandleFunc("/summary", handler.GetSummary)
}
