package httpapi

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"

	"noodu-login-service/internal/customerprofile"
	"noodu-login-service/internal/customers"
	"noodu-login-service/internal/users"
)

const (
	maxProfileRequestSize = 26 << 20
	maxProfileImageSize   = 8 << 20
)

func (server *Server) createCustomerProfile(w http.ResponseWriter, request *http.Request) {
	input, documents, err := parseCustomerProfileForm(w, request)
	if err != nil {
		if request.MultipartForm != nil {
			_ = request.MultipartForm.RemoveAll()
		}
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	defer request.MultipartForm.RemoveAll()

	userID := authenticatedUserID(request)
	user, err := server.store.ByID(request.Context(), userID)
	if errors.Is(err, users.ErrNotFound) || (err == nil && !user.IsActive) {
		writeError(w, http.StatusUnauthorized, "invalid_token", "Token tidak berlaku")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "Permintaan tidak dapat diproses")
		return
	}

	documents.KTP.Filename = user.Username + "_ktp"
	documents.Selfie.Filename = user.Username + "_selfie"
	documents.Payslip.Filename = user.Username + "_payslip"

	profile, err := server.customerProfiles.Create(request.Context(), userID, input, documents)
	if errors.Is(err, customerprofile.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, "invalid_profile", "NIK harus 16 digit, tanggal lahir harus YYYY-MM-DD, dan penghasilan tidak boleh negatif")
		return
	}
	if errors.Is(err, customerprofile.ErrInvalidImage) {
		writeError(w, http.StatusBadRequest, "invalid_image", "KTP, selfie, dan slip gaji wajib berupa gambar JPEG atau PNG dengan ukuran maksimal 8 MiB per gambar")
		return
	}
	if errors.Is(err, customerprofile.ErrProfileExists) || isUniqueViolation(err) {
		writeError(w, http.StatusConflict, "profile_exists", "Profil customer atau NIK sudah terdaftar")
		return
	}
	if errors.Is(err, customerprofile.ErrImageUploadFailed) {
		log.Printf("upload customer profile image for user %d: %v", userID, err)
		writeError(w, http.StatusBadGateway, "image_upload_failed", "Layanan penyimpanan gambar gagal menerima upload")
		return
	}
	if err != nil {
		log.Printf("create customer profile for user %d: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Profil customer tidak dapat disimpan")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"data": profile})
}

func (server *Server) getCustomerProfile(w http.ResponseWriter, request *http.Request) {
	userID := authenticatedUserID(request)
	user, err := server.store.ByID(request.Context(), userID)
	if errors.Is(err, users.ErrNotFound) || (err == nil && !user.IsActive) {
		writeError(w, http.StatusUnauthorized, "invalid_token", "Token tidak berlaku")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "Permintaan tidak dapat diproses")
		return
	}

	profile, err := server.customerProfiles.ByUserID(request.Context(), userID)
	if errors.Is(err, customers.ErrNotFound) {
		writeError(w, http.StatusNotFound, "profile_not_found", "Profil customer belum diisi")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "Profil customer tidak dapat dibaca")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": profile})
}

func (server *Server) updateCustomerProfile(w http.ResponseWriter, request *http.Request) {
	if strings.HasPrefix(request.Header.Get("Content-Type"), "multipart/form-data") {
		server.updateCustomerProfileImages(w, request)
		return
	}

	var input customerprofile.UpdateInput
	if err := decodeJSON(w, request, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "Body harus berupa JSON profil yang valid")
		return
	}

	userID := authenticatedUserID(request)
	user, err := server.store.ByID(request.Context(), userID)
	if errors.Is(err, users.ErrNotFound) || (err == nil && !user.IsActive) {
		writeError(w, http.StatusUnauthorized, "invalid_token", "Token tidak berlaku")
		return
	}
	if err != nil {
		log.Printf("load user %d for customer profile update: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Permintaan tidak dapat diproses")
		return
	}

	profile, err := server.customerProfiles.Update(request.Context(), userID, input)
	if errors.Is(err, customerprofile.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, "invalid_profile", "Minimal satu field harus dikirim; NIK harus 16 digit, tanggal lahir YYYY-MM-DD, dan penghasilan tidak boleh negatif")
		return
	}
	if errors.Is(err, customers.ErrNotFound) {
		writeError(w, http.StatusNotFound, "profile_not_found", "Profil customer belum diisi")
		return
	}
	if isUniqueViolation(err) {
		writeError(w, http.StatusConflict, "profile_conflict", "NIK sudah terdaftar")
		return
	}
	if err != nil {
		log.Printf("update customer profile for user %d: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Profil customer tidak dapat diperbarui")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": profile})
}

func (server *Server) deleteCustomerProfile(w http.ResponseWriter, request *http.Request) {
	userID := authenticatedUserID(request)
	user, err := server.store.ByID(request.Context(), userID)
	if errors.Is(err, users.ErrNotFound) || (err == nil && !user.IsActive) {
		writeError(w, http.StatusUnauthorized, "invalid_token", "Token tidak berlaku")
		return
	}
	if err != nil {
		log.Printf("load user %d for customer profile deletion: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Permintaan tidak dapat diproses")
		return
	}

	if err := server.customerProfiles.Delete(request.Context(), userID); errors.Is(err, customers.ErrNotFound) {
		writeError(w, http.StatusNotFound, "profile_not_found", "Profil customer belum diisi")
		return
	} else if err != nil {
		log.Printf("delete customer profile for user %d: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Profil customer tidak dapat dihapus")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (server *Server) updateCustomerProfileImages(w http.ResponseWriter, request *http.Request) {
	if !strings.HasPrefix(request.Header.Get("Content-Type"), "multipart/form-data") {
		writeError(w, http.StatusBadRequest, "invalid_request", "Content-Type harus multipart/form-data")
		return
	}
	request.Body = http.MaxBytesReader(w, request.Body, maxProfileRequestSize)
	if err := request.ParseMultipartForm(1 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "form multipart tidak valid atau ukuran request terlalu besar")
		return
	}
	defer func() {
		if request.MultipartForm != nil {
			_ = request.MultipartForm.RemoveAll()
		}
	}()

	ktp, err := parseOptionalProfileImage(request.MultipartForm, "ktp_image")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_image", err.Error())
		return
	}
	selfie, err := parseOptionalProfileImage(request.MultipartForm, "selfie_image")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_image", err.Error())
		return
	}
	payslip, err := parseOptionalProfileImage(request.MultipartForm, "payslip_image")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_image", err.Error())
		return
	}

	if ktp == nil && selfie == nil && payslip == nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "Minimal satu gambar (ktp_image, selfie_image, atau payslip_image) harus disertakan")
		return
	}

	userID := authenticatedUserID(request)
	user, err := server.store.ByID(request.Context(), userID)
	if errors.Is(err, users.ErrNotFound) || (err == nil && !user.IsActive) {
		writeError(w, http.StatusUnauthorized, "invalid_token", "Token tidak berlaku")
		return
	}
	if err != nil {
		log.Printf("load user %d for customer profile image update: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Permintaan tidak dapat diproses")
		return
	}

	input := customerprofile.UpdateImagesInput{
		KTP:     ktp,
		Selfie:  selfie,
		Payslip: payslip,
	}

	profile, err := server.customerProfiles.UpdateImages(request.Context(), userID, user.Username, input)
	if errors.Is(err, customerprofile.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, "invalid_request", "Minimal satu gambar harus disertakan")
		return
	}
	if errors.Is(err, customerprofile.ErrInvalidImage) {
		writeError(w, http.StatusBadRequest, "invalid_image", "Gambar wajib berupa format JPEG atau PNG dengan ukuran maksimal 8 MiB per gambar")
		return
	}
	if errors.Is(err, customers.ErrNotFound) {
		writeError(w, http.StatusNotFound, "profile_not_found", "Profil customer belum diisi")
		return
	}
	if errors.Is(err, customerprofile.ErrImageUploadFailed) {
		log.Printf("upload updated image for user %d: %v", userID, err)
		writeError(w, http.StatusBadGateway, "image_upload_failed", "Layanan penyimpanan gambar gagal menerima upload")
		return
	}
	if err != nil {
		log.Printf("update customer profile images for user %d: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Gambar profil customer tidak dapat diperbarui")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"data": profile})
}

func parseOptionalProfileImage(form *multipart.Form, field string) (*customerprofile.ImageUpload, error) {
	if form == nil || len(form.File[field]) == 0 {
		return nil, nil
	}
	if len(form.File[field]) > 1 {
		return nil, fmt.Errorf("%s hanya boleh berisi satu file gambar", field)
	}
	img, err := readProfileImage(form, field)
	if err != nil {
		return nil, err
	}
	return &img, nil
}

func parseCustomerProfileForm(w http.ResponseWriter, request *http.Request) (customerprofile.CreateInput, customerprofile.Documents, error) {
	if !strings.HasPrefix(request.Header.Get("Content-Type"), "multipart/form-data") {
		return customerprofile.CreateInput{}, customerprofile.Documents{}, fmt.Errorf("Content-Type harus multipart/form-data")
	}
	request.Body = http.MaxBytesReader(w, request.Body, maxProfileRequestSize)
	if err := request.ParseMultipartForm(1 << 20); err != nil {
		return customerprofile.CreateInput{}, customerprofile.Documents{}, fmt.Errorf("form multipart tidak valid atau ukuran request terlalu besar")
	}

	input := customerprofile.CreateInput{
		NIK:               request.FormValue("nik"),
		Address:           optionalFormValue(request, "address"),
		DateOfBirth:       optionalFormValue(request, "date_of_birth"),
		Phone:             optionalFormValue(request, "phone"),
		CurrentAddress:    optionalFormValue(request, "current_address"),
		MotherMaidenName:  optionalFormValue(request, "mother_maiden_name"),
		Occupation:        optionalFormValue(request, "occupation"),
		PlaceOfBirth:      optionalFormValue(request, "place_of_birth"),
		AccountNumber:     optionalFormValue(request, "account_number"),
		AccountHolderName: optionalFormValue(request, "account_holder_name"),
	}
	if value := request.FormValue("monthly_income"); value != "" {
		income, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return customerprofile.CreateInput{}, customerprofile.Documents{}, fmt.Errorf("monthly_income harus berupa angka")
		}
		input.MonthlyIncome = &income
	}

	ktp, err := readProfileImage(request.MultipartForm, "ktp_image")
	if err != nil {
		return customerprofile.CreateInput{}, customerprofile.Documents{}, err
	}
	selfie, err := readProfileImage(request.MultipartForm, "selfie_image")
	if err != nil {
		return customerprofile.CreateInput{}, customerprofile.Documents{}, err
	}
	payslip, err := readProfileImage(request.MultipartForm, "payslip_image")
	if err != nil {
		return customerprofile.CreateInput{}, customerprofile.Documents{}, err
	}
	return input, customerprofile.Documents{KTP: ktp, Selfie: selfie, Payslip: payslip}, nil
}

func optionalFormValue(request *http.Request, key string) *string {
	_, exists := request.Form[key]
	if !exists {
		return nil
	}
	trimmed := strings.TrimSpace(request.FormValue(key))
	return &trimmed
}

func readProfileImage(form *multipart.Form, field string) (customerprofile.ImageUpload, error) {
	if form == nil || len(form.File[field]) != 1 {
		return customerprofile.ImageUpload{}, fmt.Errorf("%s wajib diisi dengan satu file gambar", field)
	}
	header := form.File[field][0]
	if header.Size <= 0 || header.Size > maxProfileImageSize {
		return customerprofile.ImageUpload{}, fmt.Errorf("%s harus berukuran maksimal 8 MiB", field)
	}
	file, err := header.Open()
	if err != nil {
		return customerprofile.ImageUpload{}, fmt.Errorf("file %s tidak dapat dibaca", field)
	}
	data, readErr := io.ReadAll(io.LimitReader(file, maxProfileImageSize+1))
	closeErr := file.Close()
	if readErr != nil || closeErr != nil || len(data) > maxProfileImageSize {
		return customerprofile.ImageUpload{}, fmt.Errorf("file %s tidak dapat dibaca atau terlalu besar", field)
	}
	contentType := http.DetectContentType(data)
	if contentType != "image/jpeg" && contentType != "image/png" {
		return customerprofile.ImageUpload{}, fmt.Errorf("%s harus berupa gambar JPEG atau PNG", field)
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png") ||
		config.Width <= 0 || config.Height <= 0 ||
		config.Width > 10000 || config.Height > 10000 ||
		int64(config.Width)*int64(config.Height) > 40000000 {
		return customerprofile.ImageUpload{}, fmt.Errorf("%s bukan gambar JPEG/PNG yang valid atau dimensinya terlalu besar", field)
	}
	return customerprofile.ImageUpload{
		Filename:    header.Filename,
		ContentType: contentType,
		Data:        data,
	}, nil
}

func (server *Server) createEmergencyContact(w http.ResponseWriter, request *http.Request) {
	var input customerprofile.CreateEmergencyContactInput
	if err := decodeJSON(w, request, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "Body harus berupa JSON kontak darurat yang valid")
		return
	}
	if strings.TrimSpace(input.ContactName) == "" || strings.TrimSpace(input.ContactPhone) == "" || strings.TrimSpace(input.Relationship) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "contact_name, contact_phone, dan relationship wajib diisi")
		return
	}

	userID := authenticatedUserID(request)
	user, err := server.store.ByID(request.Context(), userID)
	if errors.Is(err, users.ErrNotFound) || (err == nil && !user.IsActive) {
		writeError(w, http.StatusUnauthorized, "invalid_token", "Token tidak berlaku")
		return
	}
	if err != nil {
		log.Printf("load user %d for emergency contact: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Permintaan tidak dapat diproses")
		return
	}

	contact, err := server.customerProfiles.CreateEmergencyContact(request.Context(), userID, input)
	if errors.Is(err, customers.ErrNotFound) {
		writeError(w, http.StatusNotFound, "profile_not_found", "Profil customer belum diisi. Silakan isi profil customer terlebih dahulu.")
		return
	}
	if errors.Is(err, customerprofile.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, "invalid_request", "contact_name, contact_phone, dan relationship wajib diisi")
		return
	}
	if err != nil {
		log.Printf("create emergency contact for user %d: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Kontak darurat tidak dapat disimpan")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"data": contact})
}

func (server *Server) getEmergencyContacts(w http.ResponseWriter, request *http.Request) {
	userID := authenticatedUserID(request)
	user, err := server.store.ByID(request.Context(), userID)
	if errors.Is(err, users.ErrNotFound) || (err == nil && !user.IsActive) {
		writeError(w, http.StatusUnauthorized, "invalid_token", "Token tidak berlaku")
		return
	}
	if err != nil {
		log.Printf("load user %d for emergency contacts: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Permintaan tidak dapat diproses")
		return
	}

	contacts, err := server.customerProfiles.EmergencyContactsByUserID(request.Context(), userID)
	if errors.Is(err, customers.ErrNotFound) {
		writeError(w, http.StatusNotFound, "profile_not_found", "Profil customer belum diisi")
		return
	}
	if err != nil {
		log.Printf("get emergency contacts for user %d: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Kontak darurat tidak dapat dibaca")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"data": contacts})
}
