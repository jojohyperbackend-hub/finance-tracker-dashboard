package route

import (
	"net/http"

	"finance-tracker/handler"
)

func RegisterPostRoutes(mux *http.ServeMux) {

	// API POST
	mux.HandleFunc("/income/create", handler.CreateIncome)
	mux.HandleFunc("/expense/create", handler.CreateExpense)

	// API UPDATE
	mux.HandleFunc("/income/update", handler.UpdateIncome)
	mux.HandleFunc("/expense/update", handler.UpdateExpense)

	// API DELETE
	mux.HandleFunc("/income/delete", handler.DeleteIncome)
	mux.HandleFunc("/expense/delete", handler.DeleteExpense)
}
