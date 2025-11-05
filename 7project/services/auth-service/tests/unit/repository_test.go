package unit

import (
	"auth/models"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB() *gorm.DB {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&models.User{})
	return db
}

func TestUserRepository_Create(t *testing.T) {
	db := setupTestDB()

	user := models.User{
		Username: "testuser",
		Email:    "test@example.com",
	}
	user.SetPassword("password123")

	result := db.Create(&user)
	if result.Error != nil {
		t.Fatalf("failed to create user: %v", result.Error)
	}

	if user.ID == "" {
		t.Error("expected user ID to be generated")
	}

	if user.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}

func TestUserRepository_FindByEmail(t *testing.T) {
	db := setupTestDB()

	// Create user
	user := models.User{
		Username: "testuser",
		Email:    "test@example.com",
	}
	user.SetPassword("password123")
	db.Create(&user)

	// Find by email
	var foundUser models.User
	result := db.Where("email = ?", "test@example.com").First(&foundUser)

	if result.Error != nil {
		t.Fatalf("failed to find user: %v", result.Error)
	}

	if foundUser.Email != "test@example.com" {
		t.Errorf("expected email test@example.com, got %s", foundUser.Email)
	}

	if foundUser.Username != "testuser" {
		t.Errorf("expected username testuser, got %s", foundUser.Username)
	}
}

func TestUserRepository_FindByID(t *testing.T) {
	db := setupTestDB()

	// Create user
	user := models.User{
		Username: "testuser",
		Email:    "test@example.com",
	}
	user.SetPassword("password123")
	db.Create(&user)

	// Find by ID
	var foundUser models.User
	result := db.First(&foundUser, "id = ?", user.ID)

	if result.Error != nil {
		t.Fatalf("failed to find user: %v", result.Error)
	}

	if foundUser.ID != user.ID {
		t.Errorf("expected ID %s, got %s", user.ID, foundUser.ID)
	}
}

func TestUserRepository_Update(t *testing.T) {
	db := setupTestDB()

	// Create user
	user := models.User{
		Username: "testuser",
		Email:    "test@example.com",
	}
	user.SetPassword("password123")
	db.Create(&user)

	// Update username
	user.Username = "updateduser"
	result := db.Save(&user)

	if result.Error != nil {
		t.Fatalf("failed to update user: %v", result.Error)
	}

	// Verify update
	var updatedUser models.User
	db.First(&updatedUser, "id = ?", user.ID)

	if updatedUser.Username != "updateduser" {
		t.Errorf("expected username updateduser, got %s", updatedUser.Username)
	}
}

func TestUserRepository_Delete(t *testing.T) {
	db := setupTestDB()

	// Create user
	user := models.User{
		Username: "testuser",
		Email:    "test@example.com",
	}
	user.SetPassword("password123")
	db.Create(&user)

	// Delete user
	result := db.Delete(&user)
	if result.Error != nil {
		t.Fatalf("failed to delete user: %v", result.Error)
	}

	// Verify deletion
	var deletedUser models.User
	result = db.First(&deletedUser, "id = ?", user.ID)

	if result.Error != gorm.ErrRecordNotFound {
		t.Error("expected user to be deleted")
	}
}

func TestUserRepository_UniqueEmail(t *testing.T) {
	db := setupTestDB()

	// Create first user
	user1 := models.User{
		Username: "user1",
		Email:    "duplicate@example.com",
	}
	user1.SetPassword("password123")
	db.Create(&user1)

	// Try to create second user with same email
	user2 := models.User{
		Username: "user2",
		Email:    "duplicate@example.com",
	}
	user2.SetPassword("password456")
	result := db.Create(&user2)

	if result.Error == nil {
		t.Error("expected error for duplicate email, got none")
	}
}

func TestUserRepository_CountUsers(t *testing.T) {
	db := setupTestDB()

	// Create multiple users
	users := []models.User{
		{Username: "user1", Email: "user1@example.com"},
		{Username: "user2", Email: "user2@example.com"},
		{Username: "user3", Email: "user3@example.com"},
	}

	for i := range users {
		users[i].SetPassword("password123")
		db.Create(&users[i])
	}

	// Count users
	var count int64
	db.Model(&models.User{}).Count(&count)

	if count != 3 {
		t.Errorf("expected 3 users, got %d", count)
	}
}
