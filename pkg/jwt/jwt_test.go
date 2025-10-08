package jwt_test

import (
	"godemo/pkg/jwt"
	"testing"
)

func TestJWTCreate(t *testing.T) {
	const email = "d@f.ru"

	jwtService := jwt.NewJwt("/2+XnmJGz1j3ehIVI/5P9kl+CghrE3DcS7rnT+qar5w=")
	token, err := jwtService.CreateJwt(jwt.JwtData{
		Email: "d@f.ru",
	})
	if err != nil {
		t.Fatal(err)
	}
	isValid, data := jwtService.Parse(token)
	if !isValid {
		t.Fatal("Token is invalid")
	}
	if data.Email != email {
		t.Fatalf("Email %s not equal %s ", data.Email, email)
	}
}
