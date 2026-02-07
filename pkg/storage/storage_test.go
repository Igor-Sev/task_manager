package storage

import (
	"testing"
)

func TestStorage_NewTask(t *testing.T) {
	// 1. Настройка: подключаемся к тестовой БД
	connString := "postgres://postgres:2808@localhost:5432/tasks?sslmode=disable"
	db, err := New(connString)
	if err != nil {
		t.Fatalf("не удалось подключиться к БД: %v", err)
	}
	defer db.Close()

	// 2. Данные для теста
	task := Task{
		Title:   "Тестовая задача",
		Content: "Проверка из storage_test.go",
	}

	// 3. Выполнение действия
	id, err := db.NewTask(task)

	// 4. Проверка результата
	if err != nil {
		t.Errorf("NewTask() вернул ошибку: %v", err)
	}
	if id == 0 {
		t.Error("NewTask() вернул ID = 0, ожидался уникальный ID")
	}
}

func TestStorage_Tasks(t *testing.T) {
	connString := "postgres://postgres:2808@localhost:5432/tasks?sslmode=disable"
	db, _ := New(connString)
	defer db.Close()

	// Таблица сценариев
	tests := []struct {
		name     string
		taskID   int
		authorID int
	}{
		{"Получение всех задач", 0, 0},
		{"Фильтр по конкретной задаче", 1, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := db.Tasks(tt.taskID, tt.authorID)
			if err != nil {
				t.Errorf("Tasks() ошибка в сценарии '%s': %v", tt.name, err)
			}
		})
	}
}
