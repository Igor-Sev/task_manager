package main

import (
	"fmt"
	"log"
	"task_manager/pkg/storage"
)

func main() {

	connString := "postgres://postgres:2808@localhost:5432/tasks?sslmode=disable"

	// 1. Инициализация хранилища
	db, err := storage.New(connString)
	if err != nil {
		log.Fatalf("Не удалось подключиться к БД: %v", err)
	}
	defer db.Close()

	// 2. Создание новой задачи
	fmt.Println("Создаем задачу...")
	newTask := storage.Task{
		Title:   "Изучить Go и SQL",
		Content: "Завершить практическое задание по базам данных",
	}

	id, err := db.NewTask(newTask)
	if err != nil {
		log.Fatalf("Ошибка при создании задачи: %v", err)
	}
	fmt.Printf("Задача успешно создана! ID: %d\n", id)

	// 3. Получение списка всех задач
	fmt.Println("Список задач в базе:")
	tasks, err := db.Tasks(0, 0)
	if err != nil {
		log.Fatalf("Ошибка при получении списка задач: %v", err)
	}

	for _, t := range tasks {
		fmt.Printf("[%d] %s: %s\n", t.ID, t.Title, t.Content)
	}

	// 4. Проверка массового создания задач
	fmt.Println("Массовое создание задач...")
	tasksBatch := []storage.Task{
		{Title: "Задача 1", Content: "Описание 1"},
		{Title: "Задача 2", Content: "Описание 2"},
		{Title: "Задача 3", Content: "Описание 3"},
	}

	err = db.CreateTasks(tasksBatch)
	if err != nil {
		log.Fatalf("Ошибка при массовом создании: %v", err)
	}
	fmt.Println("Массив задач успешно добавлен!")

	// Снова выведем список, чтобы увидеть обновленные данные
	fmt.Println("Обновленный список задач:")
	allTasks, _ := db.Tasks(0, 0)
	for _, t := range allTasks {
		fmt.Printf("[%d] %s\n", t.ID, t.Title)
	}

	// 5. Удаление задачи
	fmt.Println("Удаляем задачу с ID 1...")
	err = db.DeleteTask(1)
	if err != nil {
		log.Fatalf("Ошибка при удалении задачи: %v", err)
	}
	fmt.Println("Задача успешно удалена!")

	// Итоговая проверка списка
	fmt.Println("Список после удаления:")
	finalTasks, _ := db.Tasks(0, 0)
	for _, t := range finalTasks {
		fmt.Printf("[%d] %s\n", t.ID, t.Title)
	}
}
