package repositories

import (
	"context"
	"time"
	"transfer-money-api/features/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TransferMoneyRepository struct {
	DB *gorm.DB
}

func NewTransferMoneyRepository(DB *gorm.DB) *TransferMoneyRepository {
	return &TransferMoneyRepository{DB: DB}
}

func (r *TransferMoneyRepository) BeginTx(ctx context.Context) *gorm.DB {
	return r.DB.WithContext(ctx).Begin()
}

func (r *TransferMoneyRepository) GetRefreshTokenByUserIDTx(ctx context.Context, tx *gorm.DB, userID string) (user domain.RefreshToken, err error) {
	err = tx.Where("user_id = ?", userID).First(&user).Error
	return
}

func (r *TransferMoneyRepository) DeleteRefreshTokenTx(ctx context.Context, tx *gorm.DB, token string) error {
	return tx.Where("token = ?", token).Delete(&domain.RefreshToken{}).Error
}

func (r *TransferMoneyRepository) SaveRefreshTokenTx(ctx context.Context, tx *gorm.DB, userID string, token string, expiresAt time.Time) error {
	refreshToken := domain.RefreshToken{
		UserID:    uuid.MustParse(userID),
		Token:     token,
		ExpiresAt: expiresAt,
	}
	return tx.Create(&refreshToken).Error
}

func (r *TransferMoneyRepository) CreateUser(ctx context.Context, req domain.UserRequest) (res domain.UserCreateResponse, err error) {
	user := domain.User{
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		PhoneNumber: req.PhoneNumber,
		Address:     req.Address,
		PIN:         req.PIN,
		CreatedDate: time.Now().Format("2006-01-02 15:04:05"),
		UpdatedDate: time.Now().Format("2006-01-02 15:04:05"),
	}

	err = r.DB.WithContext(ctx).Create(&user).Error
	if err != nil {
		return
	}

	res = domain.UserCreateResponse{
		UserID:      user.UserID.String(),
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		PhoneNumber: user.PhoneNumber,
		Address:     user.Address,
		CreatedDate: user.CreatedDate,
	}

	return
}

func (r *TransferMoneyRepository) GetUserByID(ctx context.Context, userID string) (user domain.User, err error) {
	err = r.DB.WithContext(ctx).Where("user_id = ?", userID).First(&user).Error
	if err != nil {
		return
	}

	return
}

func (r *TransferMoneyRepository) AuthenticateUser(ctx context.Context, req domain.UserLoginRequest) (user domain.User, err error) {
	err = r.DB.WithContext(ctx).Where("phone_number = ? AND pin = ?", req.PhoneNumber, req.PIN).First(&user).Error
	if err != nil {
		return
	}

	return
}

func (r *TransferMoneyRepository) GetRefreshTokenByUserID(ctx context.Context, userID string) (res domain.RefreshToken, err error) {
	err = r.DB.WithContext(ctx).Where("user_id = ?", userID).First(&res).Error
	if err != nil {
		return
	}

	return
}

func (r *TransferMoneyRepository) SaveRefreshToken(ctx context.Context, userID string, token string, expiresAt time.Time) error {
	refreshToken := domain.RefreshToken{
		UserID:    uuid.MustParse(userID),
		Token:     token,
		ExpiresAt: expiresAt,
	}

	return r.DB.WithContext(ctx).Create(&refreshToken).Error
}

func (r *TransferMoneyRepository) DeleteRefreshToken(ctx context.Context, token string) error {
	return r.DB.WithContext(ctx).Where("token = ?", token).Delete(&domain.RefreshToken{}).Error
}

func (r *TransferMoneyRepository) ValidateRefreshToken(ctx context.Context, token string) (userID string, err error) {
	var refreshToken domain.RefreshToken
	err = r.DB.WithContext(ctx).Where("token = ? AND expires_at > ?", token, time.Now()).First(&refreshToken).Error
	if err != nil {
		return
	}

	userID = refreshToken.UserID.String()
	return
}

func (r *TransferMoneyRepository) ValidateRefreshTokenTx(ctx context.Context, tx *gorm.DB, token string) (userID string, err error) {
	var refreshToken domain.RefreshToken
	err = tx.Where("token = ? AND expires_at > ?", token, time.Now()).First(&refreshToken).Error
	if err != nil {
		return
	}

	userID = refreshToken.UserID.String()
	return
}

func (r *TransferMoneyRepository) GetUserByIDTx(ctx context.Context, tx *gorm.DB, userID string) (user domain.User, err error) {
	err = tx.Where("user_id = ?", userID).First(&user).Error
	if err != nil {
		return
	}

	return
}

func (r *TransferMoneyRepository) UpdateUserBalanceTx(ctx context.Context, tx *gorm.DB, userID string, amount float64) (balance float64, err error) {
	var user domain.User
	err = tx.Model(&user).Where("user_id = ?", userID).
		Update("balance", gorm.Expr("balance + ?", amount)).
		Select("balance").First(&user).Error
	if err != nil {
		return
	}

	balance = user.Balance
	return
}

func (r *TransferMoneyRepository) InsertTopUp(ctx context.Context, userID string, req domain.TopUpRequest) (res domain.TopUpResponse, err error) {
	topUp := domain.TopUp{
		Status:          "SUCCESS",
		UserID:          uuid.MustParse(userID),
		TransactionType: req.TransactionType,
		Amount:          req.Amount,
		Remarks:         req.Remarks,
		BalanceBefore:   req.BalanceBefore,
		BalanceAfter:    req.BalanceAfter,
		CreatedDate:     time.Now().Format("2006-01-02 15:04:05"),
	}

	err = r.DB.WithContext(ctx).Create(&topUp).Error
	if err != nil {
		return
	}

	res = domain.TopUpResponse{
		TopUpID:     topUp.TopUpID.String(),
		CreatedDate: topUp.CreatedDate,
	}

	return
}

func (r *TransferMoneyRepository) InsertTopUpTx(ctx context.Context, tx *gorm.DB, userID string, req domain.TopUpRequest) (res domain.TopUpResponse, err error) {
	topUp := domain.TopUp{
		Status:          "SUCCESS",
		UserID:          uuid.MustParse(userID),
		TransactionType: req.TransactionType,
		Amount:          req.Amount,
		Remarks:         req.Remarks,
		BalanceBefore:   req.BalanceBefore,
		BalanceAfter:    req.BalanceAfter,
		CreatedDate:     time.Now().Format("2006-01-02 15:04:05"),
	}

	err = tx.Create(&topUp).Error
	if err != nil {
		return
	}

	res = domain.TopUpResponse{
		TopUpID:     topUp.TopUpID.String(),
		CreatedDate: topUp.CreatedDate,
	}

	return
}

func (r *TransferMoneyRepository) UpdateUserBalance(ctx context.Context, userID string, amount float64) (balance float64, err error) {
	var user domain.User
	err = r.DB.WithContext(ctx).Model(&user).Where("user_id = ?", userID).
		Update("balance", gorm.Expr("balance + ?", amount)).
		Select("balance").First(&user).Error
	if err != nil {
		return
	}

	balance = user.Balance
	return
}

func (r *TransferMoneyRepository) InsertPayment(ctx context.Context, userID string, req domain.PaymentRequest) (res domain.Payment, err error) {
	payment := domain.Payment{
		Status:          "SUCCESS",
		UserID:          uuid.MustParse(userID),
		TransactionType: req.TransactionType,
		Amount:          req.Amount,
		Remarks:         req.Remarks,
		BalanceBefore:   req.BalanceBefore,
		BalanceAfter:    req.BalanceAfter,
		CreatedDate:     time.Now().Format("2006-01-02 15:04:05"),
	}

	err = r.DB.WithContext(ctx).Create(&payment).Error
	if err != nil {
		return
	}

	res = payment
	return
}

func (r *TransferMoneyRepository) InsertPaymentTx(ctx context.Context, tx *gorm.DB, userID string, req domain.PaymentRequest) (res domain.Payment, err error) {
	payment := domain.Payment{
		Status:          "SUCCESS",
		UserID:          uuid.MustParse(userID),
		TransactionType: req.TransactionType,
		Amount:          req.Amount,
		Remarks:         req.Remarks,
		BalanceBefore:   req.BalanceBefore,
		BalanceAfter:    req.BalanceAfter,
		CreatedDate:     time.Now().Format("2006-01-02 15:04:05"),
	}

	err = tx.Create(&payment).Error
	if err != nil {
		return
	}

	res = payment
	return
}

func (r *TransferMoneyRepository) InsertTransfer(ctx context.Context, fromUserID string, req domain.TransferRequest) (res domain.Transfer, err error) {
	transfer := domain.Transfer{
		Status:          "SUCCESS",
		UserID:          uuid.MustParse(fromUserID),
		TransactionType: req.TransactionType,
		Amount:          req.Amount,
		Remarks:         req.Remarks,
		BalanceBefore:   req.BalanceBefore,
		BalanceAfter:    req.BalanceAfter,
		CreatedDate:     time.Now().Format("2006-01-02 15:04:05"),
	}

	err = r.DB.WithContext(ctx).Create(&transfer).Error
	if err != nil {
		return
	}

	res = transfer
	return
}

func (r *TransferMoneyRepository) InsertTransferTx(ctx context.Context, tx *gorm.DB, fromUserID string, req domain.TransferRequest) (res domain.Transfer, err error) {
	transfer := domain.Transfer{
		Status:          "SUCCESS",
		UserID:          uuid.MustParse(fromUserID),
		TransactionType: req.TransactionType,
		Amount:          req.Amount,
		Remarks:         req.Remarks,
		BalanceBefore:   req.BalanceBefore,
		BalanceAfter:    req.BalanceAfter,
		CreatedDate:     time.Now().Format("2006-01-02 15:04:05"),
	}

	err = tx.Create(&transfer).Error
	if err != nil {
		return
	}

	res = transfer
	return
}

func (r *TransferMoneyRepository) GetTransactionsByUserID(ctx context.Context, userID string) (topUps []domain.TopUp, payments []domain.Payment, transfers []domain.Transfer, err error) {
	err = r.DB.WithContext(ctx).Where("user_id = ?", userID).Find(&topUps).Error
	if err != nil {
		return
	}

	err = r.DB.WithContext(ctx).Where("user_id = ?", userID).Find(&payments).Error
	if err != nil {
		return
	}

	err = r.DB.WithContext(ctx).Where("user_id = ?", userID).Find(&transfers).Error
	if err != nil {
		return
	}

	return
}

func (r *TransferMoneyRepository) UpdateUserProfile(ctx context.Context, userID string, req domain.UpdateProfileRequest) (res domain.UpdateProfileResponse, err error) {
	updatedData := map[string]interface{}{
		"first_name":   req.FirstName,
		"last_name":    req.LastName,
		"address":      req.Address,
		"updated_date": time.Now().Format("2006-01-02 15:04:05"),
	}

	err = r.DB.WithContext(ctx).Model(&domain.User{}).Where("user_id = ?", userID).Updates(updatedData).Error
	if err != nil {
		return
	}

	var updatedUser domain.User
	err = r.DB.WithContext(ctx).Where("user_id = ?", userID).First(&updatedUser).Error
	if err != nil {
		return
	}

	res = domain.UpdateProfileResponse{
		UserID:      updatedUser.UserID.String(),
		FirstName:   updatedUser.FirstName,
		LastName:    updatedUser.LastName,
		Address:     updatedUser.Address,
		UpdatedDate: updatedUser.UpdatedDate,
	}

	return
}
