package scanner

import (
	"fmt"
	"todoapp/todo"
)

func printResult(result string) {
	fmt.Println("Результат выполнения команды:", result)
	fmt.Println("")
}

func printPrompt() {
	fmt.Print("Введите команду: ")
}

func printExit() {
	fmt.Println("Заверешние работы , до скорого")
}

func printAdd(title string) {
	fmt.Println("Задача '" + title + "' успешно добавлено")
	fmt.Println("")
}

func printTasks(tasks map[string]todo.Task) {
	fmt.Println("Список дел:", tasks)
	fmt.Println("")
}

func printDone(title string) {
	fmt.Println("Задача '" + title + "' помечена как выполненная")
	fmt.Println("")
}

func printDel(title string) {
	fmt.Println("Задача '" + title + "' успешно удалена")
	fmt.Println("")
}

func printHelp() {
	fmt.Println("Список команд:")
	fmt.Println("1. help")
	fmt.Println("-- эта команда позволяет узнать доступные команды")
	fmt.Println("")
	fmt.Println("2. add {заголовок задачи} {текст задачи}")
	fmt.Println("-- эта команда позволяет добавлять новые задачи")
	fmt.Println("")
	fmt.Println("3. list")
	fmt.Println("-- эта команда позволяет получить полный список задач")
	fmt.Println("")
	fmt.Println("4. del {заголовок текущей задачи}")
	fmt.Println("-- эта команда позволяет удалить задачу")
	fmt.Println("")
	fmt.Println("5. done {заголовок текущей задачи}")
	fmt.Println("-- эта команда позволяет отметить задачу выполненной")
	fmt.Println("")
	fmt.Println("6. events")
	fmt.Println("-- эта команда позволяет получить список всех событий")
	fmt.Println("")
	fmt.Println("7. exit")
	fmt.Println("-- эта команда позволяет завершить задачу")
	fmt.Println("")
}

func printEvents(events []Event) {
	fmt.Println("События:", events)
	fmt.Println("")
}
