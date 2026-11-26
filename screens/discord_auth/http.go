package discord_auth

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
)

var nonAlphanumeric = regexp.MustCompile(`[^a-zA-Z0-9_]`)

type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
}

// PendingSession holds identity between signup and the tribe/region activation step.
type PendingSession struct {
	WorldID  string `json:"world_id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password,omitempty"` // only set for username/password signups
}

type discordUser struct {
	ID         string `json:"id"`
	Username   string `json:"username"`
	GlobalName string `json:"global_name"`
	Email      string `json:"email"`
	Verified   bool   `json:"verified"`
}

func MakeHttpHandler(r *mux.Router, cfg Config, queryBus *cqrs.QueryBus, commandBus *cqrs.CommandBus) http.Handler {
	//findAccountByEmail := cqrs.NewQueryGateway[accounts_by_email.FindAccountByEmailQuery, *accounts_by_email.FindAccountByEmailReadModel](queryBus)
	// GET /auth/discord — redirect to Discord OAuth (state encodes worldId only)
	r.Methods("GET").Path("/auth/discord").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		worldId := r.URL.Query().Get("worldId")
		if worldId == "" {
			http.Error(w, "missing worldId", http.StatusBadRequest)
			return
		}

		state := base64.URLEncoding.EncodeToString([]byte(worldId))

		params := url.Values{
			"client_id":     {cfg.ClientID},
			"redirect_uri":  {cfg.RedirectURI},
			"response_type": {"code"},
			"scope":         {"identify email"},
			"state":         {state},
		}
		http.Redirect(w, r, "https://discord.com/oauth2/authorize?"+params.Encode(), http.StatusFound)
	})

	// GET /auth/discord/callback — exchange code, store session, redirect to tribe selection
	r.Methods("GET").Path("/auth/discord/callback").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		rawState := r.URL.Query().Get("state")
		if code == "" || rawState == "" {
			http.Error(w, "invalid OAuth callback", http.StatusBadRequest)
			return
		}

		worldIdBytes, err := base64.URLEncoding.DecodeString(rawState)
		if err != nil {
			http.Error(w, "invalid state", http.StatusBadRequest)
			return
		}
		worldId := string(worldIdBytes)

		token, err := exchangeCode(cfg, code)
		if err != nil {
			http.Error(w, "failed to exchange code: "+err.Error(), http.StatusInternalServerError)
			return
		}

		user, err := fetchDiscordUser(token)
		if err != nil {
			http.Error(w, "failed to fetch user info: "+err.Error(), http.StatusInternalServerError)
			return
		}

		//worldUUID, err := uuid.Parse(worldId)
		if err != nil {
			http.Error(w, "invalid world", http.StatusBadRequest)
			return
		}

		//// If an account with this email already exists on this world, Discord
		//// OAuth has just re-verified ownership of that email — log the player
		//// in directly instead of running them through signup again.
		//if found, ferr := findAccountByEmail(r.Context(), accounts_by_email.FindAccountByEmailQuery{
		//	WorldID: worldUUID,
		//	Email:   user.Email,
		//}); ferr == nil && found.Found && found.Verified {
		//	sessionID := uuid.New()
		//	_, aerr := commandBus.Dispatch(r.Context(), trusted_login.TrustedCommand{
		//		WorldID:   worldUUID,
		//		Username:  found.Username,
		//		SessionID: sessionID,
		//	})
		//	if aerr == nil {
		//		http.SetCookie(w, &http.Cookie{
		//			Name:     session.CookieName(worldId),
		//			Value:    sessionID.String(),
		//			Path:     "/",
		//			HttpOnly: true,
		//			SameSite: http.SameSiteLaxMode,
		//		})
		//		http.Redirect(w, r, "/"+worldId+"/dorf1?loggedin=1", http.StatusFound)
		//		return
		//	}
		//}

		// No existing account for this email — proceed with signup.
		username := sanitizeUsername(user.GlobalName)
		if username == "" {
			username = sanitizeUsername(user.Username)
		}
		if username == "" {
			username = "player_" + user.ID[:8]
		}

		session := PendingSession{
			WorldID:  worldId,
			Username: username,
			Email:    user.Email,
		}
		sessionBytes, _ := json.Marshal(session)

		http.SetCookie(w, &http.Cookie{
			Name:     "discord_pending",
			Value:    base64.URLEncoding.EncodeToString(sessionBytes),
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   600, // 10 minutes to complete registration
		})

		http.Redirect(w, r, fmt.Sprintf("/welcome/%s", worldId), http.StatusFound)
	})

	return r
}

func exchangeCode(cfg Config, code string) (string, error) {
	resp, err := http.PostForm("https://discord.com/api/oauth2/token", url.Values{
		"client_id":     {cfg.ClientID},
		"client_secret": {cfg.ClientSecret},
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {cfg.RedirectURI},
	})
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}
	if result.Error != "" {
		return "", fmt.Errorf("discord: %s", result.Error)
	}
	return result.AccessToken, nil
}

func fetchDiscordUser(token string) (*discordUser, error) {
	req, _ := http.NewRequest("GET", "https://discord.com/api/users/@me", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var user discordUser
	if err := json.Unmarshal(body, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func sanitizeUsername(name string) string {
	name = strings.ReplaceAll(name, " ", "_")
	name = nonAlphanumeric.ReplaceAllString(name, "")
	if len(name) > 20 {
		name = name[:20]
	}
	if len(name) < 3 {
		return ""
	}
	return name
}
