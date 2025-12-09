package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// NewDailyPlanner создает новый ежедневник
func NewDailyPlanner() *DailyPlanner {
	return &DailyPlanner{
		Tasks:     []Task{},
		UpdatedAt: time.Now(),
	}
}

// AddTask добавляет задачу
func (dp *DailyPlanner) AddTask(title, description string, priority int, dueDate time.Time, tags []string) {
	task := Task{
		ID:          len(dp.Tasks) + 1,
		Title:       title,
		Description: description,
		Completed:   false,
		Priority:    priority,
		DueDate:     dueDate,
		CreatedAt:   time.Now(),
		Tags:        tags,
	}
	dp.Tasks = append(dp.Tasks, task)
	dp.UpdatedAt = time.Now()
}

// CompleteTask отмечает задачу выполненной
func (dp *DailyPlanner) CompleteTask(id int) bool {
	for i := range dp.Tasks {
		if dp.Tasks[i].ID == id {
			dp.Tasks[i].Completed = true
			dp.UpdatedAt = time.Now()
			return true
		}
	}
	return false
}

// DeleteTask удаляет задачу
func (dp *DailyPlanner) DeleteTask(id int) bool {
	for i, task := range dp.Tasks {
		if task.ID == id {
			dp.Tasks = append(dp.Tasks[:i], dp.Tasks[i+1:]...)
			dp.UpdatedAt = time.Now()
			return true
		}
	}
	return false
}

// SaveToFile сохраняет в JSON
func (dp *DailyPlanner) SaveToFile(filename string) error {
	data, err := json.MarshalIndent(dp, "", "  ")
	if err != nil {
		return fmt.Errorf("ошибка при преобразовании в JSON: %v", err)
	}

	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return fmt.Errorf("ошибка при записи в файл: %v", err)
	}

	return nil
}

// LoadFromFile загружает из JSON
func LoadFromFile(filename string) (*DailyPlanner, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return NewDailyPlanner(), nil
		}
		return nil, fmt.Errorf("ошибка при чтении файла: %v", err)
	}

	var planner DailyPlanner
	err = json.Unmarshal(data, &planner)
	if err != nil {
		return nil, fmt.Errorf("ошибка при разборе JSON: %v", err)
	}

	return &planner, nil
}

// ShowTasks показывает задачи с фильтрацией
func (dp *DailyPlanner) ShowTasks(filter string) {
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Printf("📒 ЕЖЕДНЕВНИК (всего задач: %d)\n", len(dp.Tasks))
	fmt.Printf("📅 Обновлено: %s\n", dp.UpdatedAt.Format("02.01.2006 15:04"))
	fmt.Println(strings.Repeat("=", 50))

	if len(dp.Tasks) == 0 {
		fmt.Println("📭 Задач пока нет. Добавьте первую!")
		return
	}

	for _, task := range dp.Tasks {
		// Фильтрация
		if filter == "completed" && !task.Completed {
			continue
		}
		if filter == "pending" && task.Completed {
			continue
		}
		if filter == "active" && task.Completed {
			continue
		}

		// Символы статуса
		status := "□"
		if task.Completed {
			status = "✓"
		}

		// Приоритет
		priority := "  "
		switch task.Priority {
		case 1:
			priority = "🔴"
		case 2:
			priority = "🟡"
		case 3:
			priority = "🟢"
		}

		// Вывод основной информации
		fmt.Printf("\n%s%s [%d] %s", status, priority, task.ID, task.Title)

		// Дата выполнения
		if !task.DueDate.IsZero() {
			now := time.Now()
			if task.DueDate.Before(now) && !task.Completed {
				fmt.Printf(" ⚠️ ПРОСРОЧЕНО! (до %s)", task.DueDate.Format("02.01"))
			} else {
				fmt.Printf(" 📅 до %s", task.DueDate.Format("02.01.2006"))
			}
		}

		// Описание
		if task.Description != "" {
			fmt.Printf("\n   📝 %s", task.Description)
		}

		// Теги
		if len(task.Tags) > 0 {
			fmt.Printf("\n   🏷️  ")
			for _, tag := range task.Tags {
				fmt.Printf("#%s ", tag)
			}
		}

		fmt.Println()
	}
}
