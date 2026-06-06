package api

import (
	"net/http"

	"github.com/hollyhox-21/bank_system/internal/usecases"
)

// register создает пользователя с уникальными email и username.
//
// @Summary Регистрация пользователя
// @Tags auth
// @Accept json
// @Produce json
// @Param request body usecases.RegisterInput true "Данные для регистрации"
// @Success 201 {object} usecases.User
// @Failure 400 {object} errorResponse
// @Failure 409 {object} errorResponse
// @Router /register [post]
func (a *Api) register(w http.ResponseWriter, r *http.Request) {
	var in usecases.RegisterInput
	if !decode(w, r, &in) {
		return
	}
	user, err := a.auth.Register(r.Context(), in)
	respond(w, user, err, http.StatusCreated)
}

// login аутентифицирует пользователя и возвращает JWT на 24 часа.
//
// @Summary Аутентификация пользователя
// @Tags auth
// @Accept json
// @Produce json
// @Param request body loginRequest true "Учетные данные"
// @Success 200 {object} loginResponse
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Router /login [post]
func (a *Api) login(w http.ResponseWriter, r *http.Request) {
	var in loginRequest
	if !decode(w, r, &in) {
		return
	}
	token, err := a.auth.Login(r.Context(), in.Email, in.Password)
	respond(w, loginResponse{Token: token}, err, http.StatusOK)
}
