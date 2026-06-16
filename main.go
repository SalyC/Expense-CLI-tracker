package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
	"tracker/expense"
)

func main() {
	exp, err := loadExpenses()
	if err != nil {
		fmt.Println("Ошибка загрузки", err)
		return
	}
	fmt.Println("Задач загружено: ", len(exp))

	if len(os.Args) < 2 {
		fmt.Println("Ошибка: не указана команда. Используйте 'help' для списка команд.")
		os.Exit(1)
	}

	command := os.Args[1]
	args := os.Args[2:]

	switch command {
	// ====================== ADD =======================
	case "add":
		if len(args) < 2 {
			fmt.Println("Ошибка: нужно указать сумму и категорию.")
			fmt.Println("Пример: add 250.50 еда Обед")
			return
		}

		sumStr := args[0]
		cat := args[1]
		desc := ""

		if len(args) >= 3 {
			desc = args[2]
		}

		sum, err := strconv.ParseFloat(sumStr, 64)
		if err != nil {
			fmt.Println("Ошибка: сумма должна быть числом.")
			return
		}
		if sum <= 0 {
			fmt.Println("Ошибка: сумма должна быть положительной.")
			return
		}
		if cat == "" {
			fmt.Println("Ошибка: категория не должна быть пустой.")
			return
		}

		maxID := 0
		for _, e := range exp {
			if e.ID > maxID {
				maxID = e.ID
			}
		}
		newID := maxID + 1

		newExpense := expense.Expense{
			ID:          newID,
			Amount:      sum,
			Category:    cat,
			Description: desc,
			Date:        time.Now(),
		}

		exp = append(exp, newExpense)

		err = saveExpenses(exp)
		if err != nil {
			fmt.Println("Ошибка при сохранении: ", err)
			return
		}
		fmt.Printf("Расход добавлен (ID: %d)\n", newID)

	case "list":
		// ====================== List ==========================
		if len(exp) == 0 {
			fmt.Println("Нет расходов.")
			return
		}
		fmt.Printf("%-4s %-10s %-12s %-20s %s\n", "ID", "Сумма", "Категория", "Описание", "Дата")

		if len(args) == 0 {
			fmt.Println(exp)
			return
		}
		for _, e := range exp {
			fmt.Printf("%-4d %-10.2f %-12s %-20s %s\n", e.ID, e.Amount, e.Category, e.Description, e.Date.Format("2006-01-02"))
		}
		if len(args) == 1 {
			for _, e := range exp {
				if e.Category == args[0] {
					fmt.Println(e)
					return
				}
			}
		}
	case "update":
		// ===================== Update =================
		if len(args) < 3 {
			fmt.Println("Ошибка: нужно указать ID, поле и новое значение.")
			return
		}

		index := -1

		id, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Println("Ошибка: ID должен быть числом.")
			return
		}
		for i, e := range exp {
			if e.ID == id {
				index = i
				break
			}
		}
		if index == -1 {
			fmt.Printf("Расход с ID %d не найден.\n", id)
			return
		}

		field := args[1]
		newValue := args[2]

		if field == "amount" {
			sum, err := strconv.ParseFloat(newValue, 64)
			if err != nil {
				fmt.Println("Ошибка: новое значение суммы должно быть числом.")
				return
			}
			if sum > 0 {
				exp[index].Amount = sum
			}
		}
		if field == "category" {
			if newValue != "" {
				exp[index].Category = newValue
			}
		}
		if field == "description" {
			exp[index].Description = newValue
		}
		if field != "amount" && field != "category" && field != "description" {
			fmt.Println("Ошибка: неизвестное поле. Допустимые: amount, category, description")
			return
		}
		exp[index].Date = time.Now()

		err = saveExpenses(exp)
		if err != nil {
			fmt.Println("Ошибка при сохранении: ", err)
			return
		}

		fmt.Printf("Расход с ID %d обновлён.\n", id)

	case "delete":
		// ===================== Delete ===================
		if len(args) < 1 {
			fmt.Println("Ошибка: для delete нужен ID.")
			return
		}

		IDStr := args[0]
		id, err := strconv.Atoi(IDStr)
		if err != nil {
			fmt.Println("Ошибка: ID должен быть числом.")
			return
		}

		index := -1

		for i, e := range exp {
			if e.ID == id {
				index = i
				break
			}
		}
		if index == -1 {
			fmt.Println("Задача не найдена")
			return
		}
		exp = append(exp[:index], exp[index+1:]...)

		err = saveExpenses(exp)
		if err != nil {
			fmt.Println("Ошибка при сохранении: ", err)
			return
		}

	case "summary":
		if len(exp) == 0 {
			fmt.Println("Нет расходов для подсчёта суммы.")
			return
		}

		var total float64
		if len(args) == 0 {
			for _, e := range exp {
				total += e.Amount
			}
			fmt.Printf("Общая сумма расходов: %.2f\n", total)
			return
		}

		if len(args) == 1 {
			category := args[0]
			for _, e := range exp {
				if e.Category == category {
					total += e.Amount
				}
			}
			fmt.Printf("Сумма расходов по категории '%s': %.2f\n", category, total)
			return
		}

		fmt.Println("Ошибка: команда summary принимает не более одного аргумента (категория).")

	// ==================== Categories ================
	case "categories":
		if len(exp) == 0 {
			fmt.Println("Нет категорий (расходы отсутствуют).")
			return
		}

		unique := make(map[string]bool)
		for _, e := range exp {
			unique[e.Category] = true
		}

		fmt.Println("Использованные категории:")
		for cat := range unique {
			fmt.Println("  " + cat)
		}

		fmt.Println("Расход удален.")
	case "help":
		// ================== Help ================
		fmt.Println("Доступные команды:")
		fmt.Println("  add <сумма> <категория> [описание]   - добавить расход (сумма: число, категория: текст)")
		fmt.Println("  list [категория]                     - показать все расходы или отфильтровать по категории")
		fmt.Println("  update <id> <поле> <новое значение>  - обновить расход (поля: amount, category, description)")
		fmt.Println("  delete <id>                          - удалить расход по ID")
		fmt.Println("  summary [категория]                  - показать общую сумму (или по категории)")
		fmt.Println("  categories                           - показать все использованные категории")
		fmt.Println("  help                                 - показать эту справку")

	default:
		// def
		fmt.Printf("Неизвестная команда: %s. Используйте 'help'.\n", command)
		os.Exit(1)
	}
}

func loadExpenses() ([]expense.Expense, error) {
	data, err := os.ReadFile("expenses.json")
	if err != nil {
		if os.IsNotExist(err) {
			return []expense.Expense{}, nil
		}
		return nil, err
	}
	var expenses []expense.Expense
	if err := json.Unmarshal(data, &expenses); err != nil {
		return nil, err
	}

	return expenses, nil
}

func saveExpenses(expenses []expense.Expense) error {
	data, err := json.MarshalIndent(expenses, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile("expenses.json", data, 0644)
}
