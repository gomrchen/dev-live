package tx

import (
	"strings"
	"testing"
)

func TestStreamName(t *testing.T) {
	if got := StreamName(123); got != "room_123" {
		t.Fatalf("StreamName: got %s, want room_123", got)
	}
}

func TestBuildURLs(t *testing.T) {
	push, play := BuildURLs(99)
	if !strings.HasPrefix(push, "rtmp://") {
		t.Fatalf("push url not rtmp: %s", push)
	}
	if !strings.Contains(push, "room_99") {
		t.Fatalf("push url missing stream: %s", push)
	}
	if !strings.Contains(push, "txSecret=") || !strings.Contains(push, "txTime=") {
		t.Fatalf("push url missing signature params: %s", push)
	}
	if !strings.Contains(play, "room_99") || !strings.Contains(play, ".m3u8") {
		t.Fatalf("play url malformed: %s", play)
	}
}
