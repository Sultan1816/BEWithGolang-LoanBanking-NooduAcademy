package imgbb

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"strings"
	"testing"

	"noodu-login-service/internal/customerprofile"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (roundTrip roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return roundTrip(request)
}

func TestUploadSendsBase64AndReturnsImageMetadata(t *testing.T) {
	imageBytes := []byte("image-bytes-for-test")
	client := NewClient("test-api-key")
	client.httpClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodPost || request.URL.Path != "/1/upload" {
			t.Fatalf("request = %s %s, want POST /1/upload", request.Method, request.URL.Path)
		}
		if request.URL.Query().Get("key") != "test-api-key" {
			t.Fatal("request did not include configured API key")
		}
		if name := request.URL.Query().Get("name"); name != "alice_payslip" {
			t.Fatalf("image name query = %q, want %q", name, "alice_payslip")
		}
		if err := request.ParseMultipartForm(1 << 20); err != nil {
			t.Fatalf("parse multipart request: %v", err)
		}
		if names := request.MultipartForm.Value["name"]; len(names) != 0 {
			t.Fatalf("image name was sent as multipart field %q, want it in the query", names)
		}
		encoded := request.FormValue("image")
		decoded, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			t.Fatalf("decode uploaded image: %v", err)
		}
		if string(decoded) != string(imageBytes) {
			t.Fatalf("uploaded image = %q, want %q", decoded, imageBytes)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(`{"success":true,"data":{"id":"img123","url":"https://i.ibb.co/img123/photo.jpg"}}`)),
		}, nil
	})}

	image, err := client.Upload(context.Background(), customerprofile.ImageUpload{
		Filename:    "alice_payslip",
		ContentType: "image/jpeg",
		Data:        imageBytes,
	})
	if err != nil {
		t.Fatal(err)
	}
	if image.ID != "img123" || image.URL != "https://i.ibb.co/img123/photo.jpg" {
		t.Fatalf("uploaded image = %+v, want returned ImgBB metadata", image)
	}
}

func TestUploadRejectsNonHTTPSOrNonImgBBURL(t *testing.T) {
	for _, imageURL := range []string{
		"http://i.ibb.co/image.jpg",
		"https://attacker.example/image.jpg",
	} {
		t.Run(imageURL, func(t *testing.T) {
			client := NewClient("test-api-key")
			client.httpClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				body := `{"success":true,"data":{"id":"img123","url":"` + imageURL + `"}}`
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader(body)),
				}, nil
			})}
			_, err := client.Upload(context.Background(), customerprofile.ImageUpload{Data: []byte("image")})
			if err == nil {
				t.Fatal("expected invalid ImgBB image URL to be rejected")
			}
		})
	}
}

func TestUploadIncludesImgBBErrorDetails(t *testing.T) {
	client := NewClient("test-api-key")
	client.httpClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusBadRequest,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(`{"error":{"code":100,"message":"Invalid API key."}}`)),
		}, nil
	})}

	_, err := client.Upload(context.Background(), customerprofile.ImageUpload{Data: []byte("image")})
	if err == nil || !strings.Contains(err.Error(), "Invalid API key.") || !strings.Contains(err.Error(), "error code 100") {
		t.Fatalf("upload error = %v, want ImgBB error code and message", err)
	}
}
