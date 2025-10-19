package service

import (
	"encoding/json"
	"errors"

	"github.com/delivr-ballerina/core-services/user-service/internal/model"
	"github.com/delivr-ballerina/core-services/user-service/internal/repository"
)

type UserService interface {
	// User operations
	GetUserByID(userID string) (*model.User, error)
	GetUserByEmail(email string) (*model.User, error)
	UpdateUser(userID string, req *model.UpdateUserRequest) (*model.User, error)
	DeleteUser(userID string) error
	ListUsers(page, pageSize int) ([]model.User, int64, error)

	// Address operations
	AddAddress(userID string, req *model.AddAddressRequest) (*model.Address, error)
	GetAddresses(userID string) ([]model.Address, error)
	GetAddressByID(addressID string) (*model.Address, error)
	UpdateAddress(userID, addressID string, req *model.UpdateAddressRequest) (*model.Address, error)
	DeleteAddress(userID, addressID string) error

	// Preferences operations
	GetPreferences(userID string) (*model.UserPreferences, error)
	UpdatePreferences(userID string, req *model.UpdatePreferencesRequest) (*model.UserPreferences, error)
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

// User operations

func (s *userService) GetUserByID(userID string) (*model.User, error) {
	return s.repo.FindByID(userID)
}

func (s *userService) GetUserByEmail(email string) (*model.User, error) {
	return s.repo.FindByEmail(email)
}

func (s *userService) UpdateUser(userID string, req *model.UpdateUserRequest) (*model.User, error) {
	// Get existing user
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, err
	}

	// Update fields
	if req.FirstName != "" {
		user.FirstName = req.FirstName
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.ProfilePictureURL != "" {
		user.ProfilePictureURL = req.ProfilePictureURL
	}

	return s.repo.Update(user)
}

func (s *userService) DeleteUser(userID string) error {
	return s.repo.Delete(userID)
}

func (s *userService) ListUsers(page, pageSize int) ([]model.User, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	return s.repo.List(offset, pageSize)
}

// Address operations

func (s *userService) AddAddress(userID string, req *model.AddAddressRequest) (*model.Address, error) {
	// Verify user exists
	_, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, err
	}

	address := &model.Address{
		UserID:      userID,
		Label:       req.Label,
		AddressLine: req.AddressLine,
		City:        req.City,
		State:       req.State,
		ZipCode:     req.ZipCode,
		Country:     req.Country,
		Latitude:    req.Latitude,
		Longitude:   req.Longitude,
		IsDefault:   req.IsDefault,
	}

	if address.Country == "" {
		address.Country = "USA"
	}

	return s.repo.CreateAddress(address)
}

func (s *userService) GetAddresses(userID string) ([]model.Address, error) {
	// Verify user exists
	_, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, err
	}

	return s.repo.FindAddressesByUserID(userID)
}

func (s *userService) GetAddressByID(addressID string) (*model.Address, error) {
	return s.repo.FindAddressByID(addressID)
}

func (s *userService) UpdateAddress(userID, addressID string, req *model.UpdateAddressRequest) (*model.Address, error) {
	// Get existing address
	address, err := s.repo.FindAddressByID(addressID)
	if err != nil {
		return nil, err
	}

	// Verify ownership
	if address.UserID != userID {
		return nil, errors.New("unauthorized: address does not belong to user")
	}

	// Update fields
	if req.Label != "" {
		address.Label = req.Label
	}
	if req.AddressLine != "" {
		address.AddressLine = req.AddressLine
	}
	if req.City != "" {
		address.City = req.City
	}
	if req.State != "" {
		address.State = req.State
	}
	if req.ZipCode != "" {
		address.ZipCode = req.ZipCode
	}
	if req.Country != "" {
		address.Country = req.Country
	}
	if req.Latitude != 0 {
		address.Latitude = req.Latitude
	}
	if req.Longitude != 0 {
		address.Longitude = req.Longitude
	}
	if req.IsDefault != nil {
		address.IsDefault = *req.IsDefault
	}

	return s.repo.UpdateAddress(address)
}

func (s *userService) DeleteAddress(userID, addressID string) error {
	// Get existing address
	address, err := s.repo.FindAddressByID(addressID)
	if err != nil {
		return err
	}

	// Verify ownership
	if address.UserID != userID {
		return errors.New("unauthorized: address does not belong to user")
	}

	return s.repo.DeleteAddress(addressID)
}

// Preferences operations

func (s *userService) GetPreferences(userID string) (*model.UserPreferences, error) {
	// Verify user exists
	_, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, err
	}

	prefs, err := s.repo.FindPreferencesByUserID(userID)
	if err != nil {
		// If preferences don't exist, create default ones
		if err.Error() == "preferences not found" {
			defaultPrefs := &model.UserPreferences{
				UserID:               userID,
				NotificationsEnabled: true,
				EmailNotifications:   true,
				SMSNotifications:     true,
				PushNotifications:    true,
				LanguagePreference:   "en",
			}
			return s.repo.CreatePreferences(defaultPrefs)
		}
		return nil, err
	}

	return prefs, nil
}

func (s *userService) UpdatePreferences(userID string, req *model.UpdatePreferencesRequest) (*model.UserPreferences, error) {
	// Get existing preferences
	prefs, err := s.GetPreferences(userID)
	if err != nil {
		return nil, err
	}

	// Update fields
	if req.DietaryRestrictions != nil {
		jsonData, _ := json.Marshal(req.DietaryRestrictions)
		prefs.DietaryRestrictions = string(jsonData)
	}
	if req.Allergies != nil {
		jsonData, _ := json.Marshal(req.Allergies)
		prefs.Allergies = string(jsonData)
	}
	if req.FavoriteCuisines != nil {
		jsonData, _ := json.Marshal(req.FavoriteCuisines)
		prefs.FavoriteCuisines = string(jsonData)
	}
	if req.NotificationsEnabled != nil {
		prefs.NotificationsEnabled = *req.NotificationsEnabled
	}
	if req.EmailNotifications != nil {
		prefs.EmailNotifications = *req.EmailNotifications
	}
	if req.SMSNotifications != nil {
		prefs.SMSNotifications = *req.SMSNotifications
	}
	if req.PushNotifications != nil {
		prefs.PushNotifications = *req.PushNotifications
	}
	if req.LanguagePreference != "" {
		prefs.LanguagePreference = req.LanguagePreference
	}
	if req.DefaultPaymentMethod != "" {
		prefs.DefaultPaymentMethod = req.DefaultPaymentMethod
	}

	return s.repo.UpdatePreferences(prefs)
}
