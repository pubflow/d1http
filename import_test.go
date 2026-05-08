package d1http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestImportSQLFlow(t *testing.T) {
	uploadCalled := false
	uploadSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uploadCalled = true
		if r.Header.Get("Authorization") != "" {
			t.Fatal("presigned upload must not include cloudflare authorization")
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer uploadSrv.Close()

	step := 0
	c, closeFn := testClient(func(w http.ResponseWriter, r *http.Request) {
		step++
		switch step {
		case 1:
			_ = json.NewEncoder(w).Encode(envelope[ImportResponse]{Success: true, Result: ImportResponse{UploadURL: uploadSrv.URL, Status: "upload"}})
		case 2:
			_ = json.NewEncoder(w).Encode(envelope[ImportResponse]{Success: true, Result: ImportResponse{Status: "running"}})
		default:
			_ = json.NewEncoder(w).Encode(envelope[ImportResponse]{Success: true, Result: ImportResponse{Status: "complete", Result: &ImportResult{NumQueries: 1}}})
		}
	})
	defer closeFn()

	res, err := c.ImportSQL(context.Background(), "db", []byte("SELECT 1;"), time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if !uploadCalled {
		t.Fatal("upload not called")
	}
	if res.Status != "complete" {
		t.Fatalf("bad status: %s", res.Status)
	}
}
