package handler

import (
	"time"
	services "weather-api/Services"

	"github.com/gin-gonic/gin"

	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type AuthClaims struct {
	jwt.RegisteredClaims
	UserID int64 `json:"user_id"`
}

// only storage service because authHandler only job is to Register user
//
//	and Validate user in DB which is database action
type AuthHandler struct {
	StorageService *services.StorageService
	jwtSecret      []byte // this is what jwt library's signing function expects
}

func NewAuthHandler(storageSvc *services.StorageService, secret []byte) *AuthHandler {
	return &AuthHandler{
		StorageService: storageSvc,
		jwtSecret:      secret,
	}
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password": binding:"required"`
}

func (a *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Request " + err.Error()})
		return
	}

	err := a.StorageService.CreateUserinDB(req.Password, req.Username)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			c.JSON(http.StatusConflict, gin.H{"error": "Username already exists"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to Create User"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "User Created Successfully"})

}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (a *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Request" + err.Error()})
		return
	}

	userID, err := a.StorageService.ValidateUser(req.Username, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "User Not Found"})
			return
		}
		if errors.Is(err, services.ErrInvalidPassword) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid Credentials"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Login failed"})
		return
	}

	log.Printf("User %d logged in successfully, creating token...", userID)

	expirationTime := time.Now().Add(24 * time.Hour)

	claims := &AuthClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime), Issuer: "weather-api",
		},
		// Set our custom data
		UserID: userID,
	}
	// We specify the signing algorithm (HS256) and our claims.
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// This is where the "stamp" 🖋️ is applied.
	// 'token.SignedString' takes our 'jwtSecret' and creates the
	// final, secure token string.
	tokenString, err := token.SignedString(a.jwtSecret)
	if err != nil {
		// This is an internal server error if signing fails
		log.Printf("Failed to sign token: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": tokenString})
}

func (a *AuthHandler) AuthMiddleware() gin.HandlerFunc {
	// the returned function is the actual middleware that
	// will be run on every request it is applied to
	return func(c *gin.Context) {
		// checks the Authorization Header from api call
		authheader := c.GetHeader("Authorization")
		if authheader == "" { // if header is empty(no auth key) then stop processing
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization Header Required"})
			return
		}

		// check if auth is correct or not i.e, Bearer <Token>
		parts := strings.Split(authheader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Auth must be 'Bearer <Token>'"})
			return
		}
		tokenString := parts[1]

		//blank auth claim to fill it if the auth token is valid
		claims := &AuthClaims{}

		//three critical things at once:
		//Checks the Expiration Date: Is this badge expired?
		//Checks the Signature: Is this a forgery? (It uses the jwtSecret we gave it to check the stamp).
		//Reads the Data: If it's valid, it reads the data inside (like UserID: 123).
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			// this inner func confirms we are using the correct signing method as expected
			// and return our secret
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return a.jwtSecret, nil
		})

		if err != nil {
			// If 'err' is not nil, the token is invalid (expired, bad signature, etc.)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token: " + err.Error()})
			return
		}

		// Check if the token is valid (this is a redundant but safe check)
		if !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}

		//Token is valid , now set userID onto the Request Context
		// this is done to pass the user Identity to Next Handler (GetWeather) for next action.
		c.Set("userID", claims.UserID)
		// This lets our next handler know who made the request, which is useful for logging.

		//c.Next() tell: proceeds to the next Handler (GetWeather)
		c.Next()
	}
}
