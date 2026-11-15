package googleoauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

// GoogleUser berisi data profil yang dikembalikan Google setelah login berhasil.
type GoogleUser struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

// Client mengelola alur OAuth2 dengan Google.
type Client struct {
	config     *oauth2.Config
	httpClient *http.Client
}

// NewClient membuat Client baru dengan credential Google OAuth.
func NewClient(clientID, clientSecret, redirectURL string) *Client {
	return &Client{
		config: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Scopes: []string{
				"https://www.googleapis.com/auth/userinfo.email",
				"https://www.googleapis.com/auth/userinfo.profile",
			},
			Endpoint: google.Endpoint,
		},
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

// AuthURL menghasilkan URL halaman login Google.
// Parameter state digunakan untuk mencegah serangan CSRF.
func (c *Client) AuthURL(state string) string {
	return c.config.AuthCodeURL(state, oauth2.AccessTypeOffline)
}

// Exchange menukar authorization code dari Google menjadi data profil user.
func (c *Client) Exchange(ctx context.Context, code string) (GoogleUser, error) {
	// Tukar code dengan token OAuth2.
	token, err := c.config.Exchange(ctx, code)
	if err != nil {
		return GoogleUser{}, fmt.Errorf("gagal menukar code dengan token Google: %w", err)
	}

	// Gunakan token untuk mengambil data profil user dari Google.
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.googleapis.com/oauth2/v2/userinfo", nil)
	if err != nil {
		return GoogleUser{}, fmt.Errorf("gagal membuat request profil Google: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+token.AccessToken)

	response, err := c.httpClient.Do(request)
	if err != nil {
		return GoogleUser{}, fmt.Errorf("gagal menghubungi API Google: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return GoogleUser{}, fmt.Errorf("Google API mengembalikan status %d", response.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return GoogleUser{}, fmt.Errorf("gagal membaca response Google: %w", err)
	}

	var user GoogleUser
	if err := json.Unmarshal(body, &user); err != nil {
		return GoogleUser{}, fmt.Errorf("gagal memproses data profil Google: %w", err)
	}

	if user.Email == "" || !user.VerifiedEmail {
		return GoogleUser{}, errors.New("email Google tidak valid atau belum diverifikasi")
	}

	user.Email = strings.ToLower(strings.TrimSpace(user.Email))
	return user, nil
}
