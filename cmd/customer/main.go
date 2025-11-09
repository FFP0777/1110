package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"lightpay-backend/internal/domain/repositories"
	"lightpay-backend/internal/domain/repositories/dbrepo"
	"lightpay-backend/internal/sms"

	"github.com/joho/godotenv"
)

type application struct {
	Domain       string
	DSN          string
	CookieDomain string
	Repo         repositories.DatabaseRepo
	SMSClient    sms.VerifyClient
	Auth         Auth
	ctx          context.Context
}

func main() {
	/* 1. 讀 .env -------------------------------------------------- */
	if err := godotenv.Load(); err != nil {
		log.Fatal("載入 .env 發生錯誤:", err)
	}

	/* 2. 建立 application ----------------------------------------- */
	var app application
	app.Domain = os.Getenv("DOMAIN")
	app.DSN = os.Getenv("DSN")
	app.CookieDomain = os.Getenv("COOKIE_DOMAIN")
	app.ctx = context.Background()

	// JWT 設定
	app.Auth = Auth{
		Issuer:        "lightpay-customer",
		Audience:      "lightpay-customer-users",
		Secret:        os.Getenv("JWT_SECRET"),
		TokenExpiry:   0, // 使用預設 2h
		RefreshExpiry: 0,
		CookieDomain:  app.CookieDomain,
		CookiePath:    "/",
		CookieName:    "refresh_token",
	}

	/* 3. 連資料庫 ------------------------------------------------ */
	conn, err := app.connectToDB()
	if err != nil {
		log.Fatal(err)
	}
	app.Repo = dbrepo.NewMySQLRepo(conn)
	defer app.Repo.Connection().Close()

	/* 4. 注入 Twilio ------------------------------------------------ */
	twilioAccountSID := os.Getenv("TWILIO_ACCOUNT_SID")
	twilioAuthToken := os.Getenv("TWILIO_AUTH_TOKEN")
	twilioVerifySID := os.Getenv("TWILIO_VERIFY_SID")

	if twilioAccountSID != "" && twilioAuthToken != "" && twilioVerifySID != "" {
		app.SMSClient = sms.NewTwilioVerifyClient(twilioAccountSID, twilioAuthToken, twilioVerifySID)
		log.Println("✓ Twilio SMS service initialized")
	} else {
		log.Println("⚠ Twilio SMS service not configured")
	}

	/* 5. 啟動 Gin 路由 -------------------------------------------- */
	router := app.routes()
	addr := fmt.Sprintf(":%s", os.Getenv("PORT"))
	if addr == ":" {
		addr = ":8081"
	}
	log.Printf("啟動客戶服務，監聽在 %s\n", addr)
	if err := router.Run(addr); err != nil {
		log.Fatal(err)
	}
}
