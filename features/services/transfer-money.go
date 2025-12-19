package services

import (
	"context"
	"errors"
	"time"
	"transfer-money-api/features/domain"
	"transfer-money-api/features/repositories"
	jwtUtil "transfer-money-api/utils/jwt"
)

type TransferMoneyService struct {
	repo      *repositories.TransferMoneyRepository
	jwtSecret string
}

func NewTransferMoneyService(repo *repositories.TransferMoneyRepository, jwtSecret string) *TransferMoneyService {
	return &TransferMoneyService{
		repo:      repo,
		jwtSecret: jwtSecret,
	}
}

func (s *TransferMoneyService) RegisterUser(ctx context.Context, req domain.UserRequest) (res domain.UserCreateResponse, err error) {
	res, err = s.repo.CreateUser(ctx, req)
	if err != nil {
		return
	}

	return
}

func (s *TransferMoneyService) LoginUser(ctx context.Context, req domain.UserLoginRequest) (res domain.UserLoginResponse, err error) {
	user, err := s.repo.AuthenticateUser(ctx, req)
	if err != nil {
		return
	}

	tx := s.repo.BeginTx(ctx)

	refreshTokenRecord, err := s.repo.GetRefreshTokenByUserIDTx(ctx, tx, user.UserID.String())
	if err == nil {
		err = s.repo.DeleteRefreshTokenTx(ctx, tx, refreshTokenRecord.Token)
		if err != nil {
			_ = tx.Rollback().Error
			return
		}
	}

	accessToken, err := jwtUtil.GenerateAccessToken(user.UserID.String(), s.jwtSecret)
	if err != nil {
		_ = tx.Rollback().Error
		return
	}

	refreshToken, err := jwtUtil.GenerateRefreshToken(user.UserID.String(), s.jwtSecret)
	if err != nil {
		_ = tx.Rollback().Error
		return
	}

	expiresAt := time.Now().Add(1 * 24 * time.Hour)
	err = s.repo.SaveRefreshTokenTx(ctx, tx, user.UserID.String(), refreshToken, expiresAt)
	if err != nil {
		_ = tx.Rollback().Error
		return
	}

	err = tx.Commit().Error
	if err != nil {
		return
	}

	res = domain.UserLoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	return
}

func (s *TransferMoneyService) RefreshToken(ctx context.Context, refreshToken string) (res domain.UserLoginResponse, err error) {
	userID, err := s.repo.ValidateRefreshToken(ctx, refreshToken)
	if err != nil {
		return res, errors.New("invalid or expired refresh token")
	}

	tx := s.repo.BeginTx(ctx)

	err = s.repo.DeleteRefreshTokenTx(ctx, tx, refreshToken)
	if err != nil {
		_ = tx.Rollback().Error
		return
	}

	newAccessToken, err := jwtUtil.GenerateAccessToken(userID, s.jwtSecret)
	if err != nil {
		_ = tx.Rollback().Error
		return
	}

	newRefreshToken, err := jwtUtil.GenerateRefreshToken(userID, s.jwtSecret)
	if err != nil {
		_ = tx.Rollback().Error
		return
	}

	expiresAt := time.Now().Add(1 * 24 * time.Hour)
	err = s.repo.SaveRefreshTokenTx(ctx, tx, userID, newRefreshToken, expiresAt)
	if err != nil {
		_ = tx.Rollback().Error
		return
	}

	err = tx.Commit().Error
	if err != nil {
		return
	}

	res = domain.UserLoginResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
	}

	return
}

func (s *TransferMoneyService) TopUpAccount(ctx context.Context, userID string, req domain.TopUpRequest) (res domain.TopUpResponse, err error) {
	tx := s.repo.BeginTx(ctx)

	user, err := s.repo.GetUserByIDTx(ctx, tx, userID)
	if err != nil {
		_ = tx.Rollback().Error
		return
	}

	balanceAfter, err := s.repo.UpdateUserBalanceTx(ctx, tx, userID, req.Amount)
	if err != nil {
		_ = tx.Rollback().Error
		return
	}

	req.TransactionType = "CREDIT"
	req.BalanceBefore = user.Balance
	req.BalanceAfter = balanceAfter

	topUp, err := s.repo.InsertTopUpTx(ctx, tx, userID, req)
	if err != nil {
		_ = tx.Rollback().Error
		return
	}

	err = tx.Commit().Error
	if err != nil {
		return
	}

	res = domain.TopUpResponse{
		TopUpID:       topUp.TopUpID,
		AmountTopUp:   req.Amount,
		BalanceBefore: user.Balance,
		BalanceAfter:  balanceAfter,
		CreatedDate:   topUp.CreatedDate,
	}

	return
}

func (s *TransferMoneyService) Payment(ctx context.Context, userID string, req domain.PaymentRequest) (res domain.PaymentResponse, err error) {
	tx := s.repo.BeginTx(ctx)

	user, err := s.repo.GetUserByIDTx(ctx, tx, userID)
	if err != nil {
		_ = tx.Rollback().Error
		return
	}

	if user.Balance < req.Amount {
		_ = tx.Rollback().Error
		err = errors.New("Balance is not enough")
		return
	}

	balanceAfter, err := s.repo.UpdateUserBalanceTx(ctx, tx, userID, -req.Amount)
	if err != nil {
		_ = tx.Rollback().Error
		return
	}

	req.TransactionType = "DEBIT"
	req.BalanceBefore = user.Balance
	req.BalanceAfter = balanceAfter

	payment, err := s.repo.InsertPaymentTx(ctx, tx, userID, req)
	if err != nil {
		_ = tx.Rollback().Error
		return
	}

	err = tx.Commit().Error
	if err != nil {
		return
	}

	res = domain.PaymentResponse{
		PaymentID:     payment.PaymentID.String(),
		Amount:        req.Amount,
		BalanceBefore: user.Balance,
		BalanceAfter:  balanceAfter,
		Remarks:       req.Remarks,
		CreatedDate:   payment.CreatedDate,
	}

	return
}

func (s *TransferMoneyService) TransferMoney(ctx context.Context, fromUserID string, req domain.TransferRequest) (res domain.TransferResponse, err error) {
	fromUser, err := s.repo.GetUserByID(ctx, fromUserID)
	if err != nil {
		return
	}

	if fromUser.Balance < req.Amount {
		err = errors.New("Balance is not enough")
		return
	}

	tx := s.repo.BeginTx(ctx)

	balanceAfter, err := s.repo.UpdateUserBalanceTx(ctx, tx, fromUserID, -req.Amount)
	if err != nil {
		_ = tx.Rollback().Error
		return
	}

	_, err = s.repo.UpdateUserBalanceTx(ctx, tx, req.TargetUser, req.Amount)
	if err != nil {
		_ = tx.Rollback().Error
		return
	}

	req.TransactionType = "DEBIT"
	req.BalanceBefore = fromUser.Balance
	req.BalanceAfter = balanceAfter

	transfer, err := s.repo.InsertTransferTx(ctx, tx, fromUserID, req)
	if err != nil {
		_ = tx.Rollback().Error
		return
	}

	err = tx.Commit().Error
	if err != nil {
		return
	}

	res = domain.TransferResponse{
		TransferID:    transfer.TransferID.String(),
		Amount:        req.Amount,
		Remarks:       req.Remarks,
		BalanceBefore: fromUser.Balance,
		BalanceAfter:  balanceAfter,
		CreatedDate:   transfer.CreatedDate,
	}

	return
}

func (s *TransferMoneyService) GetTransactionHistory(ctx context.Context, userID string) (res []domain.TransactionHistory, err error) {
	topUps, payments, transfers, err := s.repo.GetTransactionsByUserID(ctx, userID)
	if err != nil {
		return
	}

	res = make([]domain.TransactionHistory, 0)

	for _, transfer := range transfers {
		res = append(res, domain.TransactionHistory{
			TransferID:      transfer.TransferID.String(),
			Status:          transfer.Status,
			UserID:          userID,
			TransactionType: transfer.TransactionType,
			Amount:          transfer.Amount,
			Remarks:         transfer.Remarks,
			BalanceBefore:   transfer.BalanceBefore,
			BalanceAfter:    transfer.BalanceAfter,
			CreatedDate:     transfer.CreatedDate,
		})
	}

	for _, payment := range payments {
		res = append(res, domain.TransactionHistory{
			PaymentID:       payment.PaymentID.String(),
			Status:          payment.Status,
			UserID:          userID,
			TransactionType: payment.TransactionType,
			Amount:          payment.Amount,
			Remarks:         payment.Remarks,
			BalanceBefore:   payment.BalanceBefore,
			BalanceAfter:    payment.BalanceAfter,
			CreatedDate:     payment.CreatedDate,
		})
	}

	for _, topUp := range topUps {
		res = append(res, domain.TransactionHistory{
			TopUpID:         topUp.TopUpID.String(),
			Status:          topUp.Status,
			UserID:          userID,
			TransactionType: topUp.TransactionType,
			Amount:          topUp.Amount,
			Remarks:         topUp.Remarks,
			BalanceBefore:   topUp.BalanceBefore,
			BalanceAfter:    topUp.BalanceAfter,
			CreatedDate:     topUp.CreatedDate,
		})
	}

	return
}

func (s *TransferMoneyService) UpdateProfile(ctx context.Context, userID string, req domain.UpdateProfileRequest) (res domain.UpdateProfileResponse, err error) {
	updatedUser, err := s.repo.UpdateUserProfile(ctx, userID, req)
	if err != nil {
		return
	}

	res = domain.UpdateProfileResponse{
		UserID:      updatedUser.UserID,
		FirstName:   updatedUser.FirstName,
		LastName:    updatedUser.LastName,
		Address:     updatedUser.Address,
		UpdatedDate: updatedUser.UpdatedDate,
	}

	return
}
