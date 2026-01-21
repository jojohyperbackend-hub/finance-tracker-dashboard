package handler

import (
	"database/sql"
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"

	"finance-tracker/model"
)

var db *sql.DB

// Dipanggil dari main.go SETELAH env diload & DB connect
func InitDB(conn *sql.DB) {
	db = conn
}

func RenderFinancePage(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("views/finance.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

func GetIncome(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, title, amount, created_at FROM finance WHERE type='income'")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var data []model.Finance
	for rows.Next() {
		var f model.Finance
		rows.Scan(&f.ID, &f.Title, &f.Amount, &f.CreatedAt)
		f.Type = "income"
		data = append(data, f)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func GetExpense(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, title, amount, created_at FROM finance WHERE type='expense'")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var data []model.Finance
	for rows.Next() {
		var f model.Finance
		rows.Scan(&f.ID, &f.Title, &f.Amount, &f.CreatedAt)
		f.Type = "expense"
		data = append(data, f)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func GetSummary(w http.ResponseWriter, r *http.Request) {
	var income, expense float64

	db.QueryRow("SELECT IFNULL(SUM(amount),0) FROM finance WHERE type='income'").Scan(&income)
	db.QueryRow("SELECT IFNULL(SUM(amount),0) FROM finance WHERE type='expense'").Scan(&expense)

	result := map[string]float64{
		"income":  income,
		"expense": expense,
		"balance": income - expense,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func CreateIncome(w http.ResponseWriter, r *http.Request) {
	title := r.FormValue("title")
	amount, _ := strconv.ParseFloat(r.FormValue("amount"), 64)

	_, err := db.Exec(
		"INSERT INTO finance (type, title, amount) VALUES ('income', ?, ?)",
		title, amount,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func CreateExpense(w http.ResponseWriter, r *http.Request) {
	title := r.FormValue("title")
	amount, _ := strconv.ParseFloat(r.FormValue("amount"), 64)

	_, err := db.Exec(
		"INSERT INTO finance (type, title, amount) VALUES ('expense', ?, ?)",
		title, amount,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func UpdateIncome(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	title := r.FormValue("title")
	amount, _ := strconv.ParseFloat(r.FormValue("amount"), 64)

	_, err := db.Exec(
		"UPDATE finance SET title=?, amount=? WHERE id=? AND type='income'",
		title, amount, id,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func UpdateExpense(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	title := r.FormValue("title")
	amount, _ := strconv.ParseFloat(r.FormValue("amount"), 64)

	_, err := db.Exec(
		"UPDATE finance SET title=?, amount=? WHERE id=? AND type='expense'",
		title, amount, id,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func DeleteIncome(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))

	_, err := db.Exec(
		"DELETE FROM finance WHERE id=? AND type='income'",
		id,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func DeleteExpense(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))

	_, err := db.Exec(
		"DELETE FROM finance WHERE id=? AND type='expense'",
		id,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}
