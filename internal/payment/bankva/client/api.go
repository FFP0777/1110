package client

import (
	"context"
	"fmt"

	"lightpay-backend/internal/payment/bankva/models"
)

// RegisterAccount 虛擬帳號註冊
func (c *Client) RegisterAccount(ctx context.Context, req *models.RegisterAccountRequestData) (*models.RegisterAccountResponseData, error) {
	// 簽章: VTACCT + SINGLELIMIT + TOTLIMIT + DEADLINE
	signMessage := req.VTACCT + req.SINGLELIMIT + req.TOTLIMIT + req.DEADLINE
	sign, err := c.signData(signMessage)
	if err != nil {
		return nil, fmt.Errorf("failed to sign data: %w", err)
	}
	req.Sign = sign
	req.KeySN = c.config.KeySN

	// 執行請求
	var resp models.RegisterAccountResponseData
	if err := c.doRequest(ctx, "/VTAM/RegisterAccount", req, &resp); err != nil {
		return nil, err
	}

	// 檢查回應碼
	if resp.ReturnCode != "000000" {
		return nil, fmt.Errorf("API error: %s - %s", resp.ReturnCode, resp.ReturnMsg)
	}

	return &resp, nil
}

// CancelAccount 虛擬帳號註銷
func (c *Client) CancelAccount(ctx context.Context, req *models.CancelAccountRequestData) (*models.CancelAccountResponseData, error) {
	// 簽章: VTACCT
	sign, err := c.signData(req.VTACCT)
	if err != nil {
		return nil, fmt.Errorf("failed to sign data: %w", err)
	}
	req.Sign = sign
	req.KeySN = c.config.KeySN

	// 執行請求
	var resp models.CancelAccountResponseData
	if err := c.doRequest(ctx, "/VTAM/CancelAccount", req, &resp); err != nil {
		return nil, err
	}

	// 檢查回應碼
	if resp.ReturnCode != "0000" {
		return nil, fmt.Errorf("API error: %s - %s", resp.ReturnCode, resp.ReturnMsg)
	}

	return &resp, nil
}

// Appropriation 虛擬帳號取款(撥款)
func (c *Client) Appropriation(ctx context.Context, req *models.AppropriationRequestData) (*models.AppropriationResponseData, error) {
	// 簽章: VTACCT + TXNDATETIME + Status
	signMessage := req.VTACCT + req.TXNDATETIME + req.Status
	sign, err := c.signData(signMessage)
	if err != nil {
		return nil, fmt.Errorf("failed to sign data: %w", err)
	}
	req.Sign = sign
	req.KeySN = c.config.KeySN

	// 執行請求
	var resp models.AppropriationResponseData
	if err := c.doRequest(ctx, "/VTAM/Appropriation", req, &resp); err != nil {
		return nil, err
	}

	// 檢查回應碼
	if resp.ReturnCode != "0000" {
		return nil, fmt.Errorf("API error: %s - %s", resp.ReturnCode, resp.ReturnMsg)
	}

	return &resp, nil
}

// RegisterQRCode 虛擬帳號註冊 QRCode
func (c *Client) RegisterQRCode(ctx context.Context, req *models.RegisterQRCodeRequestData) (*models.RegisterQRCodeResponseData, error) {
	// 簽章: VTACCT + SINGLELIMIT + TOTLIMIT + DEADLINE
	signMessage := req.VTACCT + req.SINGLELIMIT + req.TOTLIMIT + req.DEADLINE
	sign, err := c.signData(signMessage)
	if err != nil {
		return nil, fmt.Errorf("failed to sign data: %w", err)
	}
	req.Sign = sign
	req.KeySN = c.config.KeySN

	// 執行請求
	var resp models.RegisterQRCodeResponseData
	if err := c.doRequest(ctx, "/VTAM/RegisterAccountQRCode", req, &resp); err != nil {
		return nil, err
	}

	// 檢查回應碼
	if resp.ReturnCode != "000000" {
		return nil, fmt.Errorf("API error: %s - %s", resp.ReturnCode, resp.ReturnMsg)
	}

	return &resp, nil
}

// ChangeKey 更換金鑰
func (c *Client) ChangeKey(ctx context.Context) (*models.ChangeKeyResponseData, error) {
	// 加密企業統一編號
	encryptedCompanyNumber, err := c.encryptCompanyNumber()
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt company number: %w", err)
	}

	// 簽章: CompanyNumber(未加密) + Account
	signMessage := c.config.CompanyNumber + c.config.Account
	sign, err := c.signData(signMessage)
	if err != nil {
		return nil, fmt.Errorf("failed to sign data: %w", err)
	}

	req := &models.ChangeKeyRequestData{
		CompanyNumber: encryptedCompanyNumber,
		Account:       c.config.Account,
		Sign:          sign,
		KeySN:         c.config.KeySN,
	}

	// 執行請求
	var resp models.ChangeKeyResponseData
	if err := c.doRequest(ctx, "/VTAM/ChangeKey", req, &resp); err != nil {
		return nil, err
	}

	// 檢查回應碼
	if resp.ReturnCode != "0000" {
		return nil, fmt.Errorf("API error: %s - %s", resp.ReturnCode, resp.ReturnMsg)
	}

	return &resp, nil
}

// ConfirmKey 啟用金鑰
func (c *Client) ConfirmKey(ctx context.Context, req *models.ConfirmKeyRequestData) (*models.ConfirmKeyResponseData, error) {
	// 加密企業統一編號
	encryptedCompanyNumber, err := c.encryptCompanyNumber()
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt company number: %w", err)
	}
	req.CompanyNumber = encryptedCompanyNumber

	// 簽章: CompanyNumber(未加密) + Account
	signMessage := c.config.CompanyNumber + req.Account
	sign, err := c.signData(signMessage)
	if err != nil {
		return nil, fmt.Errorf("failed to sign data: %w", err)
	}
	req.Sign = sign
	req.KeySN = c.config.KeySN

	// 執行請求
	var resp models.ConfirmKeyResponseData
	if err := c.doRequest(ctx, "/VTAM/ConfirmKey", req, &resp); err != nil {
		return nil, err
	}

	// 檢查回應碼
	if resp.ReturnCode != "0000" {
		return nil, fmt.Errorf("API error: %s - %s", resp.ReturnCode, resp.ReturnMsg)
	}

	return &resp, nil
}
