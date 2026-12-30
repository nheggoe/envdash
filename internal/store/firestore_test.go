package store_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"envdash/internal/cache"
	"envdash/internal/config"
	"envdash/internal/registration"
	"envdash/internal/store"
)

// setupTest connects to the database based on environment variables for test purposes.
func setupTest(t *testing.T) (*store.DB, context.Context) {
	const FirebaseProjectID = "FIREBASE_PROJECT_ID"
	t.Helper()

	projectID := os.Getenv(FirebaseProjectID)
	if projectID == "" {
		t.Skip("Skipping test: " + FirebaseProjectID + " not set in .env")
	}
	ensureCredentialsPath(t)

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)

	cfg := config.DatabaseConfig{FirebaseProjectID: projectID}
	fs, err := store.New(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	return fs, ctx
}

func ensureCredentialsPath(t *testing.T) {
	const GoogleApplicationCredentials = "GOOGLE_APPLICATION_CREDENTIALS"
	t.Helper()

	credentialsPath := os.Getenv(GoogleApplicationCredentials)
	if credentialsPath == "" {
		t.Skip("Skipping test: " + GoogleApplicationCredentials + " not set in .env")
	}

	if filepath.IsAbs(credentialsPath) {
		if _, err := os.Stat(credentialsPath); err != nil {
			t.Skipf("Skipping test: credentials file not found at %q", credentialsPath)
		}
		return
	}

	root, err := projectRoot()
	if err != nil {
		t.Fatalf("failed to resolve project root: %v", err)
	}

	absolutePath := filepath.Join(root, credentialsPath)
	if _, err := os.Stat(absolutePath); err != nil {
		t.Skipf("Skipping test: credentials file not found at %q", absolutePath)
	}
	t.Setenv(GoogleApplicationCredentials, absolutePath)
}

func projectRoot() (string, error) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return "", errors.New("runtime.Caller(0) failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(filename), "..", "..")), nil
}

// TestFirestore_RegistrationCRUD tests full life cycle for one registration.
func TestFirestore_RegistrationCRUD(t *testing.T) {
	fs, ctx := setupTest(t)
	defer fs.Close()

	fsRegRepo := registration.NewFirestoreRepository(fs.Client)

	// Test create
	testReg := registration.Registration{
		Country: "Testcountry",
		ISOCode: "TS",
	}

	id, err := fsRegRepo.Create(ctx, testReg)
	assert.NoError(t, err)
	assert.NotEmpty(t, id)

	defer func() {
		_ = fsRegRepo.Delete(ctx, id)
	}()

	// Test get
	retrieved, err := fsRegRepo.Get(ctx, id)
	assert.NoError(t, err)
	assert.Equal(t, "Testcountry", retrieved.Country)
	assert.Equal(t, id, retrieved.ID)

	// Test update
	err = fsRegRepo.Update(ctx, id, map[string]any{"country": "UpdatedCountry"})
	assert.NoError(t, err)

	updated, _ := fsRegRepo.Get(ctx, id)
	assert.Equal(t, "UpdatedCountry", updated.Country)

	// Test delete
	err = fsRegRepo.Delete(ctx, id)
	assert.NoError(t, err)

	// Verify that it is deleted
	_, err = fsRegRepo.Get(ctx, id)
	assert.ErrorIs(t, err, store.ErrNotFound)
}

// TestNewFirestore_Cache tests that the caching mechanism saves data and respects its expiration time.
func TestNewFirestore_Cache(t *testing.T) {
	fs, ctx := setupTest(t)
	defer fs.Close()

	cache := cache.NewFirestoreRepository(fs.Client)

	key := "test_cache_key"
	data := []byte("some_random_weather_data")

	// Test SetCache
	err := cache.SetCache(ctx, key, data, 2*time.Second)
	assert.NoError(t, err)

	// Test GetCache
	val, found, err := cache.GetCache(ctx, key)
	assert.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, data, val)

	// Test expired cache
	if !testing.Short() {
		time.Sleep(3 * time.Second)
		_, foundExpired, err := cache.GetCache(ctx, key)
		assert.NoError(t, err)
		assert.False(t, foundExpired, "The cache should have been expired")
	}
}

// TestFirestore_Ping checks the connection with Firestore services.
func TestFirestore_Ping(t *testing.T) {
	fs, ctx := setupTest(t)
	defer fs.Close()

	err := fs.Ping(ctx)
	assert.NoError(t, err, "Ping failed against Firestore")
}
