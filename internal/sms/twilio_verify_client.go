package sms

import (
	"errors"
	"regexp"
	"strings"

	"github.com/twilio/twilio-go"
	verify "github.com/twilio/twilio-go/rest/verify/v2"
)

type VerifyClient interface {
	SendVerification(to string) error
	CheckVerification(to, code string) (bool, error)
}

type TwilioVerifyClient struct {
	client           *twilio.RestClient
	verifyServiceSid string
}

func NewTwilioVerifyClient(accountSID, authToken, serviceSid string) *TwilioVerifyClient {
	client := twilio.NewRestClientWithParams(twilio.ClientParams{
		Username: accountSID,
		Password: authToken,
	})
	return &TwilioVerifyClient{client: client, verifyServiceSid: serviceSid}
}

// func (t *TwilioVerifyClient) SendVerification(to string) error {
// 	params := &verify.CreateVerificationParams{}
// 	params.SetTo(to)
// 	params.SetChannel("sms")
// 	_, err := t.client.VerifyV2.CreateVerification(t.verifyServiceSid, params)
// 	return err
// }

func (t *TwilioVerifyClient) SendVerification(to string) error {
	normalized, err := NormalizeTaiwanMobile(to)
	if err != nil {
		return err
	}

	params := &verify.CreateVerificationParams{}
	params.SetTo(normalized)
	params.SetChannel("sms")

	_, err = t.client.VerifyV2.CreateVerification(t.verifyServiceSid, params)
	return err
}

// CheckVerification 呼叫 Twilio Verify API，檢查 to 手機號碼上送的 code 是否通過驗證
func (t *TwilioVerifyClient) CheckVerification(to, code string) (bool, error) {
	normalized, err := NormalizeTaiwanMobile(to)
	if err != nil {
		return false, err
	}

	params := &verify.CreateVerificationCheckParams{}
	params.SetTo(normalized)
	params.SetCode(code)

	resp, err := t.client.VerifyV2.CreateVerificationCheck(t.verifyServiceSid, params)
	if err != nil {
		return false, err
	}

	if resp.Status != nil && *resp.Status == "approved" {
		return true, nil
	}

	return false, nil
}

// NormalizeTaiwanMobile 把台灣手機號碼轉換成 E.164 格式 (+8869xxxxxxxx)
func NormalizeTaiwanMobile(input string) (string, error) {
	// 1. 移除非數字
	re := regexp.MustCompile(`\D`) // \D = 非數字
	digits := re.ReplaceAllString(input, "")

	// 2. 檢查格式 (必須是09開頭 & 10碼)
	if len(digits) != 10 || !strings.HasPrefix(digits, "09") {
		return "", errors.New("手機號碼格式錯誤，必須是09開頭的10位數字")
	}

	// 3. 去掉前導0，加上 +886
	return "+886" + digits[1:], nil
}
