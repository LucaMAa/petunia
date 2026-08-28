package dto

type FamilyChatMessageDto struct {
	Body string `json:"body" binding:"required,min=1,max=4000"`
}
