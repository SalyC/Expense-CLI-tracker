package expense

import "time"

type Expense struct {
	ID          int
	Amount      float64
	Category    string
	Description string
	Date        time.Time
}
