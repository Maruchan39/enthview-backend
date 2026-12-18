package user

import (
	"fmt"
	"strconv"
	"strings"

	"enthview-backend/internal/entity"
	"enthview-backend/pkg/database"

	"github.com/cockroachdb/errors"
	"gorm.io/gorm"
)

const (
	VisibleOnly = true

	PowerFrom = "power_from"
	PowerTo   = "power_to"
)

var (
	FiltersEq = map[string]struct{}{
		"make":  {},
		"model": {},
	}

	OrderFields = map[string]struct{}{
		"id":       {},
		"username": {},
	}
)

type RepositoryInterface interface {
	All(enabledOnly bool) ([]*entity.User, error)
	Get(id uint64) (*entity.User, error)
	Count(filters map[string]string, search string) (int64, error)
	Find(filters map[string]string, search string, order map[string]string, limit, offset int) ([]*entity.User, error)
	Create(url *entity.User) error
	Update(url *entity.User) error
	Delete(id uint64) error
	GetLastID() uint64
}

type Repository struct {
	conn database.LazyConnectionInterface
}

func newRepository(conn database.LazyConnectionInterface) RepositoryInterface {
	return &Repository{conn}
}

func (r *Repository) GetLastID() uint64 {
	db, err := r.conn.GetDB()
	if err != nil {
		return 0
	}

	var url entity.User
	result := db.Order("id DESC").First(&url)
	if result.Error != nil {
		return 0
	}

	return url.ID
}

func (r *Repository) All(VisibleOnly bool) ([]*entity.User, error) {
	db, err := r.conn.GetDB()
	if err != nil {
		return nil, errors.WithStack(err)
	}

	if VisibleOnly {
		db = db.Where("location_sharing = ?", true)
	}
	var users []*entity.User
	result := db.Find(&users)
	if result.Error != nil {
		return nil, errors.WithStack(result.Error)
	}

	return users, nil
}

func (r *Repository) Get(id uint64) (*entity.User, error) {
	db, err := r.conn.GetDB()
	if err != nil {
		return nil, errors.WithStack(err)
	}

	var user entity.User
	result := db.First(&user, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, errors.WithStack(result.Error)
	}

	return &user, nil
}

func (r *Repository) Count(filters map[string]string, search string) (int64, error) {
	tx, err := r.prepareBaseQuery(filters, search)
	if err != nil {
		return 0, errors.WithStack(err)
	}

	var count int64
	result := tx.Count(&count)

	if result.Error != nil {
		return 0, errors.WithStack(result.Error)
	}
	return count, nil
}

func (r *Repository) Find(filters map[string]string, search string, order map[string]string, limit, offset int) ([]*entity.User, error) {
	tx, err := r.prepareBaseQuery(filters, search)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	for field, val := range order {
		if _, ok := OrderFields[field]; !ok {
			continue
		}
		if strings.ToLower(val) == strings.ToLower(database.DESC) {
			tx.Order(fmt.Sprintf("%s %s", field, database.DESC))
		} else {
			tx.Order(fmt.Sprintf("%s %s", field, database.ASC))
		}
	}

	if limit != 0 {
		tx.Limit(limit)

		if offset != 0 {
			tx.Offset(offset)
		}
	}

	var users []*entity.User
	result := tx.Find(&users)

	if result.Error != nil {
		return nil, errors.WithStack(result.Error)
	}

	return users, nil
}

func (r *Repository) Create(user *entity.User) error {
	db, err := r.conn.GetDB()
	if err != nil {
		return errors.WithStack(err)
	}

	if err = db.Create(user).Error; err != nil {
		return err
	}
	return nil
}

func (r *Repository) Update(user *entity.User) error {
	db, err := r.conn.GetDB()
	if err != nil {
		return errors.WithStack(err)
	}

	result := db.Model(&entity.User{}).
		Where("id = ?", user.ID).
		Updates(map[string]any{
			"make":             user.Car.Make,
			"model":            user.Car.Model,
			"power_kw":         user.Car.PowerKW,
			"location_sharing": user.LocationSharing,
		})

	if result.Error != nil {
		return errors.WithStack(result.Error)
	}

	return nil
}

func (r *Repository) Delete(id uint64) error {
	db, err := r.conn.GetDB()
	if err != nil {
		return errors.WithStack(err)
	}

	result := db.Delete(&entity.User{}, id)
	if result.Error != nil {
		return errors.WithStack(result.Error)
	}

	if result.RowsAffected == 0 {
		return entity.ErrNotFound
	}
	return nil
}

func (r *Repository) prepareBaseQuery(filters map[string]string, search string) (*gorm.DB, error) {
	db, err := r.conn.GetDB()
	if err != nil {
		return nil, errors.WithStack(err)
	}

	tx := db.Model(&entity.User{})
	for field, val := range filters {
		if _, ok := FiltersEq[field]; ok {
			tx.Where(fmt.Sprintf("%s = ?", field), val)
		}
	}

	if val, ok := filters[PowerFrom]; ok {
		if power, err := strconv.ParseUint(val, 10, 16); err == nil {
			tx.Where("power_kw >= ?", power)
		}
	}
	if val, ok := filters[PowerTo]; ok {
		if power, err := strconv.ParseUint(val, 10, 16); err == nil {
			tx.Where("power_kw <= ?", power)
		}
	}

	if search != "" {
		tx.Where("username LIKE ?", "%"+search+"%")
	}

	return tx, nil
}
