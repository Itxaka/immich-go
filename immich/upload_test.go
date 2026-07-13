package immich

import (
	"context"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Masterminds/semver/v3"
	"github.com/simulot/immich-go/internal/assets"
)

func TestSupportsLockedVisibility(t *testing.T) {
	cases := []struct {
		name    string
		version string
		want    bool
	}{
		{name: "unset version returns false", version: "", want: false},
		{name: "older than 1.128 returns false", version: "1.127.9", want: false},
		{name: "exactly 1.128.0 returns true", version: "1.128.0", want: true},
		{name: "1.128 patch returns true", version: "1.128.4", want: true},
		{name: "newer 1.x returns true", version: "1.130.0", want: true},
		{name: "v3 returns true", version: "3.0.2", want: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ic := &ImmichClient{}
			if c.version != "" {
				ic.serverVersion = semver.MustParse(c.version)
			}
			if got := ic.SupportsLockedVisibility(); got != c.want {
				t.Errorf("SupportsLockedVisibility() = %t, want %t", got, c.want)
			}
		})
	}
}

func TestResolveVisibility(t *testing.T) {
	newest := semver.MustParse("3.0.2")
	cases := []struct {
		name    string
		version *semver.Version
		asset   *assets.Asset
		want    string
	}{
		{
			name:    "locked uploads straight to locked",
			version: newest,
			asset:   &assets.Asset{Visibility: assets.VisibilityLocked},
			want:    "locked",
		},
		{
			name:    "explicit archive is preserved",
			version: newest,
			asset:   &assets.Asset{Visibility: assets.VisibilityArchive},
			want:    "archive",
		},
		{
			name:    "explicit hidden is preserved",
			version: newest,
			asset:   &assets.Asset{Visibility: assets.VisibilityHidden},
			want:    "hidden",
		},
		{
			name:    "explicit timeline is preserved",
			version: newest,
			asset:   &assets.Asset{Visibility: assets.VisibilityTimeline},
			want:    "timeline",
		},
		{
			name:    "no visibility falls back to Archived flag",
			version: newest,
			asset:   &assets.Asset{Archived: true},
			want:    "archive",
		},
		{
			name:    "no visibility no archive defaults to timeline",
			version: newest,
			asset:   &assets.Asset{},
			want:    "timeline",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ic := &ImmichClient{serverVersion: c.version}
			if got := ic.resolveVisibility(c.asset); got != c.want {
				t.Errorf("resolveVisibility() = %q, want %q", got, c.want)
			}
		})
	}
}

// stubFileInfo lets the test build a call-values map without touching the disk.
type stubFileInfo struct{ size int64 }

func (s stubFileInfo) Name() string       { return "stub" }
func (s stubFileInfo) Size() int64        { return s.size }
func (s stubFileInfo) Mode() fs.FileMode  { return 0 }
func (s stubFileInfo) ModTime() time.Time { return time.Unix(0, 0) }
func (s stubFileInfo) IsDir() bool        { return false }
func (s stubFileInfo) Sys() any           { return nil }

func TestPrepareCallValuesLockedUploadsStraightToLocked(t *testing.T) {
	// Locked assets are uploaded as visibility=locked. The follow-up metadata
	// PATCH only works when the session has been unlocked via UnlockSession;
	// otherwise the caller (see app/upload/run.go) skips it silently.
	ic := &ImmichClient{serverVersion: semver.MustParse("3.0.2")}
	a := &assets.Asset{
		OriginalFileName: "IMG_0001.jpg",
		Visibility:       assets.VisibilityLocked,
	}
	cv := ic.prepareCallValues(a, stubFileInfo{size: 42}, ".jpg", "image")
	if got := cv["visibility"]; got != "locked" {
		t.Errorf("visibility form field = %q, want %q", got, "locked")
	}
}

func TestGetAboutInfoParsesVersion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"version":"v1.128.0"}`))
	}))
	defer server.Close()

	client, _ := NewImmichClient(server.URL, "test-key")
	if _, err := client.GetAboutInfo(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !client.SupportsLockedVisibility() {
		t.Errorf("expected v1.128.0 server to advertise locked-visibility support")
	}
}
