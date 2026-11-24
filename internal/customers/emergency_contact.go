package customers

import (
	"context"
	"strings"
)

type EmergencyContact struct {
	ID           int64  `json:"id"`
	CustomerID   int64  `json:"customer_id"`
	ContactName  string `json:"contact_name"`
	ContactPhone string `json:"contact_phone"`
	Relationship string `json:"relationship"`
}

func (store *Store) CreateEmergencyContact(ctx context.Context, customerID int64, name, phone, relationship string) (EmergencyContact, error) {
	var contact EmergencyContact
	err := store.db.QueryRowContext(ctx,
		`INSERT INTO emergency_contacts (customer_id, contact_name, contact_phone, relationship)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, customer_id, COALESCE(contact_name, ''), COALESCE(contact_phone, ''), COALESCE(relationship, '')`,
		customerID, strings.TrimSpace(name), strings.TrimSpace(phone), strings.TrimSpace(relationship),
	).Scan(&contact.ID, &contact.CustomerID, &contact.ContactName, &contact.ContactPhone, &contact.Relationship)
	return contact, err
}

func (store *Store) EmergencyContactsByCustomerID(ctx context.Context, customerID int64) ([]EmergencyContact, error) {
	rows, err := store.db.QueryContext(ctx,
		`SELECT id, customer_id, COALESCE(contact_name, ''), COALESCE(contact_phone, ''), COALESCE(relationship, '')
		 FROM emergency_contacts WHERE customer_id = $1 ORDER BY id ASC`,
		customerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contacts []EmergencyContact
	for rows.Next() {
		var contact EmergencyContact
		if err := rows.Scan(&contact.ID, &contact.CustomerID, &contact.ContactName, &contact.ContactPhone, &contact.Relationship); err != nil {
			return nil, err
		}
		contacts = append(contacts, contact)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if contacts == nil {
		contacts = []EmergencyContact{}
	}
	return contacts, nil
}
