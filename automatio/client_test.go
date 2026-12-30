package automatio

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func fakeAPI(t *testing.T, handler http.HandlerFunc) *client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return &client{base: server.URL, key: "made-up", http: server.Client(), pause: time.Millisecond}
}

func TestSearchSendsTheKeyAndNumbersTheResults(t *testing.T) {
	c := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer made-up" {
			t.Error("the key is missing")
		}
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		if _, sent := body["language"]; sent || body["country"] != "ee" {
			t.Errorf("unexpected body %v", body)
		}
		_, _ = io.WriteString(w, `{"success":true,"data":{"results":[{"title":"A","url":"https://a.example"},{"title":"B","url":"https://b.example"}]}}`)
	})
	results, err := c.search(context.Background(), "libraries", "ee", "")
	if err != nil || len(results) != 2 || results[1].Rank != 2 || results[1].URL != "https://b.example" {
		t.Fatalf("got %v, %v", results, err)
	}
}

func TestAPageThatCannotBeReadIsARowAndARefusedKeyIsAnError(t *testing.T) {
	status := http.StatusBadRequest
	c := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, `{"success":false,"error":"No site was found"}`)
	})
	found, err := c.readPage(context.Background(), "https://x.example")
	if err != nil || found.Problem != "No site was found" {
		t.Fatalf("got %v, %v", found, err)
	}
	for _, status = range []int{401, 402, 403, 429, 503} {
		if _, err := c.readPage(context.Background(), "https://x.example"); err == nil {
			t.Errorf("status %d must be an error", status)
		}
	}
}

func TestTasksFollowThePages(t *testing.T) {
	const cursor = "2026-12-30T08:56:22.502Z|1c340ae0"
	c := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("cursor") == cursor {
			_, _ = io.WriteString(w, `{"jobs":[{"jobId":"2","createdAt":"2026-12-30T08:56:32.554Z"}],"nextCursor":null}`)
			return
		}
		_, _ = io.WriteString(w, `{"jobs":[{"jobId":"1","createdAt":"2026-12-30T08:56:32.554Z"}],"nextCursor":"`+cursor+`"}`)
	})
	first, next, err := c.tasks(context.Background(), 1, "")
	if err != nil || len(first) != 1 || next != cursor {
		t.Fatalf("got %v, %q, %v", first, next, err)
	}
	second, next, err := c.tasks(context.Background(), 1, next)
	if err != nil || len(second) != 1 || second[0].ID != "2" || next != "" {
		t.Fatalf("got %v, %q, %v", second, next, err)
	}
}

func TestOnlyWhatPassesIsTriedAgain(t *testing.T) {
	for status, want := range map[int]int{401: 1, 402: 1, 429: 4, 500: 1, 503: 4} {
		calls := 0
		c := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request) {
			calls++
			w.WriteHeader(status)
		})
		if err := c.call(context.Background(), "GET", "/me", nil, nil); err == nil || calls != want {
			t.Errorf("status %d: %d calls, error %v", status, calls, err)
		}
	}
}

func TestALongWaitIsNotWaited(t *testing.T) {
	calls := 0
	c := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.Header().Set("Retry-After", "3600")
		w.WriteHeader(http.StatusTooManyRequests)
	})
	if err := c.call(context.Background(), "GET", "/me", nil, nil); err == nil || calls != 1 {
		t.Errorf("%d calls, error %v", calls, err)
	}
}

func TestBothShapesOfAnErrorAreRead(t *testing.T) {
	for _, body := range []string{`{"error":"Say this"}`, `{"error":{"message":"Say this"}}`} {
		if got := message([]byte(body)); got != "Say this" {
			t.Errorf("got %q", got)
		}
	}
	if got := message([]byte("<html>")); !strings.Contains(got, "refused") {
		t.Errorf("got %q", got)
	}
}
