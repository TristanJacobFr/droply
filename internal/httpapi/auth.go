package httpapi

import (
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
	"github.com/gin-gonic/gin"
)

func (h *Handler) setCookie(c *gin.Context, name, value string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(name, value, maxAge, "/", "", h.secureCookies, true)
}

func (h *Handler) validReturnTo(raw string) bool {
	if raw == "" {
		return false
	}
	u, err := url.Parse(raw)
	return err == nil && u.User == nil && u.Opaque == "" && u.Scheme == "" && u.Host == "" &&
		(u.Path == "/" || u.Path == "/index.html" || u.Path == "/file.html" || u.Path == "/my-files.html")
}

func (h *Handler) login(c *gin.Context) {
	provider, ok := h.providers[c.Param("provider")]
	if !ok {
		c.Status(http.StatusNotFound)
		return
	}
	returnTo := c.Query("return_to")
	if returnTo != "" && !h.validReturnTo(returnTo) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid return URL"})
		return
	}
	state, err := identity.NewToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to start login"})
		return
	}
	h.setCookie(c, "oauth_state", state, 300)
	if returnTo != "" {
		h.setCookie(c, "oauth_return", base64.RawURLEncoding.EncodeToString([]byte(returnTo)), 300)
	} else {
		h.setCookie(c, "oauth_return", "", -1)
	}
	c.Redirect(http.StatusFound, provider.AuthCodeURL(state))
}

func (h *Handler) authError(c *gin.Context, returnTo string, status int, message string) {
	if returnTo == "" {
		c.JSON(status, gin.H{"error": message})
		return
	}
	u, _ := url.Parse(returnTo)
	query := u.Query()
	query.Set("auth", "error")
	u.RawQuery = query.Encode()
	c.Redirect(http.StatusFound, u.String())
}

func (h *Handler) callback(c *gin.Context) {
	provider, ok := h.providers[c.Param("provider")]
	if !ok {
		c.Status(http.StatusNotFound)
		return
	}
	state, err := c.Cookie("oauth_state")
	if err != nil || state == "" || subtle.ConstantTimeCompare([]byte(state), []byte(c.Query("state"))) != 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid OAuth state"})
		return
	}
	h.setCookie(c, "oauth_state", "", -1)
	encodedReturnTo, _ := c.Cookie("oauth_return")
	h.setCookie(c, "oauth_return", "", -1)
	decodedReturnTo, _ := base64.RawURLEncoding.DecodeString(encodedReturnTo)
	returnTo := string(decodedReturnTo)
	if !h.validReturnTo(returnTo) {
		returnTo = ""
	}
	providerName := strings.ToUpper(provider.Name()[:1]) + provider.Name()[1:]
	if c.Query("error") != "" {
		h.authError(c, returnTo, http.StatusBadRequest, providerName+" login was denied")
		return
	}
	code := c.Query("code")
	if code == "" {
		h.authError(c, returnTo, http.StatusBadRequest, "Missing OAuth code")
		return
	}
	account, session, err := h.accounts.SignIn(c.Request.Context(), provider, code)
	if err != nil {
		switch {
		case errors.Is(err, identity.ErrExchange):
			h.authError(c, returnTo, http.StatusBadGateway, "Unable to exchange "+providerName+" code")
		case errors.Is(err, identity.ErrFetchProfile):
			h.authError(c, returnTo, http.StatusBadGateway, "Unable to fetch "+providerName+" profile")
		case errors.Is(err, identity.ErrInvalidProfile):
			h.authError(c, returnTo, http.StatusBadGateway, "Invalid "+providerName+" profile")
		case errors.Is(err, identity.ErrSaveAccount):
			h.authError(c, returnTo, http.StatusInternalServerError, "Unable to save account")
		default:
			h.authError(c, returnTo, http.StatusInternalServerError, "Unable to create session")
		}
		return
	}
	h.setCookie(c, "session", session, int(identity.SessionDuration.Seconds()))
	if returnTo != "" {
		c.Redirect(http.StatusFound, returnTo)
		return
	}
	c.JSON(http.StatusOK, account)
}

func (h *Handler) me(c *gin.Context) {
	session, err := c.Cookie("session")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}
	account, err := h.accounts.AccountBySession(c.Request.Context(), session)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}
	c.JSON(http.StatusOK, account)
}

func (h *Handler) logout(c *gin.Context) {
	if session, err := c.Cookie("session"); err == nil {
		if err := h.accounts.Logout(c.Request.Context(), session); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to end session"})
			return
		}
	}
	h.setCookie(c, "session", "", -1)
	c.Status(http.StatusNoContent)
}
