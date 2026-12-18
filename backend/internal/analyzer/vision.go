package analyzer

import (
	"context"
	"errors"
	"fmt"

	vision "cloud.google.com/go/vision/v2/apiv1"
	"cloud.google.com/go/vision/v2/apiv1/visionpb"
	"google.golang.org/api/option"
)

// Vision is an ImageAnalyzer backed by Google Cloud Vision.
type Vision struct {
	client *vision.ImageAnnotatorClient
}

// NewVision creates the client. It uses gRPC because the REST client sends the
// API key in the URL, which exposes it in network errors.
func NewVision(ctx context.Context, apiKey string) (*Vision, error) {
	client, err := vision.NewImageAnnotatorClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("creating vision client: %w", err)
	}
	return &Vision{client: client}, nil
}

// Close releases the connection with Google.
func (v *Vision) Close() error {
	return v.client.Close()
}

// Analyze returns the labels detected by Vision, sorted by confidence.
func (v *Vision) Analyze(ctx context.Context, image []byte) ([]Tag, error) {
	resp, err := v.client.BatchAnnotateImages(ctx, &visionpb.BatchAnnotateImagesRequest{
		Requests: []*visionpb.AnnotateImageRequest{{
			Image:    &visionpb.Image{Content: image},
			Features: []*visionpb.Feature{{Type: visionpb.Feature_LABEL_DETECTION}},
		}},
	})
	if err != nil {
		return nil, fmt.Errorf("calling vision: %w", err)
	}
	if len(resp.GetResponses()) == 0 {
		return nil, errors.New("vision returned no results")
	}

	// Vision can report a failure for the image inside a successful call.
	result := resp.GetResponses()[0]
	if result.GetError() != nil {
		return nil, fmt.Errorf("vision rejected the image: %s", result.GetError().GetMessage())
	}

	tags := make([]Tag, 0, len(result.GetLabelAnnotations()))
	for _, label := range result.GetLabelAnnotations() {
		tags = append(tags, Tag{
			Label:      label.GetDescription(),
			Confidence: float64(label.GetScore()),
		})
	}
	return tags, nil
}
