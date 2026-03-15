package models

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type ToDoModel struct {
	ID          int    `json:"ID"`
	Name        string `json:"Name"`
	Description string
	Done        bool
	CreatedAt   time.Time
}

type ToDoModelRequest struct {
	Name        string
	Description string
}

type PropertyNotOptionalError struct {
	NameOfProperty string
	Message        string
}

func (e *PropertyNotOptionalError) Error() string {
	return fmt.Sprintf("Error! Value %s not optional!\n%s", e.NameOfProperty, e.Message)
}

type Store struct {
	db *sql.DB
}

func connect() (*Store, error) {
	psqlInfo := fmt.Sprintf("postgres://%s:%s@db:5432/mydatabase?sslmode=disable", os.Getenv("DB_USER"), os.Getenv("DB_PASS"))
	for i := 0; i < 10; i++ {
		db, err := sql.Open("pgx", psqlInfo)
		if err == nil {
			err = db.Ping()
		}
		if err == nil {
			store := &Store{db}
			return store, nil
		}
		time.Sleep(2 * time.Second)
	}
	return nil, errors.New("Error, could not connect to db")
}

func New() (*Store, error) {
	store, err := connect()
	if err != nil {
		return nil, err
	}
	if err := store.migrate(); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (t *ToDoModelRequest) Validate() error {
	if t.Name == "" {
		return &PropertyNotOptionalError{NameOfProperty: "Name"}
	}
	return nil
}

func (s *Store) migrate() error {
	query := `
	CREATE TABLE IF NOT EXISTS todos (
		id SERIAL PRIMARY KEY,
		title TEXT NOT NULL,
		description TEXT DEFAULT '',
		done BOOLEAN DEFAULT FALSE,
		created_at TIMESTAMP DEFAULT NOW()
	);`
	_, err := s.db.Exec(query)
	return err
}

func (s *Store) CreateToDo(reqData ToDoModelRequest) (*ToDoModel, error) {
	now := time.Now()
	var id int
	fmt.Println("Inside the Create To Do")
	sqlStatement := `
	INSERT INTO todos (title, description, created_at) 
	VALUES ($1, $2, $3)
	RETURNING id`
	err := s.db.QueryRow(sqlStatement, reqData.Name, reqData.Description, now).Scan(&id)
	if err != nil {
		return nil, err
	}
	fmt.Println("Passed the err")
	return &ToDoModel{
		ID:          int(id),
		Name:        reqData.Name,
		Description: reqData.Description,
	}, nil
}

func (s *Store) GetAllData() ([]ToDoModel, error) {
	rows, err := s.db.Query("SELECT id, title, description, done, created_at FROM todos ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	todoSlice := []ToDoModel{}
	for rows.Next() {
		var t ToDoModel
		err := rows.Scan(&t.ID, &t.Name, &t.Description, &t.Done, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		todoSlice = append(todoSlice, t)
	}

	return todoSlice, nil
}
