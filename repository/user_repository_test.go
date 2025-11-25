// repository/user_repository_test.go
package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"testcontainers-demo/models"
)

// Global test database connection
var testDB *sql.DB

// TestMain sets up the test environment
// This runs ONCE before all tests in this package
func TestMain(m *testing.M) {
	ctx := context.Background()

	// Create a PostgreSQL container
	postgresContainer, err := postgres.RunContainer(ctx,
		testcontainers.WithImage("postgres:15-alpine"),
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("testuser"),
		postgres.WithPassword("testpass"),
		postgres.WithInitScripts("../migrations/init.sql"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(5*time.Second)),
	)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start container: %v\n", err)
		os.Exit(1)
	}

	// Ensure container is terminated at the end
	defer func() {
		if err := postgresContainer.Terminate(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to terminate container: %v\n", err)
		}
	}()

	// Get connection string
	connStr, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to get connection string: %v\n", err)
		os.Exit(1)
	}

	// Connect to the database
	testDB, err = sql.Open("postgres", connStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to connect to database: %v\n", err)
		os.Exit(1)
	}

	// Verify connection
	if err = testDB.Ping(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to ping database: %v\n", err)
		os.Exit(1)
	}

	// Run tests
	code := m.Run()

	// Cleanup
	testDB.Close()
	os.Exit(code)
}

// TestGetByID tests retrieving a user by ID
func TestGetByID(t *testing.T) {
	repo := NewUserRepository(testDB)

	// Test case 1: User exists (from init.sql)
	t.Run("User Exists", func(t *testing.T) {
		user, err := repo.GetByID(1)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}

		if user.Email != "alice@example.com" {
			t.Errorf("Expected email 'alice@example.com', got: %s", user.Email)
		}

		if user.Name != "Alice Smith" {
			t.Errorf("Expected name 'Alice Smith', got: %s", user.Name)
		}
	})

	// Test case 2: User does not exist
	t.Run("User Not Found", func(t *testing.T) {
		_, err := repo.GetByID(9999)
		if err == nil {
			t.Fatal("Expected error for non-existent user, got nil")
		}
	})
}

// TestGetByEmail tests retrieving a user by email
func TestGetByEmail(t *testing.T) {
	repo := NewUserRepository(testDB)

	t.Run("User Exists", func(t *testing.T) {
		user, err := repo.GetByEmail("bob@example.com")
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}

		if user.Name != "Bob Johnson" {
			t.Errorf("Expected name 'Bob Johnson', got: %s", user.Name)
		}
	})

	t.Run("User Not Found", func(t *testing.T) {
		_, err := repo.GetByEmail("nonexistent@example.com")
		if err == nil {
			t.Fatal("Expected error for non-existent email, got nil")
		}
	})
}

// TestCreate tests user creation
func TestCreate(t *testing.T) {
	repo := NewUserRepository(testDB)

	t.Run("Create New User", func(t *testing.T) {
		user, err := repo.Create("charlie@example.com", "Charlie Brown")
		if err != nil {
			t.Fatalf("Failed to create user: %v", err)
		}

		if user.ID == 0 {
			t.Error("Expected non-zero ID for created user")
		}

		if user.Email != "charlie@example.com" {
			t.Errorf("Expected email 'charlie@example.com', got: %s", user.Email)
		}

		if user.CreatedAt.IsZero() {
			t.Error("Expected non-zero created_at timestamp")
		}

		// Cleanup: delete the created user
		defer repo.Delete(user.ID)
	})

	t.Run("Create Duplicate Email", func(t *testing.T) {
		// Try to create user with existing email (from init.sql)
		_, err := repo.Create("alice@example.com", "Another Alice")
		if err == nil {
			t.Fatal("Expected error when creating user with duplicate email")
		}
	})
}

// TestUpdate tests user updates
func TestUpdate(t *testing.T) {
	repo := NewUserRepository(testDB)

	t.Run("Update Existing User", func(t *testing.T) {
		// First, create a user to update
		user, err := repo.Create("david@example.com", "David Davis")
		if err != nil {
			t.Fatalf("Failed to create test user: %v", err)
		}
		defer repo.Delete(user.ID)

		// Update the user
		err = repo.Update(user.ID, "david.updated@example.com", "David Updated")
		if err != nil {
			t.Fatalf("Failed to update user: %v", err)
		}

		// Verify the update
		updatedUser, err := repo.GetByID(user.ID)
		if err != nil {
			t.Fatalf("Failed to retrieve updated user: %v", err)
		}

		if updatedUser.Email != "david.updated@example.com" {
			t.Errorf("Expected email 'david.updated@example.com', got: %s", updatedUser.Email)
		}

		if updatedUser.Name != "David Updated" {
			t.Errorf("Expected name 'David Updated', got: %s", updatedUser.Name)
		}
	})

	t.Run("Update Non-Existent User", func(t *testing.T) {
		err := repo.Update(9999, "nobody@example.com", "Nobody")
		if err == nil {
			t.Fatal("Expected error when updating non-existent user")
		}
	})
}

// TestDelete tests user deletion
func TestDelete(t *testing.T) {
	repo := NewUserRepository(testDB)

	t.Run("Delete Existing User", func(t *testing.T) {
		// Create a user to delete
		user, err := repo.Create("temp@example.com", "Temporary User")
		if err != nil {
			t.Fatalf("Failed to create test user: %v", err)
		}

		// Delete the user
		err = repo.Delete(user.ID)
		if err != nil {
			t.Fatalf("Failed to delete user: %v", err)
		}

		// Verify deletion
		_, err = repo.GetByID(user.ID)
		if err == nil {
			t.Fatal("Expected error when retrieving deleted user")
		}
	})

	t.Run("Delete Non-Existent User", func(t *testing.T) {
		err := repo.Delete(9999)
		if err == nil {
			t.Fatal("Expected error when deleting non-existent user")
		}
	})
}

// TestList tests listing all users
func TestList(t *testing.T) {
	repo := NewUserRepository(testDB)

	users, err := repo.List()
	if err != nil {
		t.Fatalf("Failed to list users: %v", err)
	}

	// Should have at least 2 users from init.sql
	if len(users) < 2 {
		t.Errorf("Expected at least 2 users, got: %d", len(users))
	}

	// Verify first user
	if users[0].Email != "alice@example.com" {
		t.Errorf("Expected first user email 'alice@example.com', got: %s", users[0].Email)
	}
}

// ============== EXERCISE 3: Advanced Queries ==============

// TestFindByNamePattern tests pattern matching queries
func TestFindByNamePattern(t *testing.T) {
	repo := NewUserRepository(testDB)

	t.Run("Find by exact pattern", func(t *testing.T) {
		// Create test user
		user, err := repo.Create("smith.john@example.com", "John Smith")
		if err != nil {
			t.Fatalf("Failed to create test user: %v", err)
		}
		defer repo.Delete(user.ID)

		// Find by pattern
		users, err := repo.FindByNamePattern("%Smith%")
		if err != nil {
			t.Fatalf("Failed to find users by pattern: %v", err)
		}

		if len(users) == 0 {
			t.Error("Expected to find at least one user with 'Smith' in name")
		}

		foundSmith := false
		for _, u := range users {
			if strings.Contains(u.Name, "Smith") {
				foundSmith = true
				break
			}
		}

		if !foundSmith {
			t.Error("Did not find 'Smith' in results")
		}
	})

	t.Run("Find by case-insensitive pattern", func(t *testing.T) {
		// Create test user
		user, _ := repo.Create("test@example.com", "TestUser")
		defer repo.Delete(user.ID)

		// Find by lowercase pattern
		users, err := repo.FindByNamePattern("%testuser%")
		if err != nil {
			t.Fatalf("Failed to find users: %v", err)
		}

		if len(users) == 0 {
			t.Error("Expected case-insensitive search to work")
		}
	})

	t.Run("Find with no matches", func(t *testing.T) {
		users, err := repo.FindByNamePattern("%NonexistentPattern123%")
		if err != nil {
			t.Fatalf("Failed to search: %v", err)
		}

		if len(users) != 0 {
			t.Errorf("Expected no users, got: %d", len(users))
		}
	})
}

// TestCountUsers tests counting users
func TestCountUsers(t *testing.T) {
	repo := NewUserRepository(testDB)

	// Get initial count
	initialCount, err := repo.CountUsers()
	if err != nil {
		t.Fatalf("Failed to count users: %v", err)
	}

	if initialCount < 2 {
		t.Errorf("Expected at least 2 initial users, got: %d", initialCount)
	}

	// Create a new user
	user, err := repo.Create("counter@example.com", "Counter User")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	defer repo.Delete(user.ID)

	// Count again
	newCount, err := repo.CountUsers()
	if err != nil {
		t.Fatalf("Failed to count users: %v", err)
	}

	if newCount != initialCount+1 {
		t.Errorf("Expected count to increase by 1, got %d -> %d", initialCount, newCount)
	}

	// Delete user and verify count decreases
	repo.Delete(user.ID)
	finalCount, _ := repo.CountUsers()
	if finalCount != initialCount {
		t.Errorf("Expected count to return to %d, got: %d", initialCount, finalCount)
	}
}

// TestGetRecentUsers tests filtering by recent dates
func TestGetRecentUsers(t *testing.T) {
	repo := NewUserRepository(testDB)

	t.Run("Get users from last 30 days", func(t *testing.T) {
		// Create a recent user
		user, err := repo.Create("recent@example.com", "Recent User")
		if err != nil {
			t.Fatalf("Failed to create test user: %v", err)
		}
		defer repo.Delete(user.ID)

		// Get recent users (should include our new user)
		users, err := repo.GetRecentUsers(30)
		if err != nil {
			t.Fatalf("Failed to get recent users: %v", err)
		}

		if len(users) == 0 {
			t.Error("Expected to find recent users")
		}

		// Verify our user is in the list
		found := false
		for _, u := range users {
			if u.ID == user.ID {
				found = true
				break
			}
		}

		if !found {
			t.Error("Expected to find our created user in recent users")
		}
	})

	t.Run("Get users from last 1 day", func(t *testing.T) {
		users, err := repo.GetRecentUsers(1)
		if err != nil {
			t.Fatalf("Failed to get recent users: %v", err)
		}

		// Should have some users from today
		if len(users) == 0 {
			t.Error("Expected to find recent users from today")
		}
	})

	t.Run("Get users from last 0 days", func(t *testing.T) {
		users, err := repo.GetRecentUsers(0)
		if err != nil {
			t.Fatalf("Failed to get recent users: %v", err)
		}

		// With 0 days, might get some users depending on current time
		// Just verify the query works
		if users == nil {
			users = []models.User{} // Initialize to empty slice if nil
		}
	})
}

// ============== EXERCISE 4: Transaction Testing ==============

// TestTransactionCommit tests successful transaction commit
func TestTransactionCommit(t *testing.T) {
	// Create a transaction
	tx, err := testDB.Begin()
	if err != nil {
		t.Fatalf("Failed to start transaction: %v", err)
	}

	// Create test data within transaction
	query := "INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id, email, name, created_at"
	var user struct {
		ID        int
		Email     string
		Name      string
		CreatedAt time.Time
	}

	err = tx.QueryRow(query, "tx.success@example.com", "TX Success").Scan(&user.ID, &user.Email, &user.Name, &user.CreatedAt)
	if err != nil {
		tx.Rollback()
		t.Fatalf("Failed to insert in transaction: %v", err)
	}

	// Commit transaction
	err = tx.Commit()
	if err != nil {
		t.Fatalf("Failed to commit transaction: %v", err)
	}

	// Verify data was persisted
	repo := NewUserRepository(testDB)
	retrievedUser, err := repo.GetByID(user.ID)
	if err != nil {
		t.Fatalf("Failed to retrieve committed user: %v", err)
	}

	if retrievedUser.Email != "tx.success@example.com" {
		t.Error("Transaction data was not persisted")
	}

	// Cleanup
	defer repo.Delete(user.ID)
}

// TestTransactionRollback tests transaction rollback
func TestTransactionRollback(t *testing.T) {
	repo := NewUserRepository(testDB)

	// Count users before
	countBefore, err := repo.CountUsers()
	if err != nil {
		t.Fatalf("Failed to count users: %v", err)
	}

	// Start a transaction
	tx, err := testDB.Begin()
	if err != nil {
		t.Fatalf("Failed to start transaction: %v", err)
	}

	// Insert user in transaction
	query := "INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id"
	var userID int
	err = tx.QueryRow(query, "tx.rollback@example.com", "TX Rollback").Scan(&userID)
	if err != nil {
		tx.Rollback()
		t.Fatalf("Failed to insert in transaction: %v", err)
	}

	// Rollback transaction (intentionally don't commit)
	err = tx.Rollback()
	if err != nil {
		t.Fatalf("Failed to rollback transaction: %v", err)
	}

	// Verify count is unchanged
	countAfter, err := repo.CountUsers()
	if err != nil {
		t.Fatalf("Failed to count users: %v", err)
	}

	if countAfter != countBefore {
		t.Errorf("Expected count to remain %d, got %d", countBefore, countAfter)
	}

	// Verify user doesn't exist
	_, err = repo.GetByEmail("tx.rollback@example.com")
	if err == nil {
		t.Error("Expected user to not exist after rollback")
	}
}

// TestTransactionIsolation tests transaction isolation
func TestTransactionIsolation(t *testing.T) {
	repo := NewUserRepository(testDB)

	// Create a test user
	user, err := repo.Create("isolation@example.com", "Isolation Test")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	defer repo.Delete(user.ID)

	// Start a transaction and update the user
	tx, err := testDB.Begin()
	if err != nil {
		t.Fatalf("Failed to start transaction: %v", err)
	}

	// Update in transaction
	updateQuery := "UPDATE users SET name = $1 WHERE id = $2"
	_, err = tx.Exec(updateQuery, "Updated in TX", user.ID)
	if err != nil {
		tx.Rollback()
		t.Fatalf("Failed to update in transaction: %v", err)
	}

	// In another connection, user should still have old data
	retrievedUser, err := repo.GetByID(user.ID)
	if err != nil {
		t.Fatalf("Failed to retrieve user: %v", err)
	}

	// Verify we see the old data (isolation)
	if retrievedUser.Name == "Updated in TX" {
		t.Error("Expected isolation: should not see uncommitted changes")
	}

	// Commit transaction
	err = tx.Commit()
	if err != nil {
		t.Fatalf("Failed to commit transaction: %v", err)
	}

	// Now we should see updated data
	updatedUser, err := repo.GetByID(user.ID)
	if err != nil {
		t.Fatalf("Failed to retrieve updated user: %v", err)
	}

	if updatedUser.Name != "Updated in TX" {
		t.Error("Expected to see updated data after commit")
	}
}

// TestTableDrivenCRUD tests CRUD operations with table-driven tests
func TestTableDrivenCRUD(t *testing.T) {
	repo := NewUserRepository(testDB)

	testCases := []struct {
		name        string
		email       string
		userName    string
		expectError bool
	}{
		{
			name:        "Valid user",
			email:       "valid@example.com",
			userName:    "Valid User",
			expectError: false,
		},
		{
			name:        "Duplicate email",
			email:       "alice@example.com",
			userName:    "Duplicate",
			expectError: true,
		},
		{
			name:        "Valid with special chars",
			email:       "special+chars@example.com",
			userName:    "Special User!",
			expectError: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			user, err := repo.Create(tc.email, tc.userName)

			if tc.expectError && err == nil {
				t.Error("Expected error but got nil")
			}

			if !tc.expectError {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}

				if user != nil {
					defer repo.Delete(user.ID)

					if user.Email != tc.email {
						t.Errorf("Expected email %s, got %s", tc.email, user.Email)
					}

					if user.Name != tc.userName {
						t.Errorf("Expected name %s, got %s", tc.userName, user.Name)
					}
				}
			}
		})
	}
}

// ============== EXERCISE 5 PREPARATION: Serialization Helper ==============

// TestUserSerialization tests JSON serialization for caching
func TestUserSerialization(t *testing.T) {
	repo := NewUserRepository(testDB)

	user, err := repo.GetByID(1)
	if err != nil {
		t.Fatalf("Failed to get user: %v", err)
	}

	// Test JSON marshaling
	jsonData, err := json.Marshal(user)
	if err != nil {
		t.Fatalf("Failed to marshal user to JSON: %v", err)
	}

	// Test JSON unmarshaling
	var unmarshaledUser struct {
		ID        int       `json:"id"`
		Email     string    `json:"email"`
		Name      string    `json:"name"`
		CreatedAt time.Time `json:"created_at"`
	}

	err = json.Unmarshal(jsonData, &unmarshaledUser)
	if err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	if unmarshaledUser.ID != user.ID {
		t.Error("ID mismatch after serialization")
	}

	if unmarshaledUser.Email != user.Email {
		t.Error("Email mismatch after serialization")
	}

	if unmarshaledUser.Name != user.Name {
		t.Error("Name mismatch after serialization")
	}
}