package services

import (
	"database/sql"
	"errors"

	"example.com/first-server/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	Email        string
	PasswordHash string
}

var jwtKey = []byte("secret-key-change-this")

func GenerateJWT(email string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"email": email,
	})

	return token.SignedString(jwtKey)
}

var users = []User{} // temporary in-memory storage

func RegisterUser(email, password string) error {
	// check if exists
	exists, err := repository.UserExists(email)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("user already exists")
	}

	// hash password
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}

	// save to DB
	return repository.CreateUser(email, hash)
}

func LoginUser(email, password string) (string, error) {
	user, err := repository.GetUserByEmail(email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", errors.New("user not found")
		}
		return "", err
	}

	if !CheckPasswordHash(user.PasswordHash, password) {
		return "", errors.New("incorrect password")
	}

	// return JWT token
	return GenerateJWT(email)
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPasswordHash(hash, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// wrappers used by handlers
func Register(email, password string) error {
	return RegisterUser(email, password)
}

func Login(email, password string) (string, error) {
	return LoginUser(email, password)
}
