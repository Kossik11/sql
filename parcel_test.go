package main

import (
	"database/sql"
	"errors"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	_ "modernc.org/sqlite"
)

var (
	randSource = rand.NewSource(time.Now().UnixNano())
	randRange  = rand.New(randSource)
)

func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)

	require.NoError(t, db.Ping())

	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestAddGetDelete(t *testing.T) {
	// prepare
	db := openTestDB(t)
	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	// get
	got, err := store.Get(id)
	assert.NoError(t, err)
	assert.Equal(t, id, got.Number)
	assert.Equal(t, parcel.Client, got.Client)
	assert.Equal(t, parcel.Status, got.Status)
	assert.Equal(t, parcel.Address, got.Address)
	assert.Equal(t, parcel.CreatedAt, got.CreatedAt)

	// delete
	err = store.Delete(id)
	assert.NoError(t, err)

	_, err = store.Get(id)
	assert.Error(t, err)
	assert.ErrorIs(t, err, sql.ErrNoRows)
}

// TestSetAddress
func TestSetAddress(t *testing.T) {
	// prepare
	db := openTestDB(t)
	store := NewParcelStore(db)

	// add
	parcel := getTestParcel()
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)
	
	// set address
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	assert.NoError(t, err)

	// check
	got, err := store.Get(id)
	assert.NoError(t, err)
	assert.Equal(t, newAddress, got.Address)
}

// TestSetStatus
func TestSetStatus(t *testing.T) {
	// prepare
	db := openTestDB(t)
	store := NewParcelStore(db)

	// add
	parcel := getTestParcel()
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	// set status
	err = store.SetStatus(id, ParcelStatusSent)
	assert.NoError(t, err)

	// check
	got, err := store.Get(id)
	assert.NoError(t, err)
	assert.Equal(t, ParcelStatusSent, got.Status)
}

// TestGetByClient
func TestGetByClient(t *testing.T) {
	// prepare
	db := openTestDB(t)
	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	client := randRange.Intn(10_000_000)
	for i := range parcels {
		parcels[i].Client = client
	}

	// add
	ids := make([]int, 0, len(parcels))
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err)
		require.NotZero(t, id)

		parcels[i].Number = id
		parcelMap[id] = parcels[i]
		ids = append(ids, id)
	}

	// cleanup
	t.Cleanup(func() {
		for _, id := range ids {
			_, _ = db.Exec("DELETE FROM parcel WHERE number = ?", id)
		}
	})

	// get by client
	storedParcels, err := store.GetByClient(client)
	assert.NoError(t, err)
	assert.Len(t, storedParcels, len(parcels))

	// check
	for _, got := range storedParcels {
		expected, ok := parcelMap[got.Number]
		assert.True(t, ok, "parcel %d not found in parcelMap", got.Number)
		assert.Equal(t, expected, got)
	}
}
