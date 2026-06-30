package usecase

import (
	"backend/internal/domain"
)

type memberUsecase struct {
	memberRepo domain.MemberRepository
}

func NewMemberUsecase(memberRepo domain.MemberRepository) domain.MemberUsecase {
	return &memberUsecase{memberRepo: memberRepo}
}

func (u *memberUsecase) Create(member *domain.Member) error {
	return u.memberRepo.Create(member)
}

func (u *memberUsecase) GetByID(id uint) (*domain.Member, error) {
	return u.memberRepo.GetByID(id)
}

func (u *memberUsecase) GetByPhone(phone string) (*domain.Member, error) {
	return u.memberRepo.GetByPhone(phone)
}

func (u *memberUsecase) GetAll() ([]domain.Member, error) {
	return u.memberRepo.GetAll()
}

func (u *memberUsecase) Update(member *domain.Member) error {
	return u.memberRepo.Update(member)
}

func (u *memberUsecase) Delete(id uint) error {
	return u.memberRepo.Delete(id)
}
