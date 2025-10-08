package auth_test

import (
	"bytes"
	"encoding/json"
	"godemo/config"
	"godemo/internal/auth"
	"godemo/internal/user"
	"godemo/pkg/db"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestLoginHandlerSeccess(t *testing.T) {
	handler, mock, err := bootStrap()

	rows := sqlmock.NewRows([]string{"email", "password"}).
		AddRow("d@f.ru", "$2a$10$P/XDDdcsRXktf3vgFRHRPe1plBPi3z7utq0DSfuhjaeOUF8qZJhIi")
	mock.ExpectQuery("SELECT").WillReturnRows(rows)
	if err != nil {
		t.Fatal(err)
		return
	}
	data, _ := json.Marshal(&auth.LoginRequest{
		Email:    "d@f.ru",
		Password: "2",
	})
	reader := bytes.NewReader(data)

	wr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/auth/login", reader)
	handler.Login()(wr, req)
	if wr.Code != http.StatusOK {
		t.Errorf("got %v, expected %v", wr.Code, 200)
	}
}

func TestRegisterHandlerSeccess(t *testing.T) {
	handler, mock, err := bootStrap()

	rows := sqlmock.NewRows([]string{"email", "password", "name"})
	mock.ExpectQuery("SELECT").WillReturnRows(rows)
	mock.ExpectBegin()
	mock.ExpectQuery("INSERT").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	mock.ExpectCommit()
	if err != nil {
		t.Fatal(err)
		return
	}
	data, _ := json.Marshal(&auth.RegisterRequest{
		Email:    "d@f.ru",
		Password: "2",
		Name:     "Rusua",
	})
	reader := bytes.NewReader(data)

	wr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/auth/register", reader)
	handler.Register()(wr, req)
	if wr.Code != http.StatusOK {
		t.Errorf("got %v, expected %v", wr.Code, 200)
	}
}

func bootStrap() (*auth.AuthHandler, sqlmock.Sqlmock, error) {
	database, mock, err := sqlmock.New()
	if err != nil {
		return nil, nil, err
	}
	gormDb, err := gorm.Open(postgres.New(postgres.Config{
		Conn: database,
	}))
	if err != nil {
		return nil, nil, err
	}
	uesrRepo := user.NewUserRepository(&db.Db{
		DB: gormDb,
	})
	handler := auth.AuthHandler{
		Config: &config.Config{
			Auth: config.AuthConfig{
				Secret: "secret",
			},
		},
		AuthService: auth.NewAuthService(uesrRepo),
	}
	return &handler, mock, nil
}
