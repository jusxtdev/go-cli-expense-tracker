package main

import (
	"time"
)

func main() {
	myexpenses := Expenses{}
	myexpenses.add(1, "Bought a car", "", 10000.5, time.Now())
	myexpenses.add(1, "Bills", "Electricity bill", 1000.532, time.Now())
	myexpenses.list()
}
