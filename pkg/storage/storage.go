package storage

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Storage — хранилище данных (пул соединений с БД).
type Storage struct {
	db *pgxpool.Pool
}

// New — конструктор, принимает строку подключения к БД.
func New(constr string) (*Storage, error) {

	db, err := pgxpool.New(context.Background(), constr)
	if err != nil {
		return nil, err
	}
	return &Storage{db: db}, nil
}

// Close закрывает соединение с БД.
func (s *Storage) Close() {
	s.db.Close()
}

// Task — структура задачи.
type Task struct {
	ID         int
	Opened     int64
	Closed     int64
	AuthorID   int
	AssignedID int
	Title      string
	Content    string
}

// Tasks возвращает список задач из БД с фильтрацией по id и автору.
func (s *Storage) Tasks(taskID, authorID int) ([]Task, error) {
	rows, err := s.db.Query(context.Background(), `
		SELECT 
			id, opened, closed, author_id, assigned_id, title, content
		FROM tasks
		WHERE ($1 = 0 OR id = $1) AND ($2 = 0 OR author_id = $2)
		ORDER BY id;
	`, taskID, authorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTasks(rows)
}

// NewTask создаёт новую задачу и возвращает её ID.
func (s *Storage) NewTask(t Task) (int, error) {
	var id int
	err := s.db.QueryRow(context.Background(), `
		INSERT INTO tasks (title, content, author_id, assigned_id)
		VALUES ($1, $2, $3, $4) RETURNING id;
		`, t.Title, t.Content, t.AuthorID, t.AssignedID).Scan(&id)
	return id, err
}

// UpdateTask обновляет задачу по ID.
func (s *Storage) UpdateTask(t Task) error {
	_, err := s.db.Exec(context.Background(), `
		UPDATE tasks 
		SET title = $1, content = $2 
		WHERE id = $3;
	`, t.Title, t.Content, t.ID)
	return err
}

// DeleteTask удаляет задачу по ID.
func (s *Storage) DeleteTask(id int) error {
	_, err := s.db.Exec(context.Background(), `
		DELETE FROM tasks WHERE id = $1;
	`, id)
	return err
}

// CreateTasks массово создает задачи (транзакция).
func (s *Storage) CreateTasks(tasks []Task) error {
	ctx := context.Background()
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, t := range tasks {
		_, err := tx.Exec(ctx, `
			INSERT INTO tasks (title, content, author_id, assigned_id)
			VALUES ($1, $2, $3, $4)`,
			t.Title, t.Content, t.AuthorID, t.AssignedID)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// Вспомогательная функция для чтения строк.
func scanTasks(rows pgx.Rows) ([]Task, error) {
	var tasks []Task
	for rows.Next() {
		var t Task
		err := rows.Scan(&t.ID, &t.Opened, &t.Closed, &t.AuthorID, &t.AssignedID, &t.Title, &t.Content)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}
