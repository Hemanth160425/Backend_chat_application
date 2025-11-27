package dto

// for future expansion (update profile, change password, etc.)
type UpdateProfileDTO struct {
    Username string `json:"username" binding:"required,min=3,max=30"`
}
