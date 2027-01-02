package auth

import (
	"golang-project/backend-gis/database"
	"golang-project/backend-gis/helpers"
	"golang-project/backend-gis/models"
	"golang-project/backend-gis/structs"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func Login(ctx *gin.Context) {

	// Inisialisasi struct untuk menampung data yang login yang diterima dari request
	var req = structs.UserLoginRequest{}
	var user = models.User{}

	// Validasi input dari request body menggunakan ShouldBindJSON
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, structs.ErrorResponse{
			Success: false,
			Message: "Validation Errors",
			Errors:  helpers.TranslateErrorMessage(err),
		})
		return
	}

	// ambil user sekaligus relasi role dan permissionnya
	if err := database.DB.Preload("Roles").Preload("Roles.Permissions").Where("Username = ?", req.Username).First(&user).Error; err != nil {
		ctx.JSON(http.StatusUnauthorized, structs.ErrorResponse{
			Success: false,
			Message: "User not found",
			Errors:  helpers.TranslateErrorMessage(err),
		})
		return
	}

	// Bandingkan password yang dimasukkan dengan password yang sudah di hash di database
	// Jika tidak cocok, kirimkan respons error Unauthorized
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		ctx.JSON(http.StatusUnauthorized, structs.ErrorResponse{
			Success: false,
			Message: "Invalid Password",
			Errors:  helpers.TranslateErrorMessage(err),
		})
		return
	}

	// Jika login berhasil, generate token untuk user
	token := helpers.GenerateToken(user.Username)

	// Mapping permissions ke bentuk map[string]bool
	permissionMap := helpers.GetPermissionMap(user.Roles)

	// kirimkan responses sukses dengan status OK dan data user serta token
	ctx.JSON(http.StatusOK, structs.SuccessResponse{
		Success: true,
		Message: "Login success",
		Data: structs.UserResponse{
			Id:          user.Id,
			Name:        user.Name,
			Username:    user.Username,
			Email:       user.Email,
			Permissions: permissionMap,
			Token:       &token,
		},
	})
}
