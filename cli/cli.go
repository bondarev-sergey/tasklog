package cli

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"tasklog/storage"
	"tasklog/task"
	"time"
)

func Start() {
	store := storage.NewFileStorage("tasks.json")
	tm := task.NewEmptyTaskManager()

	if loadedTasks, err := store.Load(); err == nil {
		tm = task.NewTaskManager(loadedTasks)
	}

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n📋 Меню:")
		fmt.Println("1. Добавить задачу")
		fmt.Println("2. Показать задачи")
		fmt.Println("3. Отметить задачу как выполненную")
		fmt.Println("4. Сохранить и выйти")
		fmt.Print("Выберите действие: ")

		scanner.Scan()
		choice := scanner.Text()

		switch choice {
		case "1":
			addTask(scanner, tm)
		case "2":
			showTasks(tm)
		case "3":
			markTaskDone(scanner, tm)
		case "4":
			SaveAndExit(store, tm)
			return
		default:
			fmt.Println("Неверный выбор. Попробуйте снова.")
		}
	}
}

func addTask(scanner *bufio.Scanner, tm *task.TaskManager) {
	fmt.Print("Введите название задачи: ")
	scanner.Scan()
	title := scanner.Text()

	fmt.Print("Введите описание (опционально): ")
	scanner.Scan()
	description := scanner.Text()

	newTask := tm.AddTask(title, description)
	fmt.Printf("✅ Задача добавлена: %s (ID: %d)\n", newTask.Title, newTask.ID)
}

func showTasks(tm *task.TaskManager) {
	tasks := tm.GetTasks()
	if len(tasks) == 0 {
		fmt.Println("📭 Нет задач.")
		return
	}

	fmt.Println("\n📋 Список задач:")
	for _, t := range tasks {
		fmt.Printf("ID: %d | %s | %s | %s\n", t.ID, t.Title, t.Status, t.CreatedAt.Format(time.DateTime))
	}
}

func markTaskDone(scanner *bufio.Scanner, tm *task.TaskManager) {
	fmt.Print("Введите ID задачи для завершения: ")
	scanner.Scan()
	idStr := scanner.Text()
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("❌ Неверный ID.")
		return
	}

	targetTask := tm.GetTaskByID(id)
	if targetTask == nil {
		fmt.Println("❌ Задача не найдена.")
		return
	}

	targetTask.Complete()
	tm.UpdateTask(targetTask)
	fmt.Printf("✅ Задача '%s' отмечена как выполненная!\n", targetTask.Title)
}

func SaveAndExit(ts storage.TaskStorage, tm *task.TaskManager) {
	if err := ts.Save(tm.GetTasks()); err != nil {
		fmt.Printf("❌ Ошибка сохранения: %v\n", err)
	} else {
		fmt.Println("💾 Задачи сохранены. До встречи!")
	}
}
