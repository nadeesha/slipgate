package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s <username> <password>\n", os.Args[0])
		os.Exit(1)
	}

	username := os.Args[1]
	password := os.Args[2]

	connStr := "postgresql://serviceuser:servicepass@localhost:5432/slipgate_db?sslmode=disable"
	if envConn := os.Getenv("DATABASE_URL"); envConn != "" {
		connStr = envConn
	}

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting to database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		fmt.Fprintf(os.Stderr, "Error pinging database: %v\n", err)
		fmt.Fprintf(os.Stderr, "Make sure the database is running: make dev-db-up\n")
		os.Exit(1)
	}

	var storedHash string
	var roleName string
	err = db.QueryRow("SELECT password_hash, role_name FROM slipgate.slipgate_users WHERE user_name = $1", username).Scan(&storedHash, &roleName)
	if err == sql.ErrNoRows {
		fmt.Printf("❌ User '%s' not found in database\n", username)
		fmt.Println("\nAvailable users:")
		rows, _ := db.Query("SELECT user_name, role_name FROM slipgate.slipgate_users")
		defer rows.Close()
		for rows.Next() {
			var u, r string
			rows.Scan(&u, &r)
			fmt.Printf("  - %s (%s)\n", u, r)
		}
		os.Exit(1)
	} else if err != nil {
		fmt.Fprintf(os.Stderr, "Error querying user: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("User: %s\n", username)
	fmt.Printf("Role: %s\n", roleName)
	fmt.Printf("Stored Hash: %s\n", storedHash)
	fmt.Printf("Testing Password: %s\n", password)
	fmt.Println()

	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password))
	if err == nil {
		fmt.Println("✅ PASSWORD MATCHES! Authentication should work.")
	} else {
		fmt.Println("❌ PASSWORD DOES NOT MATCH!")
		fmt.Printf("   Error: %v\n", err)
		fmt.Println()

		fmt.Println("Generating fresh hash for comparison...")
		newHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating hash: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Fresh Hash: %s\n", string(newHash))
		fmt.Println()

		err = bcrypt.CompareHashAndPassword(newHash, []byte(password))
		if err == nil {
			fmt.Println("✅ Fresh hash works correctly with the password")
			fmt.Println()
			fmt.Println("To fix the issue, update the database:")
			fmt.Printf("  psql \"postgresql://serviceuser:servicepass@localhost:5432/slipgate_db?sslmode=disable\" -c \\\n")
			fmt.Printf("    \"UPDATE slipgate.slipgate_users SET password_hash = '%s' WHERE user_name = '%s';\"\n", string(newHash), username)
		}
	}
}
