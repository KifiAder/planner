package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

// showMenu показывает главное меню
func showMenu() {
	clearScreen()
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("              ЕЖЕДНЕВНИК v1.0")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println("1. 📋 Показать все задачи")
	fmt.Println("2. ➕ Добавить задачу")
	fmt.Println("3. ✅ Отметить задачу выполненной")
	fmt.Println("4. ❌ Удалить задачу")
	fmt.Println("5. 🔍 Поиск по тегу")
	fmt.Println("6. 📊 Статистика")
	fmt.Println("7. 💾 Сохранить и выйти")
	fmt.Println("8. 🚪 Выйти без сохранения")
	fmt.Println(strings.Repeat("-", 50))
	fmt.Print("Выберите действие (1-8): ")
}

// clearScreen очищает экран
func clearScreen() {
	fmt.Print("\033[H\033[2J") // ANSI коды для очистки экрана
}

// MainMenu запускает главное меню
func MainMenu() {
	const filename = "planner.json"

	// Загружаем ежедневник
	planner, err := LoadFromFile(filename)
	if err != nil {
		fmt.Printf("⚠️  Ошибка загрузки: %v\n", err)
		fmt.Println("Создаю новый ежедневник...")
		planner = NewDailyPlanner()
		time.Sleep(2 * time.Second)
	}

	reader := bufio.NewReader(os.Stdin)

	for {
		showMenu()

		input, _ := reader.ReadString('\n')
		choice := strings.TrimSpace(input)

		switch choice {
		case "1":
			planner.ShowTasks("all")
			pause(reader)
		case "2":
			addTaskInteractive(planner, reader)
		case "3":
			completeTaskInteractive(planner, reader)
			pause(reader)
		case "4":
			deleteTaskInteractive(planner, reader)
			pause(reader)
		case "5":
			searchByTagInteractive(planner, reader)
			pause(reader)
		case "6":
			showStatistics(planner)
			pause(reader)
		case "7":
			err := planner.SaveToFile(filename)
			if err != nil {
				fmt.Printf("❌ Ошибка сохранения: %v\n", err)
			} else {
				fmt.Println("✅ Данные сохранены. До свидания!")
			}
			return
		case "8":
			fmt.Println("🚪 Выход без сохранения...")
			return
		default:
			fmt.Println("❌ Неверный выбор. Попробуйте снова.")
			time.Sleep(1 * time.Second)
		}
	}
}

// pause ждет нажатия Enter
func pause(reader *bufio.Reader) {
	fmt.Print("\nНажмите Enter для продолжения...")
	reader.ReadString('\n')
}

// addTaskInteractive - интерактивное добавление задачи
func addTaskInteractive(planner *DailyPlanner, reader *bufio.Reader) {
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("➕ ДОБАВЛЕНИЕ НОВОЙ ЗАДАЧИ")
	fmt.Println(strings.Repeat("=", 50))

	// Название
	fmt.Print("📝 Название задачи: ")
	title, _ := reader.ReadString('\n')
	title = strings.TrimSpace(title)

	if title == "" {
		fmt.Println("❌ Название не может быть пустым!")
		return
	}

	// Описание
	fmt.Print("📄 Описание (можно оставить пустым): ")
	description, _ := reader.ReadString('\n')
	description = strings.TrimSpace(description)

	// Приоритет
	priority := getPriorityInteractive(reader)

	// Дата
	dueDate := getDateInteractive(reader)

	// Теги
	tags := getTagsInteractive(reader)

	// Добавляем
	planner.AddTask(title, description, priority, dueDate, tags)
	fmt.Printf("✅ Задача '%s' успешно добавлена!\n", title)
}

// getPriorityInteractive - выбор приоритета
func getPriorityInteractive(reader *bufio.Reader) int {
	for {
		fmt.Println("\n🎯 Приоритет задачи:")
		fmt.Println("1. 🔴 Высокий")
		fmt.Println("2. 🟡 Средний")
		fmt.Println("3. 🟢 Низкий")
		fmt.Print("Выберите приоритет (1-3): ")

		input, _ := reader.ReadString('\n')
		choice := strings.TrimSpace(input)

		switch choice {
		case "1":
			return 1
		case "2":
			return 2
		case "3":
			return 3
		default:
			fmt.Println("❌ Неверный выбор. Попробуйте снова.")
		}
	}
}

// getDateInteractive - ввод даты
func getDateInteractive(reader *bufio.Reader) time.Time {
	for {
		fmt.Print("\n📅 Дата выполнения (ДД.ММ.ГГГГ или Enter для пропуска): ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "" {
			return time.Time{}
		}

		date, err := time.Parse("02.01.2006", input)
		if err != nil {
			fmt.Println("❌ Неверный формат даты. Попробуйте снова.")
			continue
		}

		return date
	}
}

// getTagsInteractive - ввод тегов
func getTagsInteractive(reader *bufio.Reader) []string {
	fmt.Print("🏷️  Теги (через запятую: работа,важное): ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	if input == "" {
		return []string{}
	}

	tags := strings.Split(input, ",")
	for i := range tags {
		tags[i] = strings.TrimSpace(tags[i])
	}

	return tags
}

// completeTaskInteractive - отметить задачу выполненной
func completeTaskInteractive(planner *DailyPlanner, reader *bufio.Reader) {
	if len(planner.Tasks) == 0 {
		fmt.Println("📭 Нет задач для отметки.")
		return
	}

	planner.ShowTasks("pending")
	fmt.Print("\n✅ Введите ID задачи для отметки выполненной: ")

	input, _ := reader.ReadString('\n')
	idStr := strings.TrimSpace(input)

	var id int
	_, err := fmt.Sscanf(idStr, "%d", &id)
	if err != nil {
		fmt.Println("❌ Неверный ID.")
		return
	}

	if planner.CompleteTask(id) {
		fmt.Println("✅ Задача отмечена как выполненная!")
	} else {
		fmt.Println("❌ Задача с таким ID не найдена.")
	}
}

// deleteTaskInteractive - удаление задачи
func deleteTaskInteractive(planner *DailyPlanner, reader *bufio.Reader) {
	if len(planner.Tasks) == 0 {
		fmt.Println("📭 Нет задач для удаления.")
		return
	}

	planner.ShowTasks("all")
	fmt.Print("\n❌ Введите ID задачи для удаления: ")

	input, _ := reader.ReadString('\n')
	idStr := strings.TrimSpace(input)

	var id int
	_, err := fmt.Sscanf(idStr, "%d", &id)
	if err != nil {
		fmt.Println("❌ Неверный ID.")
		return
	}

	if planner.DeleteTask(id) {
		fmt.Println("✅ Задача удалена!")
	} else {
		fmt.Println("❌ Задача с таким ID не найдена.")
	}
}

// searchByTagInteractive - поиск по тегу
func searchByTagInteractive(planner *DailyPlanner, reader *bufio.Reader) {
	if len(planner.Tasks) == 0 {
		fmt.Println("📭 Нет задач для поиска.")
		return
	}

	allTags := getAllTags(planner)
	if len(allTags) == 0 {
		fmt.Println("📭 Нет задач с тегами.")
		return
	}

	fmt.Println("\n🏷️  Доступные теги:")
	for tag := range allTags {
		fmt.Printf("- %s\n", tag)
	}

	fmt.Print("\n🔍 Введите тег для поиска: ")
	tagInput, _ := reader.ReadString('\n')
	tag := strings.TrimSpace(tagInput)

	if tag == "" {
		return
	}

	fmt.Printf("\n" + strings.Repeat("=", 50))
	fmt.Printf("🔍 Результаты поиска: #%s\n", tag)
	fmt.Println(strings.Repeat("=", 50))

	found := false
	for _, task := range planner.Tasks {
		for _, taskTag := range task.Tags {
			if strings.EqualFold(taskTag, tag) {
				status := "□"
				if task.Completed {
					status = "✓"
				}
				fmt.Printf("\n%s [%d] %s", status, task.ID, task.Title)
				found = true
				break
			}
		}
	}

	if !found {
		fmt.Println("📭 Задачи с таким тегом не найдены.")
	}
}

// getAllTags - получить все уникальные теги
func getAllTags(planner *DailyPlanner) map[string]bool {
	tags := make(map[string]bool)
	for _, task := range planner.Tasks {
		for _, tag := range task.Tags {
			tags[tag] = true
		}
	}
	return tags
}

// showStatistics - показать статистику
func showStatistics(planner *DailyPlanner) {
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("📊 СТАТИСТИКА")
	fmt.Println(strings.Repeat("=", 50))

	total := len(planner.Tasks)
	if total == 0 {
		fmt.Println("📭 Задач пока нет.")
		return
	}

	completed := 0
	pending := 0
	overdue := 0
	highPriority := 0

	now := time.Now()
	for _, task := range planner.Tasks {
		if task.Completed {
			completed++
		} else {
			pending++
			if !task.DueDate.IsZero() && task.DueDate.Before(now) {
				overdue++
			}
		}

		if task.Priority == 1 {
			highPriority++
		}
	}

	fmt.Printf("📈 Всего задач: %d\n", total)
	fmt.Printf("✅ Выполнено: %d (%.0f%%)\n", completed, float64(completed)/float64(total)*100)
	fmt.Printf("⏳ Осталось: %d (%.0f%%)\n", pending, float64(pending)/float64(total)*100)
	fmt.Printf("⚠️  Просрочено: %d\n", overdue)
	fmt.Printf("🔴 Высокий приоритет: %d\n", highPriority)

	if tagStats := getTagStatistics(planner); len(tagStats) > 0 {
		fmt.Println("\n🏷️  Популярные теги:")
		for tag, count := range tagStats {
			fmt.Printf("- #%s: %d задач\n", tag, count)
		}
	}
}

// getTagStatistics - статистика по тегам
func getTagStatistics(planner *DailyPlanner) map[string]int {
	tagStats := make(map[string]int)
	for _, task := range planner.Tasks {
		for _, tag := range task.Tags {
			tagStats[tag]++
		}
	}
	return tagStats
}
