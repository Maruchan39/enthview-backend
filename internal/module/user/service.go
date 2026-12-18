package user

import (
	"enthview-backend/internal/dto"
	"enthview-backend/internal/entity"
	tokenhelper "enthview-backend/pkg/helper/token"
)

type ServiceInterface interface {
	Get(id uint64) (*entity.User, error)
	Count(*dto.UserFindRequest) (int64, error)
	Find(*dto.UserFindRequest) ([]*entity.User, error)
	Create(*entity.User) error
	Update(*entity.User) error
	Delete(id uint64) error
}

type Service struct {
	repository RepositoryInterface
}

func newService(
	repository RepositoryInterface,
) ServiceInterface {
	return &Service{repository}
}

func (s *Service) Get(id uint64) (*entity.User, error) {
	return s.repository.Get(id)
}

func (s *Service) Count(r *dto.UserFindRequest) (int64, error) {
	return s.repository.Count(r.Filters, r.Search)
}

func (s *Service) Find(r *dto.UserFindRequest) ([]*entity.User, error) {
	return s.repository.Find(r.Filters, r.Search, r.Order, r.Limit, r.Offset)
}

func (s *Service) Create(user *entity.User) error {
	token, err := tokenhelper.Generate()
	if err != nil {
		return err
	}

	user.TokenHash = token

	return s.repository.Create(user)
}

func (s *Service) Update(user *entity.User) error {
	e, err := s.repository.Get(user.ID)
	if err != nil {
		return err
	}
	if e == nil {
		return entity.ErrNotFound
	}

	return s.repository.Update(user)
}

func (s *Service) Delete(id uint64) error {
	return s.repository.Delete(id)
}
