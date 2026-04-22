package analyzer

import (
	"context"
	"errors"
	"fmt"
)

const DefaultLimit = 10
const MaxLimit = 50

var ErrEmptyInput = errors.New("either image file or image_url must be provided")

type VisionClient interface {
	DetectLabelsFromURI(ctx context.Context, imageURI string, limit int) ([]string, error)
	DetectLabelsFromBytes(ctx context.Context, image []byte, limit int) ([]string, error)
}

type Service interface {
	Analyze(ctx context.Context, req AnalyzeRequest) ([]string, error)
}

type AnalyzeRequest struct {
	ImageURL  string
	ImageData []byte
	Limit     int
}

type analyzerService struct {
	client VisionClient
}

func New(client VisionClient) Service {
	return &analyzerService{client: client}
}

func (s *analyzerService) Analyze(ctx context.Context, req AnalyzeRequest) ([]string, error) {
	limit := req.Limit
	if limit <= 0 {
		limit = DefaultLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}

	switch {
	case len(req.ImageData) > 0:
		tags, err := s.client.DetectLabelsFromBytes(ctx, req.ImageData, limit)
		if err != nil {
			return nil, fmt.Errorf("detect labels from bytes: %w", err)
		}
		return tags, nil
	case req.ImageURL != "":
		tags, err := s.client.DetectLabelsFromURI(ctx, req.ImageURL, limit)
		if err != nil {
			return nil, fmt.Errorf("detect labels from uri: %w", err)
		}
		return tags, nil
	default:
		return nil, ErrEmptyInput
	}
}
