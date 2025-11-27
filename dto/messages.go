package dto

type SendMessageDTO struct {
    Receiver string `json:"receiver" binding:"required,email"`
    Text     string `json:"text" binding:"required,min=1,max=2000"`
}
