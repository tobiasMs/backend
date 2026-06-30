package repository

import (
	"backend/internal/domain"
	"gorm.io/gorm"
)

type memberRepository struct {
	db *gorm.DB
}

func NewMemberRepository(db *gorm.DB) domain.MemberRepository {
	return &memberRepository{db: db}
}

func (r *memberRepository) Create(member *domain.Member) error {
	return r.db.Create(member).Error
}

func (r *memberRepository) GetByID(id uint) (*domain.Member, error) {
	var member domain.Member
	err := r.db.First(&member, id).Error
	if err != nil {
		return nil, err
	}
	return &member, nil
}

func (r *memberRepository) GetByPhone(phone string) (*domain.Member, error) {
	var member domain.Member
	err := r.db.Where("phone = ?", phone).First(&member).Error
	if err != nil {
		return nil, err
	}
	return &member, nil
}

func (r *memberRepository) GetAll() ([]domain.Member, error) {
	var members []domain.Member
	err := r.db.Find(&members).Error
	return members, err
}

func (r *memberRepository) Update(member *domain.Member) error {
	return r.db.Save(member).Error
}

func (r *memberRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Member{}, id).Error
}
