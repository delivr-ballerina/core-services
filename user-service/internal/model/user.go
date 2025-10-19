package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID                string    `json:"id" gorm:"type:uuid;primary_key"`
	Email             string    `json:"email" gorm:"uniqueIndex;not null"`
	Phone             string    `json:"phone" gorm:"index"`
	FirstName         string    `json:"firstName"`
	LastName          string    `json:"lastName"`
	UserType          string    `json:"userType" gorm:"not null;index"` // customer, restaurant_owner, driver, admin
	Status            string    `json:"status" gorm:"default:'active';index"`
	EmailVerified     bool      `json:"emailVerified" gorm:"default:false"`
	PhoneVerified     bool      `json:"phoneVerified" gorm:"default:false"`
	ProfilePictureURL string    `json:"profilePictureUrl"`
	CreatedAt         time.Time `json:"createdAt"`
	Updated           time.Time `json:"updatedAt"`

	// Relationships
	Addresses []Address `json:"addresses,omitempty" gorm:"foreignKey:UserID"`
}

// BeforeCreate hook to generate UUID
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.New().String()
	}
	return nil
}

// TableName specifies the table name
func (User) TableName() string {
	return "users"
}

// Address model
type Address struct {
	ID          string    `json:"id" gorm:"type:uuid;primary_key"`
	UserID      string    `json:"userId" gorm:"type:uuid;index;not null"`
	Label       string    `json:"label"` // Home, Work, etc.
	AddressLine string    `json:"addressLine" gorm:"not null"`
	City        string    `json:"city" gorm:"not null"`
	State       string    `json:"state"`
	ZipCode     string    `json:"zipCode"`
	Country     string    `json:"country" gorm:"default:'USA'"`
	Latitude    float64   `json:"latitude"`
	Longitude   float64   `json:"longitude"`
	IsDefault   bool      `json:"isDefault" gorm:"default:false"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`

	// Relationships
	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// BeforeCreate hook to generate UUID
func (a *Address) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.New().String()
	}
	return nil
}

// TableName specifies the table name
func (Address) TableName() string {
	return "addresses"
}

// UserPreferences model
type UserPreferences struct {
	ID                      string `json:"id" gorm:"type:uuid;primary_key"`
	UserID                  string `json:"userId" gorm:"type:uuid;uniqueIndex;not null"`
	DietaryRestrictions     string `json:"dietaryRestrictions" gorm:"type:text"` // JSON array
	Allergies               string `json:"allergies" gorm:"type:text"`           // JSON array
	FavoriteCuisines        string `json:"favoriteCuisines" gorm:"type:text"`    // JSON array
	NotificationsEnabled    bool   `json:"notificationsEnabled" gorm:"default:true"`
	EmailNotifications      bool   `json:"emailNotifications" gorm:"default:true"`
	SMSNotifications        bool   `json:"smsNotifications" gorm:"default:true"`
	PushNotifications       bool   `json:"pushNotifications" gorm:"default:true"`
	LanguagePreference      string `json:"languagePreference" gorm:"default:'en'"`
	DefaultPaymentMethod    string `json:"defaultPaymentMethod"`
	DefaultDeliveryAddress  string `json:"defaultDeliveryAddress" gorm:"type:uuid"`
	CreatedAt               time.Time `json:"createdAt"`
	UpdatedAt               time.Time `json:"updatedAt"`

	// Relationships
	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// BeforeCreate hook to generate UUID
func (p *UserPreferences) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	return nil
}

// TableName specifies the table name
func (UserPreferences) TableName() string {
	return "user_preferences"
}
