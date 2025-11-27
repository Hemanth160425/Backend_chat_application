package dto

type CreatePostDTO struct {
    Content string `json:"content" binding:"required,min=1,max=500"`
}

type UpdatePostDTO struct {
    Content string `json:"content" binding:"required,min=1,max=500"`
}
