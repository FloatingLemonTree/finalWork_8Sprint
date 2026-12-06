package main

import (
	"database/sql"
	"fmt"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

// Add сохраняет посылку в базе данных и возвращает присвоенный ей номер
func (s ParcelStore) Add(p Parcel) (int, error) {
	res, err := s.db.Exec(`
	INSERT INTO parcel (client, status, address, created_at)
	VALUES (:client, :status, :address, :created_at)
`,
		sql.Named("client", p.Client),
		sql.Named("status", p.Status),
		sql.Named("address", p.Address),
		sql.Named("created_at", p.CreatedAt))

	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		fmt.Println(err)
		return 0, err
	}

	return int(id), nil
}

// Get возвращает посылку по её трек-номеру
func (s ParcelStore) Get(number int) (Parcel, error) {
	row := s.db.QueryRow(`
			SELECT number, client, status, address, created_at 
			FROM parcel
			WHERE number = :number
	`,
		sql.Named("number", number))

	p := Parcel{}

	err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		fmt.Println(err)
		return p, err
	}

	return p, nil
}

// GetByClient возвращает все посылки клиента по его идентификатору
func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	rows, err := s.db.Query(`
		SELECT number, client, status, address, created_at
		FROM parcel
		WHERE client = :client
	`, sql.Named("client", client))

	if err != nil {
		return nil, err
	}

	defer func() {
		if err := rows.Close(); err != nil {
			fmt.Println("Ошибка при закрытии результата запроса:", err)
		}
	}()

	var parcels []Parcel

	for rows.Next() {
		var parcel Parcel

		err := rows.Scan(&parcel.Number, &parcel.Client, &parcel.Status, &parcel.Address, &parcel.CreatedAt)
		if err != nil {
			return parcels, err
		}

		parcels = append(parcels, parcel)
	}

	if err := rows.Err(); err != nil {
		return parcels, err
	}

	return parcels, nil
}

// SetStatus обновляет статус посылки по её трек-номеру
func (s ParcelStore) SetStatus(number int, status string) error {
	_, err := s.db.Exec("UPDATE parcel SET status = :status WHERE number = :number",
		sql.Named("status", status),
		sql.Named("number", number))
	if err != nil {
		return err
	}

	return nil
}

// SetAddress меняет адрес доставки по трек-номеру, если посылка в статусе registered
func (s ParcelStore) SetAddress(number int, address string) error {
	_, err := s.db.Exec("UPDATE parcel SET address = :address WHERE number = :number AND status = :status",
		sql.Named("address", address),
		sql.Named("number", number),
		sql.Named("status", ParcelStatusRegistered))

	if err != nil {
		return err
	}

	return nil
}

// Delete удаляет посылку по трек-номеру, если она в статусе registered
func (s ParcelStore) Delete(number int) error {
	_, err := s.db.Exec("DELETE FROM parcel WHERE number = :number AND status = :status",
		sql.Named("number", number),
		sql.Named("status", ParcelStatusRegistered))

	if err != nil {
		return err
	}

	return nil
}
