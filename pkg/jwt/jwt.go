package jwt

import "github.com/golang-jwt/jwt/v5"

type JwtData struct {
	Email string
}

type JWT struct {
	Secret string
}

func NewJwt(secret string) *JWT {
	return &JWT{
		Secret: secret,
	}
}

func (j *JWT) CreateJwt(data JwtData) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"email": data.Email,
	})
	s, err := token.SignedString([]byte(j.Secret))
	if err != nil {
		return "", err
	}
	return s, nil
}

func (j *JWT) Parse(tokenString string) (bool, *JwtData) {
	// Создаём "контейнер" для claims
	claims := jwt.MapClaims{}

	t, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(j.Secret), nil
	})

	if err != nil || !t.Valid {
		return false, nil
	}

	// Достаём email как строку
	emailRaw, ok := claims["email"]
	if !ok {
		return false, nil
	}
	email, ok := emailRaw.(string)
	if !ok {
		return false, nil
	}

	return true, &JwtData{
		Email: email,
	}
}
