package user

import (
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type User struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	MobileNumber string    `json:"mobileNumber"`
	Identifier   string    `json:"identifier"`
}

type UserModel struct {
	bun.BaseModel `bun:"table:users,alias:user"`
	ID            uuid.UUID `bun:"id,pk,type:uuid,default:gen_random_uuid()"`
	Name          string    `bun:"name,notnull,type:varchar"`
	MobileNumber  string    `bun:"mobile_number,notnull,type:varchar"`
	Identifier    string    `bun:"identifier,notnull,unique,type:varchar"`
	CreatedAt     time.Time `bun:"created_at,type:timestamp,notnull,nullzero,default:current_timestamp" validate:"omitempty"`
	UpdatedAt     time.Time `bun:"updated_at,type:timestamp,notnull,nullzero,default:current_timestamp" validate:"omitempty"`
}

func (model *UserModel) toUser() *User {
	return &User{
		ID:           model.ID,
		Name:         model.Name,
		MobileNumber: model.MobileNumber,
		Identifier:   model.Identifier,
	}
}
