package main

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
)

func TestMissingDownloadName(t *testing.T) {
	w := httptest.NewRecorder()
	download(w, httptest.NewRequest("GET", "/download", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("missing name: got status %d", w.Code)
	}
}

func TestFailedConversion(t *testing.T) {
	if _, err := exec.LookPath("pdftoppm"); err != nil {
		t.Skip("requires pdftoppm")
	}
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)

	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("uploadfile", "report.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = part.Write([]byte("not a PDF")); err != nil {
		t.Fatal(err)
	}
	if err = form.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/convert", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	w := httptest.NewRecorder()
	convert(w, req)
	if w.Code < 400 {
		t.Fatalf("failed conversion returned %d", w.Code)
	}
	entries, err := os.ReadDir("upload")
	if err != nil || len(entries) != 0 {
		t.Fatalf("unexpected conversion files: %v, %v", entries, err)
	}
}
