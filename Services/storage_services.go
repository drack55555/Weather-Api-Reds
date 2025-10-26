package services

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type StorageService struct { // it will hold the database connection
	db *sql.DB
}

func NewStorageService(dbPath string) (*StorageService, error) {

	// Open connection pool, not now creating the connection, just open pool
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	// we ping the connection if alive, db exists or pass is correct or not
	//  before building the connection
	if err := db.Ping(); err != nil {
		return nil, err
	}

	storageService := &StorageService{
		db: db,
	}

	//Initialize and create the database tables if not exists.
	if err := storageService.initDB(); err != nil {
		return nil, err
	}

	// Step 3e: Return the fully initialized service.
	log.Println("Database connection successful and table initialized.")
	return storageService, nil

}

func (s *StorageService) initDB() error {
	createTableSQL := `
		CREATE TABLE  IF NOT EXISTS weather_logs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			city TEXT NOT NULL,
			temp FLOAT NOT NULL,
			timestamp DATETIME NOT NULL
	);`

	_, err := s.db.Exec(createTableSQL) // here pool is used to build the connection and execute the query

	if err != nil {
		log.Printf("Error Creating Database table %v", err)
		return err
	}

	return nil

}

func (s *StorageService) LogRequest(city string, temp float64) error {

	//We use `?` as a secure placeholder for our values.
	// This prevents a major security vulnerability called SQL Injection
	insertSQL := `INSERT INTO weather_logs (city, temp, timestamp) VALUES (?, ?, ?)`

	timestamp := time.Now()

	//Execute the SQL command.
	// The database driver will safely insert them into the `?` placeholders.
	_, err := s.db.Exec(insertSQL, city, temp, timestamp)

	if err != nil {
		// If the insert fails, log it and return the error.
		log.Printf("Error logging request to database: %v", err)
		return err
	}

	return nil
}
