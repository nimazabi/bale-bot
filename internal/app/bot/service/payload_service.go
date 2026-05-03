package service

import (
	"fmt"

	"github.com/nimazabi/bale-bot/internal/app/core/logger"
	payloadcms "github.com/nimazabi/bale-bot/internal/app/integrations/payloadcms"
)

type PayloadService struct {
	client *payloadcms.Client
}

func NewPayloadService(client *payloadcms.Client) *PayloadService {
	return &PayloadService{
		client: client,
	}
}

func (s *PayloadService) GetIntegrations() ([]map[string]interface{}, error) {
	return s.client.GetIntegrations()
}

func (s *PayloadService) FetchMedias() ([]payloadcms.Media, error) {
	media, err := s.client.GetMedia()
	if err != nil {
		logger.Error("PayloadCMS: " + err.Error())
		return nil, err
	}
	logger.Info(fmt.Sprintf("Fetched %d media items", len(media)))
	return media, nil
}
