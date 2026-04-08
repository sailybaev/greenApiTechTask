package services

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/sailybaev/greenapi/internal/models"
	"github.com/sailybaev/greenapi/pkg/httpclient"
)

type GreenAPIService struct {
	client  *httpclient.Client
	baseURL string
}

func NewGreenAPIService(baseURL string) *GreenAPIService {
	return &GreenAPIService{
		client:  httpclient.New(baseURL, 15*time.Second),
		baseURL: baseURL,
	}
}

func (s *GreenAPIService) GetSettings(id, token string) (any, error) {
	return s.get(fmt.Sprintf("/waInstance%s/getSettings/%s", id, token))
}

func (s *GreenAPIService) GetStateInstance(id, token string) (any, error) {
	return s.get(fmt.Sprintf("/waInstance%s/getStateInstance/%s", id, token))
}

func (s *GreenAPIService) SendMessage(req *models.SendMessageRequest) (any, error) {
	body := map[string]string{"chatId": req.ChatID, "message": req.Message}
	return s.post(fmt.Sprintf("/waInstance%s/sendMessage/%s", req.IDInstance, req.APITokenInstance), body)
}

func (s *GreenAPIService) SendFileByURL(req *models.SendFileByURLRequest) (any, error) {
	body := map[string]string{
		"chatId":   req.ChatID,
		"urlFile":  req.URLFile,
		"fileName": req.FileName,
		"caption":  req.Caption,
	}
	return s.post(fmt.Sprintf("/waInstance%s/sendFileByUrl/%s", req.IDInstance, req.APITokenInstance), body)
}

func (s *GreenAPIService) get(path string) (any, error) {
	data, status, err := s.client.Get(s.baseURL + path)
	if err != nil {
		return nil, err
	}
	return decode(data, status)
}

func (s *GreenAPIService) post(path string, payload any) (any, error) {
	data, status, err := s.client.PostJSON(s.baseURL+path, payload)
	if err != nil {
		return nil, err
	}
	return decode(data, status)
}

func decode(raw []byte, status int) (any, error) {
	if status >= 400 {
		return nil, fmt.Errorf("green-api returned %d: %s", status, raw)
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}
