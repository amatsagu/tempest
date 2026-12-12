package discord

import (
	json "encoding/json/v2"
	"strings"
	"testing"
)

func TestThumbnailSize(t *testing.T) {
	thumbnail := ThumbnailComponent{
		Type:  ThumbnailComponentType,
		Media: UnfurledMediaItem{URL: "https://example.com/preview.png"},
		Size:  SmallThumbnailSize,
	}
	encoded := string(mustMarshalJSON(t, thumbnail))
	if !strings.Contains(encoded, `"size":4`) {
		t.Fatalf("expected size:4, got %s", encoded)
	}

	defaultSize := ThumbnailComponent{
		Type:  ThumbnailComponentType,
		Media: UnfurledMediaItem{URL: "https://example.com/preview.png"},
	}
	if encoded := string(mustMarshalJSON(t, defaultSize)); strings.Contains(encoded, `"size"`) {
		t.Fatalf("expected default size to be omitted, got %s", encoded)
	}

	var decoded ThumbnailComponent
	if err := json.Unmarshal([]byte(`{"type":11,"media":{"url":"https://example.com/a.png"},"size":2}`), &decoded); err != nil {
		t.Fatalf("unmarshal thumbnail: %v", err)
	}
	if decoded.Size != MediumResponsiveThumbnailSize {
		t.Fatalf("size = %d, want %d", decoded.Size, MediumResponsiveThumbnailSize)
	}
}
