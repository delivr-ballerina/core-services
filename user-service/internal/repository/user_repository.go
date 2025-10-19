package repository

import (
	"errors"

	"github.com/delivr-ballerina/core-services/user-service/internal/model"
	"gorm.io/gorm"
)

type UserRepository interface {
	// User operations
	Create(user *model.User) (*model.User, error)
	FindByID(id string) (*model.User, error)
	FindByEmail(email string) (*model.User, error)
	Update(user *model.User) (*model.User, error)
	Delete(id string) error
	List(offset, limit int) ([]model.User, int64, error)

	// Address operations
	CreateAddress(address *model.Address) (*model.Address, error)
	FindAddressesByUserID(userID string) ([]model.Address, error)
	FindAddressByID(id string) (*model.Address, error)
	UpdateAddress(address *model.Address) (*model.Address, error)
	DeleteAddress(id string) error

	// Preferences operations
	CreatePreferences(prefs *model.UserPreferences) (*model.UserPreferences, error)
	FindPreferencesByUserID(userID string) (*model.UserPreferences, error)
	UpdatePreferences(prefs *model.UserPreferences) (*model.UserPreferences, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

// User operations

func (r *userRepository) Create(user *model.User) (*model.User, error) {
	if err := r.db.Create(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userRepository) FindByID(id string) (*model.User, error) {
	var user model.User
	if err := r.db.Preload("Addresses").First(&user, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByEmail(email string) (*model.User, error) {
	var user model.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Update(user *model.User) (*model.User, error) {
	if err := r.db.Save(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userRepository) Delete(id string) error {
	result := r.db.Delete(&model.User{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("user not found")
	}
	return nil
}

func (r *userRepository) List(offset, limit int) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	// Count total users
	if err := r.db.Model(&model.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated users
	if err := r.db.Offset(offset).Limit(limit).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// Address operations

func (r *userRepository) CreateAddress(address *model.Address) (*model.Address, error) {
	// If this is set as default, unset all other default addresses for this user
	if address.IsDefault {
		r.db.Model(&model.Address{}).Where("user_id = ?", address.UserID).Update("is_default", false)
	}

	if err := r.db.Create(address).Error; err != nil {
		return nil, err
	}
	return address, nil
}

func (r *userRepository) FindAddressesByUserID(userID string) ([]model.Address, error) {
	var addresses []model.Address
	if err := r.db.Where("user_id = ?", userID).Find(&addresses).Error; err != nil {
		return nil, err
	}
	return addresses, nil
}

func (r *userRepository) FindAddressByID(id string) (*model.Address, error) {
	var address model.Address
	if err := r.db.First(&address, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("address not found")
		}
		return nil, err
	}
	return &address, nil
}

func (r *userRepository) UpdateAddress(address *model.Address) (*model.Address, error) {
	// If this is set as default, unset all other default addresses for this user
	if address.IsDefault {
		r.db.Model(&model.Address{}).
			Where("user_id = ? AND id != ?", address.UserID, address.ID).
			Update("is_default", false)
	}

	if err := r.db.Save(address).Error; err != nil {
		return nil, err
	}
	return address, nil
}

func (r *userRepository) DeleteAddress(id string) error {
	result := r.db.Delete(&model.Address{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("address not found")
	}
	return nil
}

// Preferences operations

func (r *userRepository) CreatePreferences(prefs *model.UserPreferences) (*model.UserPreferences, error) {
	if err := r.db.Create(prefs).Error; err != nil {
		return nil, err
	}
	return prefs, nil
}

func (r *userRepository) FindPreferencesByUserID(userID string) (*model.UserPreferences, error) {
	var prefs model.UserPreferences
	if err := r.db.Where("user_id = ?", userID).First(&prefs).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("preferences not found")
		}
		return nil, err
	}
	return &prefs, nil
}

func (r *userRepository) UpdatePreferences(prefs *model.UserPreferences) (*model.UserPreferences, error) {
	if err := r.db.Save(prefs).Error; err != nil {
		return nil, err
	}
	return prefs, nil
}
