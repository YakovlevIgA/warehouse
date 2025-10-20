package models

import "time"

type Item struct {
	ID          int       `json:"id" db:"id"`
	Name        string    `json:"name" validate:"required,not_empty,max=255" db:"name"`
	Description string    `json:"description,omitempty" validate:"max=1000" db:"description"`
	Quantity    int       `json:"quantity" validate:"required,gte=0" db:"quantity"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
	CreatedBy   int       `json:"created_by" db:"created_by"`
}

type ItemHistory struct {
	ID             int       `json:"id" db:"id"`
	ItemID         int       `json:"item_id" db:"item_id"`
	Action         string    `json:"action" db:"action"`
	OldName        string    `json:"old_name,omitempty" db:"old_name"`
	OldDescription string    `json:"old_description,omitempty" db:"old_description"`
	OldQuantity    int       `json:"old_quantity,omitempty" db:"old_quantity"`
	NewName        string    `json:"new_name,omitempty" db:"new_name"`
	NewDescription string    `json:"new_description,omitempty" db:"new_description"`
	NewQuantity    int       `json:"new_quantity,omitempty" db:"new_quantity"`
	ChangedAt      time.Time `json:"changed_at" db:"changed_at"`
	ChangedBy      int       `json:"changed_by" db:"changed_by"`
	CreatedBy      int       `json:"created_by" db:"created_by"`
}
