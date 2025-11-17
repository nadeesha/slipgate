package auth

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"sync"

	_ "github.com/lib/pq"
)

const (
	Schema     = "styr"
	RolesTable = "styr_roles"
	UsersTable = "styr_users"
)

type Role struct {
	RoleName string
	Config   json.RawMessage
}

type User struct {
	UserName     string
	PasswordHash string
	RoleName     string
}

var (
	roles map[string]*Role
	users map[string]*User
	mu    sync.RWMutex
)

func init() {
	roles = make(map[string]*Role)
	users = make(map[string]*User)
}

// Load connects to the database and loads all roles and users into memory
func Load(connectionString string) error {
	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	if err := loadRoles(db); err != nil {
		return fmt.Errorf("failed to load roles: %w", err)
	}

	if err := loadUsers(db); err != nil {
		return fmt.Errorf("failed to load users: %w", err)
	}

	return nil
}

func loadRoles(db *sql.DB) error {
	query := fmt.Sprintf("SELECT role_name, config FROM %s.%s", Schema, RolesTable)
	rows, err := db.Query(query)
	if err != nil {
		return err
	}
	defer rows.Close()

	mu.Lock()
	defer mu.Unlock()

	roles = make(map[string]*Role)
	for rows.Next() {
		var role Role
		if err := rows.Scan(&role.RoleName, &role.Config); err != nil {
			return err
		}
		roles[role.RoleName] = &role
	}

	return rows.Err()
}

func loadUsers(db *sql.DB) error {
	query := fmt.Sprintf("SELECT user_name, password_hash, role_name FROM %s.%s", Schema, UsersTable)
	rows, err := db.Query(query)
	if err != nil {
		return err
	}
	defer rows.Close()

	mu.Lock()
	defer mu.Unlock()

	users = make(map[string]*User)
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.UserName, &user.PasswordHash, &user.RoleName); err != nil {
			return err
		}
		users[user.UserName] = &user
	}

	return rows.Err()
}

func GetRole(name string) (*Role, bool) {
	mu.RLock()
	defer mu.RUnlock()
	role, ok := roles[name]
	return role, ok
}

func GetUser(name string) (*User, bool) {
	mu.RLock()
	defer mu.RUnlock()
	user, ok := users[name]
	return user, ok
}

func GetAllRoles() map[string]*Role {
	mu.RLock()
	defer mu.RUnlock()
	rolesCopy := make(map[string]*Role, len(roles))
	for k, v := range roles {
		rolesCopy[k] = v
	}
	return rolesCopy
}

func GetAllUsers() map[string]*User {
	mu.RLock()
	defer mu.RUnlock()
	usersCopy := make(map[string]*User, len(users))
	for k, v := range users {
		usersCopy[k] = v
	}
	return usersCopy
}
