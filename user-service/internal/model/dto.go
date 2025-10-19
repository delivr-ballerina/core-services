package model

// UpdateUserRequest represents the request to update user profile
type UpdateUserRequest struct {
	FirstName         string `json:"firstName" binding:"omitempty,min=1,max=100"`
	LastName          string `json:"lastName" binding:"omitempty,min=1,max=100"`
	Phone             string `json:"phone" binding:"omitempty,e164"`
	ProfilePictureURL string `json:"profilePictureUrl" binding:"omitempty,url"`
}

// AddAddressRequest represents the request to add a new address
type AddAddressRequest struct {
	Label       string  `json:"label" binding:"required,min=1,max=100"`
	AddressLine string  `json:"addressLine" binding:"required,min=5,max=255"`
	City        string  `json:"city" binding:"required,min=2,max=100"`
	State       string  `json:"state" binding:"omitempty,max=100"`
	ZipCode     string  `json:"zipCode" binding:"required,min=3,max=20"`
	Country     string  `json:"country" binding:"omitempty,max=100"`
	Latitude    float64 `json:"latitude" binding:"required,min=-90,max=90"`
	Longitude   float64 `json:"longitude" binding:"required,min=-180,max=180"`
	IsDefault   bool    `json:"isDefault"`
}

// UpdateAddressRequest represents the request to update an address
type UpdateAddressRequest struct {
	Label       string  `json:"label" binding:"omitempty,min=1,max=100"`
	AddressLine string  `json:"addressLine" binding:"omitempty,min=5,max=255"`
	City        string  `json:"city" binding:"omitempty,min=2,max=100"`
	State       string  `json:"state" binding:"omitempty,max=100"`
	ZipCode     string  `json:"zipCode" binding:"omitempty,min=3,max=20"`
	Country     string  `json:"country" binding:"omitempty,max=100"`
	Latitude    float64 `json:"latitude" binding:"omitempty,min=-90,max=90"`
	Longitude   float64 `json:"longitude" binding:"omitempty,min=-180,max=180"`
	IsDefault   *bool   `json:"isDefault"`
}

// UpdatePreferencesRequest represents the request to update user preferences
type UpdatePreferencesRequest struct {
	DietaryRestrictions  []string `json:"dietaryRestrictions"`
	Allergies            []string `json:"allergies"`
	FavoriteCuisines     []string `json:"favoriteCuisines"`
	NotificationsEnabled *bool    `json:"notificationsEnabled"`
	EmailNotifications   *bool    `json:"emailNotifications"`
	SMSNotifications     *bool    `json:"smsNotifications"`
	PushNotifications    *bool    `json:"pushNotifications"`
	LanguagePreference   string   `json:"languagePreference" binding:"omitempty,oneof=en es fr de zh"`
	DefaultPaymentMethod string   `json:"defaultPaymentMethod"`
}

// UserResponse represents the user data returned to the client
type UserResponse struct {
	ID                string    `json:"id"`
	Email             string    `json:"email"`
	Phone             string    `json:"phone"`
	FirstName         string    `json:"firstName"`
	LastName          string    `json:"lastName"`
	UserType          string    `json:"userType"`
	Status            string    `json:"status"`
	EmailVerified     bool      `json:"emailVerified"`
	PhoneVerified     bool      `json:"phoneVerified"`
	ProfilePictureURL string    `json:"profilePictureUrl"`
	CreatedAt         string    `json:"createdAt"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
	Code    int    `json:"code,omitempty"`
}

// SuccessResponse represents a success response
type SuccessResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}
