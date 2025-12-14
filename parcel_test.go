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

  t.Cleanup(func() { _, _ = db.Exec("DELETE FROM parcel WHERE number = ?", id) })

  // get
  got, err := store.Get(id)
  require.NoError(t, err)

  require.Equal(t, id, got.Number)
  require.Equal(t, parcel.Client, got.Client)
  require.Equal(t, parcel.Status, got.Status)
  require.Equal(t, parcel.Address, got.Address)
  require.Equal(t, parcel.CreatedAt, got.CreatedAt)

  // delete
  err = store.Delete(id)
  require.NoError(t, err)

  _, err = store.Get(id)
  require.Error(t, err)
  require.True(t, errors.Is(err, sql.ErrNoRows), "expected sql.ErrNoRows, got: %v", err)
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
  t.Cleanup(func() { _, _ = db.Exec("DELETE FROM parcel WHERE number = ?", id) })

  // set address
  newAddress := "new test address"
  err = store.SetAddress(id, newAddress)
  require.NoError(t, err)

  // check
  got, err := store.Get(id)
  require.NoError(t, err)
  require.Equal(t, newAddress, got.Address)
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
  t.Cleanup(func() { _, _ = db.Exec("DELETE FROM parcel WHERE number = ?", id) })

  // set status
  err = store.SetStatus(id, ParcelStatusSent)
  require.NoError(t, err)

  // check
  got, err := store.Get(id)
  require.NoError(t, err)
  require.Equal(t, ParcelStatusSent, got.Status)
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
  require.NoError(t, err)
  require.Len(t, storedParcels, len(parcels))

  // check
  for _, got := range storedParcels {
    expected, ok := parcelMap[got.Number]
    require.True(t, ok, "parcel %d not found in parcelMap", got.Number)
	require.Equal(t, expected.Number, got.Number)
    require.Equal(t, expected.Client, got.Client)
    require.Equal(t, expected.Status, got.Status)
    require.Equal(t, expected.Address, got.Address)
    require.Equal(t, expected.CreatedAt, got.CreatedAt)
  }
}