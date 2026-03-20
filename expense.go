package main

import (
	"os"
	"strconv"
	"time"

	"github.com/aquasecurity/table"
)

type Expense struct {
	Id          int
	Title       string
	Description string
	Amount      float64
	Date        string
}

type Expenses []Expense

func (expenses *Expenses) add(id int, title string, description string, amount float64, date time.Time) {
	expense := Expense{
		Id:          id,
		Title:       title,
		Description: description,
		Amount:      amount,
		Date:        date.Format("2006-01-02"),
	}

	// Dereference the pointer, append the new todo, and reassign the result
	*expenses = append(*expenses, expense)
}

func (expenses *Expenses) list() {
	allExpenses := *expenses
	table := table.New(os.Stdout)
	table.SetRowLines(false)
	table.SetHeaders("Id", "Title", "Description", "Amount", "Date")

	for i := 0; i < len(*expenses); i++ {
		exp := allExpenses[i]
		id := strconv.Itoa(exp.Id)
		amount := strconv.FormatFloat(exp.Amount, 'f', -1, 64)
		table.AddRow(id, exp.Title, exp.Description, amount, exp.Date)
	}
	table.Render()
}

// validate index - helper function
