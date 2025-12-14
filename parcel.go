package main

import (
  "database/sql"
  "errors"
)

type ParcelStore struct {
  db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
  return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
  res, err := s.db.Exec(
    "INSERT INTO parcel (client, status, address, created_at) VALUES (?, ?, ?, ?)",
    p.Client, p.Status, p.Address, p.CreatedAt,
  )
  if err != nil {
    return 0, err
  }
  id, err := res.LastInsertId()
  if err != nil {
    return 0, err
  }
  return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
  var p Parcel
  err := s.db.QueryRow(
    "SELECT number, client, status, address, created_at FROM parcel WHERE number = ?",
    number,
  ).Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
  if err != nil {
    return Parcel{}, err
  }
  return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
  rows, err := s.db.Query(
    "SELECT number, client, status, address, created_at FROM parcel WHERE client = ?",
    client,
  )
  if err != nil {
    return nil, err
  }
  defer rows.Close()

  var res []Parcel
  for rows.Next() {
    var p Parcel
    if err := rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt); err != nil {
      return nil, err
    }
    res = append(res, p)
  }
  if err := rows.Err(); err != nil {
    return nil, err
  }
  return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
  _, err := s.db.Exec("UPDATE parcel SET status = ? WHERE number = ?", status, number)
  return err
}

func (s ParcelStore) SetAddress(number int, address string) error {
  var status string
  if err := s.db.QueryRow("SELECT status FROM parcel WHERE number = ?", number).Scan(&status); err != nil {
    return err
  }
  if status != ParcelStatusRegistered {
    return errors.New("адрес можно менять только если статус registered")
  }

  _, err := s.db.Exec("UPDATE parcel SET address = ? WHERE number = ?", address, number)
  return err
}

func (s ParcelStore) Delete(number int) error {
  var status string
  if err := s.db.QueryRow("SELECT status FROM parcel WHERE number = ?", number).Scan(&status); err != nil {
    return err
  }
  if status != ParcelStatusRegistered {
    return errors.New("удалять можно только если статус registered")
  }

  _, err := s.db.Exec("DELETE FROM parcel WHERE number = ?", number)
  return err
}

