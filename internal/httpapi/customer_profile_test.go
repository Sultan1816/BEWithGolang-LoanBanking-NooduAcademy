package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"noodu-login-service/internal/auth"
	"noodu-login-service/internal/customerprofile"
	"noodu-login-service/internal/customers"
	"noodu-login-service/internal/users"
)

type customerProfileRepository struct {
	profile customers.Profile
	deleted bool
}

type customerProfileUploader struct {
	filenames []string
	err       error
}

func (uploader *customerProfileUploader) Upload(_ context.Context, image customerprofile.ImageUpload) (customerprofile.UploadedImage, error) {
	uploader.filenames = append(uploader.filenames, image.Filename)
	if uploader.err != nil {
		return customerprofile.UploadedImage{}, uploader.err
	}
	return customerprofile.UploadedImage{
		ID:  image.Filename,
		URL: "https://i.ibb.co/" + image.Filename + "/image.jpg",
	}, nil
}

func (repository *customerProfileRepository) ProfileExistsByUserID(context.Context, int64) (bool, error) {
	return false, nil
}

func (repository *customerProfileRepository) CreateProfile(_ context.Context, profile customers.Profile) (customers.Profile, error) {
	profile.ID = 14
	repository.profile = profile
	return profile, nil
}

func (repository *customerProfileRepository) ProfileByUserID(_ context.Context, userID int64) (customers.Profile, error) {
	profile := repository.profile
	profile.UserID = userID
	return profile, nil
}

func (repository *customerProfileRepository) UpdateProfileByUserID(_ context.Context, profile customers.Profile) (customers.Profile, error) {
	repository.profile = profile
	return profile, nil
}

func (repository *customerProfileRepository) DeleteProfile(context.Context, int64) error {
	repository.deleted = true
	return nil
}

func (repository *customerProfileRepository) CreateEmergencyContact(_ context.Context, customerID int64, name, phone, relationship string) (customers.EmergencyContact, error) {
	return customers.EmergencyContact{
		ID:           1,
		CustomerID:   customerID,
		ContactName:  name,
		ContactPhone: phone,
		Relationship: relationship,
	}, nil
}

func (repository *customerProfileRepository) EmergencyContactsByCustomerID(_ context.Context, customerID int64) ([]customers.EmergencyContact, error) {
	return []customers.EmergencyContact{
		{
			ID:           1,
			CustomerID:   customerID,
			ContactName:  "Budi",
			ContactPhone: "08123456789",
			Relationship: "Orang Tua",
		},
	}, nil
}

func TestCreateCustomerProfileUsesAuthenticatedUserID(t *testing.T) {
	userStore := &testStore{user: users.User{ID: 7, Username: "alice", Email: "alice@example.com", IsActive: true}}
	repository := &customerProfileRepository{}
	uploader := &customerProfileUploader{}
	tokens := auth.NewTokenManager([]byte("0123456789abcdef0123456789abcdef"), "issuer", "audience", time.Minute)
	server := NewWithCustomerProfiles(userStore, testPinger{}, tokens, "", customerprofile.NewService(repository, uploader), nil)
	token, _, err := tokens.Issue(userStore.user.ID)
	if err != nil {
		t.Fatal(err)
	}

	request := newMultipartProfileRequest(t, true)
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusCreated, response.Body.String())
	}
	if repository.profile.UserID != userStore.user.ID {
		t.Fatalf("persisted user ID = %d, want token subject %d", repository.profile.UserID, userStore.user.ID)
	}
	if repository.profile.KTPImageID == nil || repository.profile.KTPImageURL == nil {
		t.Fatal("response profile should include image ID and URL")
	}
	wantFilenames := []string{"alice_ktp", "alice_selfie", "alice_payslip"}
	if len(uploader.filenames) != len(wantFilenames) {
		t.Fatalf("uploaded filenames = %v, want %v", uploader.filenames, wantFilenames)
	}
	for i, filename := range wantFilenames {
		if uploader.filenames[i] != filename {
			t.Errorf("uploaded filename[%d] = %q, want %q", i, uploader.filenames[i], filename)
		}
	}

	getRequest := httptest.NewRequest(http.MethodGet, "/api/v1/customers/profile", nil)
	getRequest.Header.Set("Authorization", "Bearer "+token)
	getResponse := httptest.NewRecorder()
	server.Handler().ServeHTTP(getResponse, getRequest)
	if getResponse.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want %d; body: %s", getResponse.Code, http.StatusOK, getResponse.Body.String())
	}
	if !strings.Contains(getResponse.Body.String(), "ktp_image_url") {
		t.Fatal("GET response should include image URL for the frontend")
	}
}

func TestUpdateAndDeleteOwnCustomerProfile(t *testing.T) {
	userStore := &testStore{user: users.User{ID: 7, Username: "alice", Email: "alice@example.com", IsActive: true}}
	repository := &customerProfileRepository{profile: customers.Profile{UserID: 7, NIK: "1234567890123456"}}
	tokens := auth.NewTokenManager([]byte("0123456789abcdef0123456789abcdef"), "issuer", "audience", time.Minute)
	server := NewWithCustomerProfiles(userStore, testPinger{}, tokens, "", customerprofile.NewService(repository, &customerProfileUploader{}), nil)
	token, _, err := tokens.Issue(userStore.user.ID)
	if err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPatch, "/api/v1/customers/profile", strings.NewReader(`{"address":"Jalan Baru"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("PATCH status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if repository.profile.Address == nil || *repository.profile.Address != "Jalan Baru" {
		t.Fatalf("updated address = %v, want Jalan Baru", repository.profile.Address)
	}

	deleteRequest := httptest.NewRequest(http.MethodDelete, "/api/v1/customers/profile", nil)
	deleteRequest.Header.Set("Authorization", "Bearer "+token)
	deleteResponse := httptest.NewRecorder()
	server.Handler().ServeHTTP(deleteResponse, deleteRequest)
	if deleteResponse.Code != http.StatusNoContent || !repository.deleted {
		t.Fatalf("DELETE status = %d, deleted = %t; want 204 and deleted profile", deleteResponse.Code, repository.deleted)
	}
}

func TestCreateCustomerProfileReturnsBadGatewayWhenImageUploadFails(t *testing.T) {
	userStore := &testStore{user: users.User{ID: 7, Username: "alice", Email: "alice@example.com", IsActive: true}}
	repository := &customerProfileRepository{}
	uploader := &customerProfileUploader{err: errors.New("ImgBB returned HTTP status 400")}
	tokens := auth.NewTokenManager([]byte("0123456789abcdef0123456789abcdef"), "issuer", "audience", time.Minute)
	server := NewWithCustomerProfiles(userStore, testPinger{}, tokens, "", customerprofile.NewService(repository, uploader), nil)
	token, _, err := tokens.Issue(userStore.user.ID)
	if err != nil {
		t.Fatal(err)
	}

	request := newMultipartProfileRequest(t, false)
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusBadGateway || !strings.Contains(response.Body.String(), `"code":"image_upload_failed"`) {
		t.Fatalf("status = %d, body = %s; want 502 image_upload_failed", response.Code, response.Body.String())
	}
}

func newMultipartProfileRequest(t *testing.T, includeUserID bool) *http.Request {
	t.Helper()
	var body bytes.Buffer
	var imageBytes bytes.Buffer
	testImage := image.NewRGBA(image.Rect(0, 0, 1, 1))
	testImage.Set(0, 0, color.White)
	if err := png.Encode(&imageBytes, testImage); err != nil {
		t.Fatal(err)
	}
	writer := multipart.NewWriter(&body)
	fields := map[string]string{
		"nik":           "1234567890123456",
		"address":       "Jalan Merdeka",
		"ktp_image":     "ktp.jpg",
		"selfie_image":  "selfie.jpg",
		"payslip_image": "payslip.jpg",
	}
	if includeUserID {
		fields["user_id"] = "999"
	}
	for field, filename := range fields {
		if field == "ktp_image" || field == "selfie_image" || field == "payslip_image" {
			part, err := writer.CreateFormFile(field, filename)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := part.Write(imageBytes.Bytes()); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := writer.WriteField(field, filename); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/customers/profile", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request
}

func TestUpdateCustomerProfileImages(t *testing.T) {
	oldKTPID := "old_ktp"
	oldKTPURL := "https://i.ibb.co/old_ktp/image.jpg"
	userStore := &testStore{user: users.User{ID: 7, Username: "alice", Email: "alice@example.com", IsActive: true}}
	repository := &customerProfileRepository{profile: customers.Profile{
		ID:          14,
		UserID:      7,
		NIK:         "1234567890123456",
		KTPImageID:  &oldKTPID,
		KTPImageURL: &oldKTPURL,
	}}
	uploader := &customerProfileUploader{}
	tokens := auth.NewTokenManager([]byte("0123456789abcdef0123456789abcdef"), "issuer", "audience", time.Minute)
	server := NewWithCustomerProfiles(userStore, testPinger{}, tokens, "", customerprofile.NewService(repository, uploader), nil)
	token, _, err := tokens.Issue(userStore.user.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Buat single file multipart form untuk mengupdate selfie_image saja
	var body bytes.Buffer
	var imageBytes bytes.Buffer
	testImage := image.NewRGBA(image.Rect(0, 0, 1, 1))
	testImage.Set(0, 0, color.White)
	if err := png.Encode(&imageBytes, testImage); err != nil {
		t.Fatal(err)
	}
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("selfie_image", "new_selfie.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(imageBytes.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	// Test PATCH /api/v1/customers/profile/images
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/customers/profile/images", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	resp := httptest.NewRecorder()
	server.Handler().ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", resp.Code, http.StatusOK, resp.Body.String())
	}
	if repository.profile.SelfieImageURL == nil || !strings.Contains(*repository.profile.SelfieImageURL, "alice_selfie") {
		t.Fatalf("selfie_image_url = %v, want url containing alice_selfie", repository.profile.SelfieImageURL)
	}
	// KTP lama harus tetap ada tidak tertimpa
	if repository.profile.KTPImageID == nil || *repository.profile.KTPImageID != "old_ktp" {
		t.Fatalf("ktp_image_id was overwritten: %v", repository.profile.KTPImageID)
	}
}

func TestCreateAndGetEmergencyContacts(t *testing.T) {
	userStore := &testStore{user: users.User{ID: 7, Username: "alice", Email: "alice@example.com", IsActive: true}}
	repository := &customerProfileRepository{profile: customers.Profile{
		ID:     14,
		UserID: 7,
		NIK:    "1234567890123456",
	}}
	uploader := &customerProfileUploader{}
	tokens := auth.NewTokenManager([]byte("0123456789abcdef0123456789abcdef"), "issuer", "audience", time.Minute)
	server := NewWithCustomerProfiles(userStore, testPinger{}, tokens, "", customerprofile.NewService(repository, uploader), nil)
	token, _, err := tokens.Issue(userStore.user.ID)
	if err != nil {
		t.Fatal(err)
	}

	// 1. Test POST /api/v1/customers/emergency-contacts
	bodyJSON := `{"contact_name":"Budi Santoso","contact_phone":"08123456789","relationship":"Orang Tua"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/customers/emergency-contacts", strings.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp := httptest.NewRecorder()
	server.Handler().ServeHTTP(resp, req)

	if resp.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", resp.Code, http.StatusCreated, resp.Body.String())
	}

	var createdResp struct {
		Data struct {
			ID           int64  `json:"id"`
			CustomerID   int64  `json:"customer_id"`
			ContactName  string `json:"contact_name"`
			ContactPhone string `json:"contact_phone"`
			Relationship string `json:"relationship"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&createdResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if createdResp.Data.ContactName != "Budi Santoso" {
		t.Fatalf("got contact_name %s, want Budi Santoso", createdResp.Data.ContactName)
	}
	if createdResp.Data.CustomerID != 14 {
		t.Fatalf("got customer_id %d, want 14", createdResp.Data.CustomerID)
	}

	// 2. Test GET /api/v1/customers/emergency-contacts
	getReq := httptest.NewRequest(http.MethodGet, "/api/v1/customers/emergency-contacts", nil)
	getReq.Header.Set("Authorization", "Bearer "+token)
	getResp := httptest.NewRecorder()
	server.Handler().ServeHTTP(getResp, getReq)

	if getResp.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want %d; body: %s", getResp.Code, http.StatusOK, getResp.Body.String())
	}
}
