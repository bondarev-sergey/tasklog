package main

import (
	"fmt"
	"tasklog/cli"
)

func main() {
	fmt.Println("🚀 Добро пожаловать в TaskLog — ваш личный трекер задач!")
	fmt.Println("")

	// Запускаем CLI-интерфейс
	cli.Start()
}
