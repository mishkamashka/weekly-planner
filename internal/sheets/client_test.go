package sheets

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func day(s string) time.Time {
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return d
}

func TestWeekLabel(t *testing.T) {
	tests := map[string]string{
		"2026-02-02": "2–8 Feb 2026",
		"2026-03-02": "2–8 Mar 2026",
		"2026-03-08": "2–8 Mar 2026",
		"2026-04-01": "30 Mar – 5 Apr 2026",
		"2026-12-31": "28 Dec 2026 – 3 Jan 2027",
		"2027-01-03": "28 Dec 2026 – 3 Jan 2027",
	}
	for date, want := range tests {
		if got := weekLabel(day(date)); got != want {
			t.Errorf("weekLabel(%s) = %q, want %q", date, got, want)
		}
	}
}

func TestWriteEnergyFollowsRedirect(t *testing.T) {
	var got energyRequest
	mux := http.NewServeMux()
	mux.HandleFunc("/exec", func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&got)
		http.Redirect(w, r, "/echo", http.StatusFound)
	})
	mux.HandleFunc("GET /echo", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"ok":true}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	err := NewClient(srv.URL+"/exec", "secret").WriteEnergy(context.Background(), day("2026-12-22"), "tired", "great")
	if err != nil {
		t.Fatal(err)
	}
	want := energyRequest{Type: "energy", Token: "secret", Week: "21–27 Dec 2026", Day: 1, Mental: "tired", Physical: "great"}
	if got != want {
		t.Fatalf("request = %+v, want %+v", got, want)
	}
}

func TestWriteEnergyErrors(t *testing.T) {
	for name, body := range map[string]string{
		"script error": `{"ok":false,"error":"bad token"}`,
		"html page":    `<html>Sign in</html>`,
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte(body))
			}))
			defer srv.Close()
			if err := NewClient(srv.URL, "x").WriteEnergy(context.Background(), day("2026-12-22"), "tired", "great"); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestWriteEnergyErrorHidesURL(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL + "/private-id"
	srv.Close()
	err := NewClient(url, "x").WriteEnergy(context.Background(), day("2026-12-22"), "tired", "great")
	if err == nil || strings.Contains(err.Error(), "private-id") {
		t.Fatalf("unexpected error: %v", err)
	}
}
