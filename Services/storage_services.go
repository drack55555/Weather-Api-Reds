package services

import (
	"database/sql"
	"log"
	"time"

	"errors"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrInvalidPassword = errors.New("invalid password")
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

	usersTableSQL := `
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL
		);`

	_, err = s.db.Exec(usersTableSQL)
	if err != nil {
		log.Printf("Error creating Users Table: %v", err)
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

func (s *StorageService) CreateUserinDB(password string, username string) error {
	password_hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Error in encrypting the password: %v", err)
		return err
	}

	insertSQL := `INSERT INTO users (username, password_hash) VALUES (?,?)`

	_, err = s.db.Exec(insertSQL, username, string(password_hash))
	if err != nil {
		// This error will probably happen if the 'username' is not unique
		// (which is exactly what we want).
		log.Printf("Failed to create user in database: %v", err)
		return err
	}

	log.Printf("Successfully created user: %s", username)
	return nil
}

func (s *StorageService) ValidateUser(userName string, password string) (int64, error) {
	var passHash string
	var userID int64

	if userName == "" || password == "" {
		return 0, ErrInvalidPassword
	}

	fetchQuery := `SELECT id, password_hash FROM users WHERE username = ?`

	err := s.db.QueryRow(fetchQuery, userName).Scan(&userID, &passHash)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, ErrUserNotFound
		}
		log.Printf("Database query error: %v", err)
		return 0, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(passHash), []byte(password))
	if err != nil {
		if err == bcrypt.ErrMismatchedHashAndPassword {
			return 0, ErrInvalidPassword
		}
		log.Printf("Bcrypt compare error: %v", err)
		return 0, err
	}

	return userID, nil
}
