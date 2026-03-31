package main

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

type TeacherInfo struct {
	FullName string
	Subject  string
}

func main() {
	// When run on the server host, postgres is exposed on port 5433
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://directus_user:SuperSecureDBPassword@localhost:5433/ai_coach?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		fmt.Printf("Failed to open DB: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		fmt.Printf("Failed to connect to DB: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Connected to database ✅")

	teachers := []TeacherInfo{
		{"Tina Asnake Belaynehe", "Teacher"},
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	csvFile, err := os.Create("/tmp/teachers_credentials.csv")
	if err != nil {
		fmt.Println("Error creating CSV:", err)
		return
	}
	defer csvFile.Close()

	writer := csv.NewWriter(csvFile)
	writer.Write([]string{"Full Name", "Subject", "Username", "Password"})

	for _, t := range teachers {
		cleanName := strings.ReplaceAll(t.FullName, "/", "")
		parts := strings.Fields(cleanName)
		firstName := parts[0]
		lastName := ""
		username := strings.ToLower(firstName)

		if len(parts) > 1 {
			lastName = strings.Join(parts[1:], " ")
			username += "_" + strings.ToLower(parts[1])
		}

		password := generatePassword(rng)

		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			fmt.Printf("❌ Failed to hash password for %s: %v\n", t.FullName, err)
			continue
		}

		_, err = db.Exec(`
			INSERT INTO users (username, first_name, last_name, password_hash, role, language_preference, email_verified)
			VALUES ($1, $2, $3, $4, 'teacher', 'en', false)
			ON CONFLICT (username) DO NOTHING
		`, username, firstName, lastName, string(hash))

		if err != nil {
			fmt.Printf("❌ Failed to insert %s: %v\n", t.FullName, err)
			continue
		}

		fmt.Printf("✅ Created: %-32s | Username: %-22s | Password: %s\n", t.FullName, username, password)
		writer.Write([]string{t.FullName, t.Subject, username, password})
	}

	writer.Flush()
	fmt.Println("\nDone! Credentials saved to /tmp/teachers_credentials.csv")
}

func generatePassword(r *rand.Rand) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 10)
	for i := range b {
		b[i] = charset[r.Intn(len(charset))]
	}
	return string(b)
}
