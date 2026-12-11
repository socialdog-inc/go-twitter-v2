package twitter

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// multiByteQuery returns a query of n multi-byte characters.
// "あ" is 3 bytes in UTF-8, so the query is 3n bytes long.
func multiByteQuery(n int) string {
	return strings.Repeat("あ", n)
}

func newQueryLengthTestClient() *Client {
	return &Client{
		Authorizer: &mockAuth{},
		Host:       "https://api.example.com",
		Client: mockHTTPClient(func(req *http.Request) *http.Response {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"data":[],"meta":{}}`)),
				Header:     http.Header{},
			}
		}),
	}
}

func TestClient_TweetRecentSearch_QueryLength(t *testing.T) {
	t.Run("accepts a query at the character limit even if its bytes exceed the limit", func(t *testing.T) {
		_, err := newQueryLengthTestClient().TweetRecentSearch(context.Background(), multiByteQuery(tweetRecentSearchQueryLength), TweetRecentSearchOpts{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
	t.Run("returns ErrParameter for a query over the character limit", func(t *testing.T) {
		_, err := newQueryLengthTestClient().TweetRecentSearch(context.Background(), multiByteQuery(tweetRecentSearchQueryLength+1), TweetRecentSearchOpts{})
		if !errors.Is(err, ErrParameter) {
			t.Fatalf("want ErrParameter, got %v", err)
		}
	})
}

func TestClient_TweetSearch_QueryLength(t *testing.T) {
	t.Run("accepts a query at the character limit even if its bytes exceed the limit", func(t *testing.T) {
		_, err := newQueryLengthTestClient().TweetSearch(context.Background(), multiByteQuery(tweetSearchQueryLength), TweetSearchOpts{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
	t.Run("returns ErrParameter for a query over the character limit", func(t *testing.T) {
		_, err := newQueryLengthTestClient().TweetSearch(context.Background(), multiByteQuery(tweetSearchQueryLength+1), TweetSearchOpts{})
		if !errors.Is(err, ErrParameter) {
			t.Fatalf("want ErrParameter, got %v", err)
		}
	})
}

func TestClient_TweetRecentCounts_QueryLength(t *testing.T) {
	t.Run("accepts a query at the character limit even if its bytes exceed the limit", func(t *testing.T) {
		_, err := newQueryLengthTestClient().TweetRecentCounts(context.Background(), multiByteQuery(tweetRecentCountsQueryLength), TweetRecentCountsOpts{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
	t.Run("returns ErrParameter for a query over the character limit", func(t *testing.T) {
		_, err := newQueryLengthTestClient().TweetRecentCounts(context.Background(), multiByteQuery(tweetRecentCountsQueryLength+1), TweetRecentCountsOpts{})
		if !errors.Is(err, ErrParameter) {
			t.Fatalf("want ErrParameter, got %v", err)
		}
	})
}

func TestClient_TweetAllCounts_QueryLength(t *testing.T) {
	t.Run("accepts a query at the character limit even if its bytes exceed the limit", func(t *testing.T) {
		_, err := newQueryLengthTestClient().TweetAllCounts(context.Background(), multiByteQuery(tweetAllCountsQueryLength), TweetAllCountsOpts{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
	t.Run("returns ErrParameter for a query over the character limit", func(t *testing.T) {
		_, err := newQueryLengthTestClient().TweetAllCounts(context.Background(), multiByteQuery(tweetAllCountsQueryLength+1), TweetAllCountsOpts{})
		if !errors.Is(err, ErrParameter) {
			t.Fatalf("want ErrParameter, got %v", err)
		}
	})
}
