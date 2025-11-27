package dto

type CreateTodoDTO struct {
    Title   string `json:"title" binding:"required,min=1,max=100"`
    Details string `json:"details" binding:"max=500"`
}

type UpdateTodoDTO struct {
    Title   string `json:"title" binding:"required,min=1,max=100"`
    Details string `json:"details" binding:"max=500"`
    Done    bool   `json:"done"`
}
