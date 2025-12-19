package handlers

import (
	"strings"
	"transfer-money-api/features/domain"
	"transfer-money-api/features/services"
	utils "transfer-money-api/utils/reponses"

	"github.com/gofiber/fiber/v2"
)

type TransferMoneyHandler struct {
	transferMoneyService *services.TransferMoneyService
}

func NewTransferMoneyHandler(transferMoneyService *services.TransferMoneyService) *TransferMoneyHandler {
	return &TransferMoneyHandler{
		transferMoneyService: transferMoneyService,
	}
}

// RegisterUser godoc
// @Summary Register a new user
// @Description Create a new user account with the provided information
// @Tags User
// @Accept json
// @Produce json
// @Param request body domain.UserRequest true "User registration request"
// @Success 200 {object} domain.UserCreateResponse "User registered successfully"
// @Failure 400 {object} map[string]interface{} "Invalid request body"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/users/register [post]
func (h *TransferMoneyHandler) RegisterUser(c *fiber.Ctx) (err error) {
	var input domain.UserRequest
	err = c.BodyParser(&input)
	if err != nil {
		return utils.BadRequest(c, "Invalid Request Body", err)
	}

	res, err := h.transferMoneyService.RegisterUser(c.Context(), input)
	if err != nil {
		appErr := utils.WrapDBError(err)
		if strings.Contains(appErr.Message, "idx_users_phone_number") {
			return utils.Error(c, fiber.StatusBadRequest, "Phone Number already registered", appErr)
		}
		return utils.Error(c, fiber.StatusInternalServerError, appErr.Message, appErr)
	}

	return utils.Success(c, res)
}

// LoginUser godoc
// @Summary User login
// @Description Authenticate user with phone number and PIN
// @Tags User
// @Accept json
// @Produce json
// @Param request body domain.UserLoginRequest true "User login credentials"
// @Success 200 {object} domain.UserLoginResponse "Login successful"
// @Failure 400 {object} map[string]interface{} "Invalid request body"
// @Failure 401 {object} map[string]interface{} "Invalid credentials"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/users/login [post]
func (h *TransferMoneyHandler) LoginUser(c *fiber.Ctx) (err error) {
	var input domain.UserLoginRequest
	err = c.BodyParser(&input)
	if err != nil {
		return utils.BadRequest(c, "Invalid Request Body", err)
	}

	res, err := h.transferMoneyService.LoginUser(c.Context(), input)
	if err != nil {
		appErr := utils.WrapDBError(err)
		if strings.Contains(appErr.Message, "not found") {
			return utils.Error(c, fiber.StatusUnauthorized, "Phone Number and PIN doesn't match.", appErr)
		}
		return utils.Error(c, fiber.StatusInternalServerError, appErr.Message, appErr)
	}

	return utils.Success(c, res)
}

// RefreshToken godoc
// @Summary Refresh access token
// @Description Generate new access and refresh tokens using a valid refresh token
// @Tags User
// @Accept json
// @Produce json
// @Param request body domain.RefreshTokenRequest true "Refresh token"
// @Success 200 {object} domain.UserLoginResponse "Tokens refreshed successfully"
// @Failure 400 {object} map[string]interface{} "Invalid request body"
// @Failure 401 {object} map[string]interface{} "Invalid or expired refresh token"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/users/refresh [post]
func (h *TransferMoneyHandler) RefreshToken(c *fiber.Ctx) (err error) {
	var input domain.RefreshTokenRequest
	err = c.BodyParser(&input)
	if err != nil {
		return utils.BadRequest(c, "Invalid Request Body", err)
	}

	res, err := h.transferMoneyService.RefreshToken(c.Context(), input.RefreshToken)
	if err != nil {
		return utils.Error(c, fiber.StatusUnauthorized, "Invalid or expired refresh token", err)
	}

	return utils.Success(c, res)
}

// TopUp godoc
// @Summary Top up user balance
// @Description Add balance to the authenticated user's account
// @Tags Transaction
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body domain.TopUpRequestOnly true "Top up amount"
// @Success 200 {object} domain.TopUpResponse "Top up successful"
// @Failure 400 {object} map[string]interface{} "Invalid request body"
// @Failure 401 {object} map[string]interface{} "Unauthorized - Invalid or missing token"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/transaction/topup [post]
func (h *TransferMoneyHandler) TopUp(c *fiber.Ctx) (err error) {
	userID := c.Locals("userID").(string)

	var input domain.TopUpRequest
	err = c.BodyParser(&input)
	if err != nil {
		return utils.BadRequest(c, "Invalid Request Body", err)
	}

	res, err := h.transferMoneyService.TopUpAccount(c.Context(), userID, input)
	if err != nil {
		appErr := utils.WrapDBError(err)
		return utils.Error(c, fiber.StatusInternalServerError, appErr.Message, appErr)
	}

	return utils.Success(c, res)
}

// Payment godoc
// @Summary Make a payment
// @Description Process a payment transaction from the authenticated user's account
// @Tags Transaction
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body domain.PaymentRequestOnly true "Payment details"
// @Success 200 {object} domain.PaymentResponse "Payment successful"
// @Failure 400 {object} map[string]interface{} "Invalid request body"
// @Failure 401 {object} map[string]interface{} "Unauthorized - Invalid or missing token"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/transaction/payment [post]
func (h *TransferMoneyHandler) Payment(c *fiber.Ctx) (err error) {
	userID := c.Locals("userID").(string)

	var input domain.PaymentRequest
	err = c.BodyParser(&input)
	if err != nil {
		return utils.BadRequest(c, "Invalid Request Body", err)
	}

	res, err := h.transferMoneyService.Payment(c.Context(), userID, input)
	if err != nil {
		appErr := utils.WrapDBError(err)
		if strings.Contains(appErr.Message, "Balance is not enough") {
			return utils.Error(c, fiber.StatusBadRequest, "Balance is not enough", appErr)
		}
		return utils.Error(c, fiber.StatusInternalServerError, appErr.Message, appErr)
	}

	return utils.Success(c, res)
}

// Transfer godoc
// @Summary Transfer money to another user
// @Description Transfer money from the authenticated user's account to another user's account
// @Tags Transaction
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body domain.TransferRequestOnly true "Transfer details"
// @Success 200 {object} domain.TransferResponse "Transfer successful"
// @Failure 400 {object} map[string]interface{} "Invalid request body or insufficient balance"
// @Failure 401 {object} map[string]interface{} "Unauthorized - Invalid or missing token"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/transaction/transfer [post]
func (h *TransferMoneyHandler) Transfer(c *fiber.Ctx) (err error) {
	userID := c.Locals("userID").(string)

	var input domain.TransferRequest
	err = c.BodyParser(&input)
	if err != nil {
		return utils.BadRequest(c, "Invalid Request Body", err)
	}

	res, err := h.transferMoneyService.TransferMoney(c.Context(), userID, input)
	if err != nil {
		appErr := utils.WrapDBError(err)
		if strings.Contains(appErr.Message, "Balance is not enough") {
			return utils.Error(c, fiber.StatusBadRequest, "Balance is not enough", appErr)
		}
		return utils.Error(c, fiber.StatusInternalServerError, appErr.Message, appErr)
	}

	return utils.Success(c, res)
}

// GetTransactionHistory godoc
// @Summary Get transaction history
// @Description Retrieve all transactions (transfers, payments, and top-ups) for the authenticated user
// @Tags Transaction
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} domain.TransactionHistory "Transaction history retrieved successfully"
// @Failure 401 {object} map[string]interface{} "Unauthorized - Invalid or missing token"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/transaction/transactions [get]
func (h *TransferMoneyHandler) GetTransactionHistory(c *fiber.Ctx) (err error) {
	userID := c.Locals("userID").(string)

	res, err := h.transferMoneyService.GetTransactionHistory(c.Context(), userID)
	if err != nil {
		appErr := utils.WrapDBError(err)
		return utils.Error(c, fiber.StatusInternalServerError, appErr.Message, appErr)
	}

	return utils.Success(c, res)
}

// UpdateProfile godoc
// @Summary Update user profile
// @Description Update the authenticated user's profile information
// @Tags User
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body domain.UpdateProfileRequest true "Profile update information"
// @Success 200 {object} domain.UpdateProfileResponse "Profile updated successfully"
// @Failure 400 {object} map[string]interface{} "Invalid request body"
// @Failure 401 {object} map[string]interface{} "Unauthorized - Invalid or missing token"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/users/profile [put]
func (h *TransferMoneyHandler) UpdateProfile(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	var input domain.UpdateProfileRequest
	err := c.BodyParser(&input)
	if err != nil {
		return utils.BadRequest(c, "Invalid Request Body", err)
	}

	res, err := h.transferMoneyService.UpdateProfile(c.Context(), userID, input)
	if err != nil {
		appErr := utils.WrapDBError(err)
		return utils.Error(c, fiber.StatusInternalServerError, appErr.Message, appErr)
	}

	return utils.Success(c, res)
}
