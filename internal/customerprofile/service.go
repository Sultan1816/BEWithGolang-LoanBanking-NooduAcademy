package customerprofile

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"

	"noodu-login-service/internal/customers"
)

var (
	ErrInvalidInput  = errors.New("data profil tidak valid")
	ErrProfileExists = errors.New("profil customer sudah terdaftar")
)

type Repository interface {
	ProfileExistsByUserID(context.Context, int64) (bool, error)
	CreateProfile(context.Context, customers.Profile) (customers.Profile, error)
	ProfileByUserID(context.Context, int64) (customers.Profile, error)
	UpdateProfileByUserID(context.Context, customers.Profile) (customers.Profile, error)
	DeleteProfile(context.Context, int64) error
	CreateEmergencyContact(ctx context.Context, customerID int64, name, phone, relationship string) (customers.EmergencyContact, error)
	EmergencyContactsByCustomerID(ctx context.Context, customerID int64) ([]customers.EmergencyContact, error)
}

type CreateInput struct {
	NIK               string   `json:"nik"`
	Address           *string  `json:"address"`
	DateOfBirth       *string  `json:"date_of_birth"`
	MonthlyIncome     *float64 `json:"monthly_income"`
	Phone             *string  `json:"phone"`
	CurrentAddress    *string  `json:"current_address"`
	MotherMaidenName  *string  `json:"mother_maiden_name"`
	Occupation        *string  `json:"occupation"`
	PlaceOfBirth      *string  `json:"place_of_birth"`
	AccountNumber     *string  `json:"account_number"`
	AccountHolderName *string  `json:"account_holder_name"`
}

type UpdateInput struct {
	NIK               *string  `json:"nik"`
	Address           *string  `json:"address"`
	DateOfBirth       *string  `json:"date_of_birth"`
	MonthlyIncome     *float64 `json:"monthly_income"`
	Phone             *string  `json:"phone"`
	CurrentAddress    *string  `json:"current_address"`
	MotherMaidenName  *string  `json:"mother_maiden_name"`
	Occupation        *string  `json:"occupation"`
	PlaceOfBirth      *string  `json:"place_of_birth"`
	AccountNumber     *string  `json:"account_number"`
	AccountHolderName *string  `json:"account_holder_name"`
}

type UpdateImagesInput struct {
	KTP     *ImageUpload
	Selfie  *ImageUpload
	Payslip *ImageUpload
}

type CreateEmergencyContactInput struct {
	ContactName  string `json:"contact_name"`
	ContactPhone string `json:"contact_phone"`
	Relationship string `json:"relationship"`
}

type Service struct {
	repository Repository
	uploader   ImageUploader
}

func NewService(repository Repository, uploader ImageUploader) *Service {
	return &Service{repository: repository, uploader: uploader}
}

func (service *Service) Create(ctx context.Context, userID int64, input CreateInput, documents Documents) (customers.Profile, error) {
	nik := strings.TrimSpace(input.NIK)
	if userID <= 0 || len(nik) != 16 || !allDigits(nik) {
		return customers.Profile{}, ErrInvalidInput
	}
	if input.MonthlyIncome != nil && (*input.MonthlyIncome < 0 || math.IsNaN(*input.MonthlyIncome) || math.IsInf(*input.MonthlyIncome, 0)) {
		return customers.Profile{}, ErrInvalidInput
	}

	var dateOfBirth *time.Time
	if input.DateOfBirth != nil {
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*input.DateOfBirth))
		if err != nil || parsed.After(time.Now()) {
			return customers.Profile{}, ErrInvalidInput
		}
		dateOfBirth = &parsed
	}

	exists, err := service.repository.ProfileExistsByUserID(ctx, userID)
	if err != nil {
		return customers.Profile{}, fmt.Errorf("check customer profile: %w", err)
	}
	if exists {
		return customers.Profile{}, ErrProfileExists
	}
	if service.uploader == nil {
		return customers.Profile{}, errors.New("customer profile image uploader is not configured")
	}

	profile := customers.Profile{
		UserID:            userID,
		NIK:               nik,
		Address:           cleanOptional(input.Address),
		DateOfBirth:       dateOfBirth,
		MonthlyIncome:     input.MonthlyIncome,
		Phone:             cleanOptional(input.Phone),
		CurrentAddress:    cleanOptional(input.CurrentAddress),
		MotherMaidenName:  cleanOptional(input.MotherMaidenName),
		Occupation:        cleanOptional(input.Occupation),
		PlaceOfBirth:      cleanOptional(input.PlaceOfBirth),
		AccountNumber:     cleanOptional(input.AccountNumber),
		AccountHolderName: cleanOptional(input.AccountHolderName),
	}
	profile, err = service.uploadDocuments(ctx, profile, documents)
	if err != nil {
		return customers.Profile{}, err
	}
	created, err := service.repository.CreateProfile(ctx, profile)
	if err != nil {
		return customers.Profile{}, fmt.Errorf("create customer profile: %w", err)
	}
	return created, nil
}

func (service *Service) ByUserID(ctx context.Context, userID int64) (customers.Profile, error) {
	profile, err := service.repository.ProfileByUserID(ctx, userID)
	if err != nil {
		return customers.Profile{}, fmt.Errorf("get customer profile: %w", err)
	}
	return profile, nil
}

func (service *Service) Update(ctx context.Context, userID int64, input UpdateInput) (customers.Profile, error) {
	if userID <= 0 ||
		(input.NIK == nil && input.Address == nil && input.DateOfBirth == nil &&
			input.MonthlyIncome == nil && input.Phone == nil && input.CurrentAddress == nil &&
			input.MotherMaidenName == nil && input.Occupation == nil && input.PlaceOfBirth == nil &&
			input.AccountNumber == nil && input.AccountHolderName == nil) {
		return customers.Profile{}, ErrInvalidInput
	}
	if input.NIK != nil {
		nik := strings.TrimSpace(*input.NIK)
		if len(nik) != 16 || !allDigits(nik) {
			return customers.Profile{}, ErrInvalidInput
		}
		input.NIK = &nik
	}
	if input.MonthlyIncome != nil && (*input.MonthlyIncome < 0 || math.IsNaN(*input.MonthlyIncome) || math.IsInf(*input.MonthlyIncome, 0)) {
		return customers.Profile{}, ErrInvalidInput
	}

	var dateOfBirth *time.Time
	if input.DateOfBirth != nil && strings.TrimSpace(*input.DateOfBirth) != "" {
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*input.DateOfBirth))
		if err != nil || parsed.After(time.Now()) {
			return customers.Profile{}, ErrInvalidInput
		}
		dateOfBirth = &parsed
	}

	profile, err := service.repository.ProfileByUserID(ctx, userID)
	if err != nil {
		return customers.Profile{}, fmt.Errorf("get customer profile for update: %w", err)
	}
	if input.NIK != nil {
		profile.NIK = *input.NIK
	}
	if input.Address != nil {
		profile.Address = cleanOptional(input.Address)
	}
	if input.DateOfBirth != nil {
		profile.DateOfBirth = dateOfBirth
	}
	if input.MonthlyIncome != nil {
		profile.MonthlyIncome = input.MonthlyIncome
	}
	if input.Phone != nil {
		profile.Phone = cleanOptional(input.Phone)
	}
	if input.CurrentAddress != nil {
		profile.CurrentAddress = cleanOptional(input.CurrentAddress)
	}
	if input.MotherMaidenName != nil {
		profile.MotherMaidenName = cleanOptional(input.MotherMaidenName)
	}
	if input.Occupation != nil {
		profile.Occupation = cleanOptional(input.Occupation)
	}
	if input.PlaceOfBirth != nil {
		profile.PlaceOfBirth = cleanOptional(input.PlaceOfBirth)
	}
	if input.AccountNumber != nil {
		profile.AccountNumber = cleanOptional(input.AccountNumber)
	}
	if input.AccountHolderName != nil {
		profile.AccountHolderName = cleanOptional(input.AccountHolderName)
	}

	updated, err := service.repository.UpdateProfileByUserID(ctx, profile)
	if err != nil {
		return customers.Profile{}, fmt.Errorf("update customer profile: %w", err)
	}
	return updated, nil
}

func (service *Service) UpdateImages(ctx context.Context, userID int64, username string, images UpdateImagesInput) (customers.Profile, error) {
	if userID <= 0 {
		return customers.Profile{}, ErrInvalidInput
	}
	if images.KTP == nil && images.Selfie == nil && images.Payslip == nil {
		return customers.Profile{}, ErrInvalidInput
	}
	if service.uploader == nil {
		return customers.Profile{}, errors.New("customer profile image uploader is not configured")
	}

	profile, err := service.repository.ProfileByUserID(ctx, userID)
	if err != nil {
		return customers.Profile{}, fmt.Errorf("get customer profile for image update: %w", err)
	}

	if images.KTP != nil {
		if len(images.KTP.Data) == 0 || !validImageContentType(images.KTP.ContentType) {
			return customers.Profile{}, ErrInvalidImage
		}
		images.KTP.Filename = username + "_ktp"
		uploaded, err := service.uploader.Upload(ctx, *images.KTP)
		if err != nil {
			return customers.Profile{}, fmt.Errorf("%w: %w", ErrImageUploadFailed, err)
		}
		profile.KTPImageID = stringPointer(uploaded.ID)
		profile.KTPImageURL = stringPointer(uploaded.URL)
	}

	if images.Selfie != nil {
		if len(images.Selfie.Data) == 0 || !validImageContentType(images.Selfie.ContentType) {
			return customers.Profile{}, ErrInvalidImage
		}
		images.Selfie.Filename = username + "_selfie"
		uploaded, err := service.uploader.Upload(ctx, *images.Selfie)
		if err != nil {
			return customers.Profile{}, fmt.Errorf("%w: %w", ErrImageUploadFailed, err)
		}
		profile.SelfieImageID = stringPointer(uploaded.ID)
		profile.SelfieImageURL = stringPointer(uploaded.URL)
	}

	if images.Payslip != nil {
		if len(images.Payslip.Data) == 0 || !validImageContentType(images.Payslip.ContentType) {
			return customers.Profile{}, ErrInvalidImage
		}
		images.Payslip.Filename = username + "_payslip"
		uploaded, err := service.uploader.Upload(ctx, *images.Payslip)
		if err != nil {
			return customers.Profile{}, fmt.Errorf("%w: %w", ErrImageUploadFailed, err)
		}
		profile.PayslipImageID = stringPointer(uploaded.ID)
		profile.PayslipImageURL = stringPointer(uploaded.URL)
	}

	updated, err := service.repository.UpdateProfileByUserID(ctx, profile)
	if err != nil {
		return customers.Profile{}, fmt.Errorf("update customer profile images: %w", err)
	}
	return updated, nil
}

func (service *Service) Delete(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return ErrInvalidInput
	}
	if err := service.repository.DeleteProfile(ctx, userID); err != nil {
		return fmt.Errorf("delete customer profile: %w", err)
	}
	return nil
}

func (service *Service) CreateEmergencyContact(ctx context.Context, userID int64, input CreateEmergencyContactInput) (customers.EmergencyContact, error) {
	if userID <= 0 {
		return customers.EmergencyContact{}, ErrInvalidInput
	}
	name := strings.TrimSpace(input.ContactName)
	phone := strings.TrimSpace(input.ContactPhone)
	rel := strings.TrimSpace(input.Relationship)
	if name == "" || phone == "" || rel == "" {
		return customers.EmergencyContact{}, ErrInvalidInput
	}

	profile, err := service.repository.ProfileByUserID(ctx, userID)
	if err != nil {
		return customers.EmergencyContact{}, err
	}

	return service.repository.CreateEmergencyContact(ctx, profile.ID, name, phone, rel)
}

func (service *Service) EmergencyContactsByUserID(ctx context.Context, userID int64) ([]customers.EmergencyContact, error) {
	if userID <= 0 {
		return nil, ErrInvalidInput
	}

	profile, err := service.repository.ProfileByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return service.repository.EmergencyContactsByCustomerID(ctx, profile.ID)
}

func cleanOptional(value *string) *string {
	if value == nil {
		return nil
	}
	cleaned := strings.TrimSpace(*value)
	if cleaned == "" {
		return nil
	}
	return &cleaned
}

func allDigits(value string) bool {
	for _, character := range value {
		if !unicode.IsDigit(character) || character > unicode.MaxASCII {
			return false
		}
	}
	return true
}
