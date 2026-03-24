package repository

import (
	"context"
	"envdash/internal/model"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// setupTest connects to the database based on environment variables for test purposes.
func setupTest(t *testing.T) (*FirestoreRepository, context.Context) {
	projectID := os.Getenv("FIREBASE_PROJECT_ID")
	if projectID == "" {
		t.Skip("Skipping test: FIREBASE_PROJECT_ID not set in .env")
	}

	ctx := context.Background()
	repo, err := NewFirestoreRepository(ctx, projectID)
	if err != nil {
		t.Fatalf("Could not connect to Firestore: %v", err)
	}
	return repo, ctx
}

// TestFirestore_RegistrationCRUD tests full life cycle for one registration.
func TestFirestore_RegistrationCRUD(t *testing.T) {
	repo, ctx := setupTest(t)
	defer func() { _ = repo.Close() }()

	// Test create
	testReg := model.Registration{
		Country: "Testcountry",
		IsoCode: "TS",
	}

	id, err := repo.Create(ctx, testReg)
	assert.NoError(t, err)
	assert.NotEmpty(t, id)

	defer func() {
		_ = repo.Delete(ctx, id)
	}()

	// Test get
	retrieved, err := repo.Get(ctx, id)
	assert.NoError(t, err)
	assert.Equal(t, "Testcountry", retrieved.Country)
	assert.Equal(t, id, retrieved.ID)

	// Test update
	retrieved.Country = "UpdatedCountry"
	err = repo.Update(ctx, id, retrieved)
	assert.NoError(t, err)

	updated, _ := repo.Get(ctx, id)
	assert.Equal(t, "UpdatedCountry", updated.Country)

	// Test delete
	err = repo.Delete(ctx, id)
	assert.NoError(t, err)

	// Verify that it is deleted
	_, err = repo.Get(ctx, id)
	assert.Error(t, err, ErrNotFound)
}

// TestNewFirestore_Cache tests that the caching mechanism saves data and respects its expiration time.
func TestNewFirestore_Cache(t *testing.T) {
	repo, ctx := setupTest(t)
	defer func() { _ = repo.Close() }()

	key := "test_cache_key"
	data := "some_random_weather_data"

	// Test SetCache
	err := repo.SetCache(ctx, key, data, 2*time.Second)
	assert.NoError(t, err)

	// Test GetCache
	val, found := repo.GetCache(ctx, key)
	assert.True(t, found)
	assert.Equal(t, data, val)

	// Test expired cache
	if !testing.Short() {
		time.Sleep(3 * time.Second)
		_, foundExpired := repo.GetCache(ctx, key)
		assert.False(t, foundExpired, "The cache should have been expired")
	}
}

// TestFirestore_Ping checks the connection with Firestore services.
func TestFirestore_Ping(t *testing.T) {
	repo, ctx := setupTest(t)
	defer func() { _ = repo.Close() }()

	err := repo.Ping(ctx)
	assert.NoError(t, err, "Ping failed against Firestore")
}
