package analyzer

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	vision "cloud.google.com/go/vision/v2/apiv1"
	"cloud.google.com/go/vision/v2/apiv1/visionpb"
	"google.golang.org/api/option"
	statuspb "google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func TestAnalyzeMapsVisionLabelsToTags(t *testing.T) {
	// Labels taken from a real Vision response for a photo of a car.
	server := &fakeVision{response: singleResponse(&visionpb.AnnotateImageResponse{
		LabelAnnotations: []*visionpb.EntityAnnotation{
			{Description: "Car", Score: 0.99154454},
			{Description: "Land vehicle", Score: 0.9883012},
		},
	})}

	tags, err := newTestVision(t, server).Analyze(context.Background(), []byte("image"))
	if err != nil {
		t.Fatalf("Analyze() error: %v", err)
	}

	if len(tags) != 2 {
		t.Fatalf("got %d tags, want 2", len(tags))
	}
	want := Tag{Label: "Car", Confidence: float64(float32(0.99154454))}
	if tags[0] != want {
		t.Errorf("first tag = %+v, want %+v", tags[0], want)
	}
	if tags[1].Label != "Land vehicle" {
		t.Errorf("second label = %q, want Land vehicle", tags[1].Label)
	}
}

func TestAnalyzeSendsImageForLabelDetection(t *testing.T) {
	server := &fakeVision{response: singleResponse(&visionpb.AnnotateImageResponse{})}

	if _, err := newTestVision(t, server).Analyze(context.Background(), []byte("image")); err != nil {
		t.Fatalf("Analyze() error: %v", err)
	}

	sent := server.request.GetRequests()[0]
	if got := string(sent.GetImage().GetContent()); got != "image" {
		t.Errorf("image content = %q, want %q", got, "image")
	}
	if len(sent.GetFeatures()) != 1 || sent.GetFeatures()[0].GetType() != visionpb.Feature_LABEL_DETECTION {
		t.Errorf("features = %v, want only LABEL_DETECTION", sent.GetFeatures())
	}
}

func TestAnalyzeReturnsEmptyListWithoutLabels(t *testing.T) {
	server := &fakeVision{response: singleResponse(&visionpb.AnnotateImageResponse{})}

	tags, err := newTestVision(t, server).Analyze(context.Background(), []byte("image"))
	if err != nil {
		t.Fatalf("Analyze() error: %v", err)
	}

	// A nil slice would be encoded as null instead of [] in the API response.
	if tags == nil || len(tags) != 0 {
		t.Errorf("tags = %#v, want an empty non-nil slice", tags)
	}
}

func TestAnalyzeFailsWhenCallFails(t *testing.T) {
	server := &fakeVision{err: status.Error(codes.PermissionDenied, "denied")}

	_, err := newTestVision(t, server).Analyze(context.Background(), []byte("image"))

	if status.Code(err) != codes.PermissionDenied {
		t.Errorf("error = %v, want it to wrap PermissionDenied", err)
	}
}

// The handler answers 504 only if the SDK keeps this error recognizable.
func TestAnalyzeReturnsDeadlineExceededOnTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := newTestVision(t, &fakeVision{hang: true}).Analyze(ctx, []byte("image"))

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error = %v, want DeadlineExceeded", err)
	}
}

func TestAnalyzeFailsWhenVisionRejectsImage(t *testing.T) {
	server := &fakeVision{response: singleResponse(&visionpb.AnnotateImageResponse{
		Error: &statuspb.Status{Message: "bad image data"},
	})}

	_, err := newTestVision(t, server).Analyze(context.Background(), []byte("image"))

	if err == nil || !strings.Contains(err.Error(), "bad image data") {
		t.Errorf("error = %v, want it to include the reason from Vision", err)
	}
}

func TestAnalyzeFailsWithoutResults(t *testing.T) {
	server := &fakeVision{response: &visionpb.BatchAnnotateImagesResponse{}}

	if _, err := newTestVision(t, server).Analyze(context.Background(), []byte("image")); err == nil {
		t.Error("Analyze() succeeded, want an error")
	}
}

func TestNewVisionCreatesClientWithAPIKey(t *testing.T) {
	v, err := NewVision(context.Background(), "fake-key-for-tests")
	if err != nil {
		t.Fatalf("NewVision() error: %v", err)
	}
	if err := v.Close(); err != nil {
		t.Errorf("Close() error: %v", err)
	}
}

// fakeVision is a local gRPC server that replaces Google in the tests.
type fakeVision struct {
	visionpb.UnimplementedImageAnnotatorServer
	response *visionpb.BatchAnnotateImagesResponse
	err      error
	request  *visionpb.BatchAnnotateImagesRequest
	hang     bool // never answer, to simulate a slow service
}

func (f *fakeVision) BatchAnnotateImages(ctx context.Context, req *visionpb.BatchAnnotateImagesRequest) (*visionpb.BatchAnnotateImagesResponse, error) {
	if f.hang {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	f.request = req
	return f.response, f.err
}

func singleResponse(r *visionpb.AnnotateImageResponse) *visionpb.BatchAnnotateImagesResponse {
	return &visionpb.BatchAnnotateImagesResponse{Responses: []*visionpb.AnnotateImageResponse{r}}
}

func newTestVision(t *testing.T, fake *fakeVision) *Vision {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listening: %v", err)
	}
	server := grpc.NewServer()
	visionpb.RegisterImageAnnotatorServer(server, fake)
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)

	conn, err := grpc.NewClient(listener.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("connecting: %v", err)
	}
	client, err := vision.NewImageAnnotatorClient(context.Background(), option.WithGRPCConn(conn))
	if err != nil {
		t.Fatalf("creating client: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return &Vision{client: client}
}
