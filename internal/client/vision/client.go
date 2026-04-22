package vision

import (
	"context"
	"fmt"

	vision "cloud.google.com/go/vision/apiv1"
	imagepb "cloud.google.com/go/vision/v2/apiv1/visionpb"
)

type Client interface {
	DetectLabelsFromURI(ctx context.Context, imageURI string, limit int) ([]string, error)
	DetectLabelsFromBytes(ctx context.Context, image []byte, limit int) ([]string, error)
	Close() error
}

type GoogleVisionClient struct {
	client *vision.ImageAnnotatorClient
}

func NewGoogleVisionClient(ctx context.Context) (*GoogleVisionClient, error) {
	c, err := vision.NewImageAnnotatorClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("new image annotator client: %w", err)
	}

	return &GoogleVisionClient{client: c}, nil
}

func (c *GoogleVisionClient) Close() error {
	return c.client.Close()
}

func (c *GoogleVisionClient) DetectLabelsFromURI(ctx context.Context, imageURI string, limit int) ([]string, error) {
	img := &imagepb.Image{
		Source: &imagepb.ImageSource{
			ImageUri: imageURI,
		},
	}
	return c.detectLabels(ctx, img, limit)
}

func (c *GoogleVisionClient) DetectLabelsFromBytes(ctx context.Context, image []byte, limit int) ([]string, error) {
	img := &imagepb.Image{
		Content: image,
	}
	return c.detectLabels(ctx, img, limit)
}

func (c *GoogleVisionClient) detectLabels(ctx context.Context, img *imagepb.Image, limit int) ([]string, error) {
	req := &imagepb.AnnotateImageRequest{
		Image: img,
		Features: []*imagepb.Feature{
			{
				Type:       imagepb.Feature_LABEL_DETECTION,
				MaxResults: int32(limit),
			},
		},
	}

	resp, err := c.client.AnnotateImage(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("annotate image: %w", err)
	}

	tags := make([]string, 0, len(resp.LabelAnnotations))
	for _, label := range resp.LabelAnnotations {
		if label.Description != "" {
			tags = append(tags, label.Description)
		}
	}
	return tags, nil
}
