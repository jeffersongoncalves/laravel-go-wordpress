package wordpress_test

import (
	"errors"
	"net/url"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-wordpress"
)

func wp() *wordpress.Client {
	cfg := wordpress.DefaultConfig()
	cfg.BaseURL, cfg.Username, cfg.ApplicationPassword = "https://blog.test", "admin", "abcd efgh"
	return wordpress.WithConfig(cfg)
}

func TestCallsTheAPI(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{wordpress.New()}})
	http := httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]any{"id": 5}))
	ctx := client.Context()
	w := wp()

	if _, err := w.Posts().List(ctx, url.Values{"status": {"draft"}, "per_page": {"5"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Posts().Create(ctx, map[string]any{"title": "Hello", "status": "publish"}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.CreateCategory(ctx, "News", "news", map[string]any{"parent": 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.UploadMedia(ctx, "cat.png", []byte("PNG"), "image/png", url.Values{"alt_text": {"A cat"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Media().Delete(ctx, 9, true); err != nil {
		t.Fatal(err)
	}

	sent := http.Sent()
	if sent[0].URL != "https://blog.test/wp-json/wp/v2/posts?per_page=5&status=draft" ||
		!sent[0].HasHeader("Authorization", "Basic YWRtaW46YWJjZCBlZmdo") {
		t.Errorf("sent[0] = %s %v", sent[0].URL, sent[0].Header)
	}
	category, _ := sent[2].JSON[map[string]any]()
	if !reflect.DeepEqual(category, map[string]any{"name": "News", "slug": "news", "parent": float64(2)}) {
		t.Errorf("category = %v", category)
	}
	upload := sent[3]
	if upload.URL != "https://blog.test/wp-json/wp/v2/media?alt_text=A+cat" || !upload.HasHeader("Content-Type", "image/png") ||
		!upload.HasHeader("Content-Disposition", `attachment; filename="cat.png"`) || string(upload.Body) != "PNG" {
		t.Errorf("upload = %s %v %q", upload.URL, upload.Header, upload.Body)
	}
	if sent[4].URL != "https://blog.test/wp-json/wp/v2/media/9?force=true" {
		t.Errorf("sent[4] = %s", sent[4].URL)
	}
}

func TestReportsErrors(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{})
	httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]any{
		"code": "rest_post_invalid_id", "message": "Invalid post ID.", "data": map[string]any{"status": 404}}).WithStatus(404))

	_, err := wp().Posts().Get(client.Context(), 1, nil)
	var api *wordpress.APIError
	if !errors.As(err, &api) || api.Status != 404 || api.Code != "rest_post_invalid_id" || api.Message != "Invalid post ID." {
		t.Errorf("err = %v", err)
	}
}
