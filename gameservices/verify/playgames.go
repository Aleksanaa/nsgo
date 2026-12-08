package verify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	defaultGoogleTokenURL  = "https://oauth2.googleapis.com/token"
	defaultGooglePlayerURL = "https://games.googleapis.com/games/v1/players/me"
	maxAPIResponseBytes    = 64 << 10
)

// PlayGamesPlayer is the verified Google Play Games player identity returned
// by Google's games/v1/players/me endpoint.
type PlayGamesPlayer struct {
	ID          string
	DisplayName string
}

// PlayGamesVerifier exchanges a Play Games Services server authorization code
// (from gameservices.IdentityProof on Android) for an OAuth access token and
// fetches the authenticated player from Google's games/v1/players/me API.
type PlayGamesVerifier struct {
	// ClientID is the OAuth 2.0 web application client ID (the same value as
	// android.play_games.server_client_id in nsgo.yaml).
	ClientID string
	// ClientSecret is the OAuth 2.0 web application client secret kept on the
	// server.
	ClientSecret string
	// RedirectURI is optional and usually empty for Play Games Services server
	// authorization codes.
	RedirectURI string
	// TokenURL overrides Google's OAuth token endpoint when non-empty.
	TokenURL string
	// PlayerURL overrides Google's games/v1/players/me endpoint when non-empty.
	PlayerURL string
	// HTTPClient performs the token exchange and player lookup. Zero uses a
	// client with a 10-second timeout.
	HTTPClient *http.Client
}

// Verify exchanges serverAuthCode for an OAuth access token and queries
// games/v1/players/me to return the verified Play Games player ID and display
// name.
func (v *PlayGamesVerifier) Verify(ctx context.Context, serverAuthCode string) (PlayGamesPlayer, error) {
	if strings.TrimSpace(serverAuthCode) == "" {
		return PlayGamesPlayer{}, fmt.Errorf("%w: server auth code is required", ErrInvalidProof)
	}
	if v == nil || v.ClientID == "" || v.ClientSecret == "" {
		return PlayGamesPlayer{}, errors.New("verify: Play Games client ID and client secret are required")
	}
	client := v.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: defaultTimeout}
	}
	tokenURL := v.TokenURL
	if tokenURL == "" {
		tokenURL = defaultGoogleTokenURL
	}
	playerURL := v.PlayerURL
	if playerURL == "" {
		playerURL = defaultGooglePlayerURL
	}

	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {serverAuthCode},
		"client_id":     {v.ClientID},
		"client_secret": {v.ClientSecret},
	}
	if v.RedirectURI != "" {
		form.Set("redirect_uri", v.RedirectURI)
	}
	tokenReq, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return PlayGamesPlayer{}, fmt.Errorf("verify: build token request: %w", err)
	}
	tokenReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	tokenResp, err := client.Do(tokenReq)
	if err != nil {
		return PlayGamesPlayer{}, fmt.Errorf("verify: exchange server auth code: %w", err)
	}
	defer tokenResp.Body.Close()
	tokenBody, err := io.ReadAll(io.LimitReader(tokenResp.Body, maxAPIResponseBytes))
	if err != nil {
		return PlayGamesPlayer{}, fmt.Errorf("verify: read token response: %w", err)
	}
	if tokenResp.StatusCode != http.StatusOK {
		return PlayGamesPlayer{}, fmt.Errorf("verify: token exchange HTTP %d: %s", tokenResp.StatusCode, strings.TrimSpace(string(tokenBody)))
	}
	var tokenData struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(tokenBody, &tokenData); err != nil {
		return PlayGamesPlayer{}, fmt.Errorf("verify: decode token response: %w", err)
	}
	if tokenData.AccessToken == "" {
		return PlayGamesPlayer{}, fmt.Errorf("%w: token response missing access_token", ErrInvalidProof)
	}

	playerReq, err := http.NewRequestWithContext(ctx, http.MethodGet, playerURL, nil)
	if err != nil {
		return PlayGamesPlayer{}, fmt.Errorf("verify: build player request: %w", err)
	}
	playerReq.Header.Set("Authorization", "Bearer "+tokenData.AccessToken)
	playerResp, err := client.Do(playerReq)
	if err != nil {
		return PlayGamesPlayer{}, fmt.Errorf("verify: fetch Play Games player: %w", err)
	}
	defer playerResp.Body.Close()
	playerBody, err := io.ReadAll(io.LimitReader(playerResp.Body, maxAPIResponseBytes))
	if err != nil {
		return PlayGamesPlayer{}, fmt.Errorf("verify: read player response: %w", err)
	}
	if playerResp.StatusCode != http.StatusOK {
		return PlayGamesPlayer{}, fmt.Errorf("verify: players/me HTTP %d: %s", playerResp.StatusCode, strings.TrimSpace(string(playerBody)))
	}
	var playerData struct {
		PlayerID    string `json:"playerId"`
		DisplayName string `json:"displayName"`
	}
	if err := json.Unmarshal(playerBody, &playerData); err != nil {
		return PlayGamesPlayer{}, fmt.Errorf("verify: decode player response: %w", err)
	}
	if playerData.PlayerID == "" {
		return PlayGamesPlayer{}, fmt.Errorf("%w: players/me response missing playerId", ErrInvalidProof)
	}
	return PlayGamesPlayer{
		ID:          playerData.PlayerID,
		DisplayName: playerData.DisplayName,
	}, nil
}
