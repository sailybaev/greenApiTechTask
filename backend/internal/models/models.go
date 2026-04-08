package models

type InstanceCredentials struct {
	IDInstance       string `json:"idInstance" binding:"required"`
	APITokenInstance string `json:"apiTokenInstance" binding:"required"`
}

type SendMessageRequest struct {
	InstanceCredentials
	ChatID  string `json:"chatId" binding:"required"`
	Message string `json:"message" binding:"required"`
}

type SendFileByURLRequest struct {
	InstanceCredentials
	ChatID   string `json:"chatId" binding:"required"`
	URLFile  string `json:"urlFile" binding:"required"`
	FileName string `json:"fileName" binding:"required"`
	Caption  string `json:"caption"`
}

type APIResponse struct {
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}
