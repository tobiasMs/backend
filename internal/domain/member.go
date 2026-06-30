package domain

import "time"

type Member struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"type:varchar(255);not null" json:"name"`
	Phone     string    `gorm:"type:varchar(100);uniqueIndex;not null" json:"phone"`
	Email     string    `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	Points    int       `gorm:"type:int;default:0" json:"points"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type MemberRepository interface {
	Create(member *Member) error
	GetByID(id uint) (*Member, error)
	GetByPhone(phone string) (*Member, error)
	GetAll() ([]Member, error)
	Update(member *Member) error
	Delete(id uint) error
}

type MemberUsecase interface {
	Create(member *Member) error
	GetByID(id uint) (*Member, error)
	GetByPhone(phone string) (*Member, error)
	GetAll() ([]Member, error)
	Update(member *Member) error
	Delete(id uint) error
}
