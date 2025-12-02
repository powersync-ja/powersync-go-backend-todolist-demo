package handlers

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"powersync-go-backend-todolist-demo/internal/config"
	"powersync-go-backend-todolist-demo/internal/utils"

	"github.com/gin-gonic/gin"
	"gopkg.in/square/go-jose.v2"
	"gopkg.in/square/go-jose.v2/jwt"
)

// AuthHandler handles all authentication-related API requests.
type AuthHandler struct {
	config      *config.Config
	privateKey  *jose.JSONWebKey
	publicKey   *jose.JSONWebKey
	keysMutex   sync.Mutex
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(cfg *config.Config) *AuthHandler {
	return &AuthHandler{config: cfg}
}

// ensureKeys loads or generates the JWT signing keys.
func (h *AuthHandler) ensureKeys() error {
	h.keysMutex.Lock()
	defer h.keysMutex.Unlock()

	if h.privateKey != nil {
		return nil
	}

	var privateKeyJWK, publicKeyJWK string
	var err error

	if h.config.PowerSync.PrivateKey == "" {
		privateKey, err := utils.GenerateRSAKeyPair()
		if err != nil {
			return err
		}

		privateKeyJWK, err = utils.PrivateKeyToJWK(privateKey, "powersync-key")
		if err != nil {
			return err
		}

		publicKeyJWK, err = utils.PublicKeyToJWK(&privateKey.PublicKey, "powersync-key")
		if err != nil {
			return err
		}
	} else {
		privateKeyJWK = h.config.PowerSync.PrivateKey
		publicKeyJWK = h.config.PowerSync.PublicKey
	}

	privateKeyBytes, err := base64.StdEncoding.DecodeString(privateKeyJWK)
	if err != nil {
		return err
	}
	h.privateKey = &jose.JSONWebKey{}
	if err := json.Unmarshal(privateKeyBytes, h.privateKey); err != nil {
		return err
	}

	publicKeyBytes, err := base64.StdEncoding.DecodeString(publicKeyJWK)
	if err != nil {
		return err
	}
	h.publicKey = &jose.JSONWebKey{}
	return json.Unmarshal(publicKeyBytes, h.publicKey)
}

// GetToken generates a JWT for a user.
func (h *AuthHandler) GetToken(c *gin.Context) {
	if err := h.ensureKeys(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to load signing keys"})
		return
	}

	userID := c.DefaultQuery("user_id", "UserID")

	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: h.privateKey}, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to create JWT signer"})
		return
	}

	claims := jwt.Claims{
		Subject:   userID,
		Issuer:    h.config.PowerSync.JWTIssuer,
		Audience:  jwt.Audience{h.config.PowerSync.URL},
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		Expiry:    jwt.NewNumericDate(time.Now().Add(5 * time.Minute)),
	}

	token, err := jwt.Signed(signer).Claims(claims).CompactSerialize()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to sign JWT"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":         token,
		"powersync_url": h.config.PowerSync.URL,
	})
}

// GetKeys serves the public key in JWKS format.
func (h *AuthHandler) GetKeys(c *gin.Context) {
	if err := h.ensureKeys(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to load signing keys"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"keys": []interface{}{h.publicKey}})
}

