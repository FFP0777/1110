// Copyright 2016 LINE Corporation
//
// LINE Corporation licenses this file to you under the Apache License,
// version 2.0 (the "License"); you may not use this file except in compliance
// with the License. You may obtain a copy of the License at:
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS, WITHOUT
// WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied. See the
// License for the specific language governing permissions and limitations
// under the License.

package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/line/line-bot-sdk-go/v8/linebot/messaging_api"
	"github.com/line/line-bot-sdk-go/v8/linebot/webhook"
)

type DefinitePaymentRequest struct {
	To []string `json:"to" binding:"required"`
}

func main() {
	// 加載環境變數
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	// 創建 LINE bot 實例
	channelSecret := os.Getenv("LINE_CHANNEL_SECRET")
	bot, err := messaging_api.NewMessagingApiAPI(
		os.Getenv("LINE_CHANNEL_TOKEN"),
	)
	if err != nil {
		log.Fatal(err)
	}

	// 使用 Gin
	router := gin.Default()

	// 設置路由和處理函數
	// router.POST("/linebot/callback", func(c *gin.Context) {
	// 	req := c.Request

	// 	cb, err := webhook.ParseRequest(channelSecret, req)
	// 	if err != nil {
	// 		log.Printf("Cannot parse request: %+v\n", err)
	// 		if err == linebot.ErrInvalidSignature {
	// 			c.AbortWithStatus(400)
	// 		} else {
	// 			c.AbortWithStatus(500)
	// 		}
	// 		return
	// 	}

	// 	log.Println("Handling events...")
	// 	for _, event := range cb.Events {
	// 		log.Printf("/callback called %+v...\n", event)

	// 		switch e := event.(type) {
	// 		case webhook.MessageEvent:
	// 			switch message := e.Message.(type) {
	// 			case webhook.TextMessageContent:

	// 				// 取得用戶 ID ，個人覺得更加容易了解。
	// 				var uID string
	// 				switch source := e.Source.(type) {
	// 				case webhook.UserSource:
	// 					uID = source.UserId
	// 				case webhook.GroupSource:
	// 					uID = source.UserId
	// 				case webhook.RoomSource:
	// 					uID = source.UserId
	// 				}

	// 				if userProfile, err := bot.GetProfile(uID); err != nil {
	// 					log.Printf("GetProfile error: %v", err)
	// 				} else {
	// 					fmt.Printf("User ID: %s, DisplayName: %s\n", userProfile.UserId, userProfile.DisplayName)
	// 				}

	// 				if message.Text == "確定繳款" {
	// 					log.Println("進入確定繳款IF判斷!")
	// 					tempFlexBubble := messaging_api.FlexBubble{
	// 						Header: &messaging_api.FlexBox{
	// 							Layout:          "vertical",
	// 							Flex:            0,
	// 							BackgroundColor: "#5C8E55",
	// 							Contents: []messaging_api.FlexComponentInterface{
	// 								&messaging_api.FlexImage{
	// 									Url:          "https://i.imgur.com/CvWgjoE.jpg",
	// 									Position:     "absolute",
	// 									Size:         "full",
	// 									OffsetBottom: "none",
	// 									OffsetStart:  "none",
	// 									OffsetEnd:    "none",
	// 									OffsetTop:    "none",
	// 									AspectRatio:  "3:2",
	// 									AspectMode:   "cover",
	// 								},
	// 								&messaging_api.FlexBox{
	// 									Layout:   "vertical",
	// 									Position: "relative",
	// 									Contents: []messaging_api.FlexComponentInterface{
	// 										messaging_api.FlexText{
	// 											Text:     "OO租屋",
	// 											Flex:     0,
	// 											Color:    "#ffffff",
	// 											Weight:   "bold",
	// 											Size:     "sm",
	// 											Wrap:     true,
	// 											MaxLines: 0,
	// 											Scaling:  false,
	// 										},
	// 										messaging_api.FlexText{
	// 											Flex:     0,
	// 											Text:     "確定繳款",
	// 											Color:    "#ffffff",
	// 											Weight:   "bold",
	// 											Size:     "xxl",
	// 											Margin:   "md",
	// 											Style:    "normal",
	// 											Wrap:     true,
	// 											MaxLines: 0,
	// 											Scaling:  false,
	// 										},
	// 										messaging_api.FlexText{
	// 											Flex:     0,
	// 											Text:     "2023年11月(第六期)",
	// 											Color:    "#ffffff",
	// 											Size:     "sm",
	// 											Margin:   "xs",
	// 											Wrap:     true,
	// 											MaxLines: 0,
	// 											Scaling:  false,
	// 										},
	// 									},
	// 								},
	// 							},
	// 						},
	// 						Body: &messaging_api.FlexBox{
	// 							Layout: "vertical",
	// 							Flex:   0,
	// 							Contents: []messaging_api.FlexComponentInterface{
	// 								&messaging_api.FlexBox{
	// 									Layout:  "vertical",
	// 									Flex:    0,
	// 									Spacing: "sm",
	// 									Contents: []messaging_api.FlexComponentInterface{
	// 										&messaging_api.FlexBox{
	// 											Layout: "horizontal",
	// 											Flex:   0,
	// 											Contents: []messaging_api.FlexComponentInterface{
	// 												messaging_api.FlexText{
	// 													Text:     "房型",
	// 													Size:     "sm",
	// 													Color:    "#555555",
	// 													Flex:     1,
	// 													Wrap:     false,
	// 													MaxLines: 0,
	// 													Scaling:  false,
	// 												}, messaging_api.FlexText{
	// 													Text:     "中山路套房A室中山路套房A室中山路套房A室",
	// 													Flex:     2,
	// 													Size:     "sm",
	// 													Align:    "end",
	// 													Wrap:     true,
	// 													MaxLines: 0,
	// 													Scaling:  false,
	// 													Weight:   "regular",
	// 												},
	// 											},
	// 										},
	// 										&messaging_api.FlexBox{
	// 											Layout: "horizontal",
	// 											Flex:   0,
	// 											Contents: []messaging_api.FlexComponentInterface{
	// 												messaging_api.FlexText{
	// 													Text:     "基本月租",
	// 													Size:     "sm",
	// 													Color:    "#555555",
	// 													Flex:     1,
	// 													Wrap:     false,
	// 													MaxLines: 0,
	// 													Scaling:  false,
	// 												}, messaging_api.FlexText{
	// 													Text:     "$9500",
	// 													Flex:     2,
	// 													Size:     "sm",
	// 													Align:    "end",
	// 													Wrap:     false,
	// 													MaxLines: 0,
	// 													Scaling:  false,
	// 													Weight:   "regular",
	// 												},
	// 											},
	// 										},
	// 										&messaging_api.FlexBox{
	// 											Layout: "horizontal",
	// 											Flex:   0,
	// 											Contents: []messaging_api.FlexComponentInterface{
	// 												messaging_api.FlexText{
	// 													Text:     "電費",
	// 													Size:     "sm",
	// 													Color:    "#555555",
	// 													Flex:     1,
	// 													Wrap:     false,
	// 													MaxLines: 0,
	// 													Scaling:  false,
	// 												}, messaging_api.FlexText{
	// 													Text:     "140度 / $840",
	// 													Flex:     2,
	// 													Size:     "sm",
	// 													Align:    "end",
	// 													Wrap:     false,
	// 													MaxLines: 0,
	// 													Scaling:  false,
	// 													Weight:   "regular",
	// 												},
	// 											},
	// 										},
	// 										&messaging_api.FlexBox{
	// 											Layout: "horizontal",
	// 											Flex:   0,
	// 											Contents: []messaging_api.FlexComponentInterface{
	// 												messaging_api.FlexText{
	// 													Text:     "水費",
	// 													Size:     "sm",
	// 													Color:    "#555555",
	// 													Flex:     1,
	// 													Wrap:     false,
	// 													MaxLines: 0,
	// 													Scaling:  false,
	// 												}, messaging_api.FlexText{
	// 													Text:     "$100",
	// 													Flex:     2,
	// 													Size:     "sm",
	// 													Align:    "end",
	// 													Wrap:     false,
	// 													Scaling:  false,
	// 													MaxLines: 0,
	// 													Weight:   "regular",
	// 												},
	// 											},
	// 										},
	// 										messaging_api.FlexSeparator{
	// 											Margin: "md",
	// 										},
	// 										&messaging_api.FlexBox{
	// 											Layout:       "horizontal",
	// 											Flex:         0,
	// 											Margin:       "md",
	// 											PaddingAll:   "none",
	// 											CornerRadius: "none",
	// 											Contents: []messaging_api.FlexComponentInterface{
	// 												messaging_api.FlexText{
	// 													Text:     "總計",
	// 													Flex:     1,
	// 													Size:     "md",
	// 													Weight:   "regular",
	// 													Wrap:     false,
	// 													Scaling:  false,
	// 													MaxLines: 0,
	// 												}, messaging_api.FlexText{
	// 													Text:     "$10300",
	// 													Flex:     2,
	// 													Size:     "md",
	// 													Align:    "end",
	// 													Weight:   "regular",
	// 													Wrap:     true,
	// 													MaxLines: 0,
	// 													Scaling:  false,
	// 												},
	// 											},
	// 										},
	// 									},
	// 								},
	// 							},
	// 						},
	// 						Styles: &messaging_api.FlexBubbleStyles{
	// 							Footer: &messaging_api.FlexBlockStyle{
	// 								Separator: true,
	// 							},
	// 						},
	// 					}

	// 					tempFlexMessage := messaging_api.FlexMessage{}
	// 					tempFlexMessage.AltText = "這是個altText" + uID
	// 					tempFlexMessage.Contents = tempFlexBubble

	// 					//jsonBytes, err := json.Marshal(tempFlexBubble)
	// 					if err != nil {
	// 						log.Println("Error marshaling JSON:", err)
	// 					} else {
	// 						// log.Println("開始印出JSON : ", string(jsonBytes))
	// 					}

	// 					if _, err := bot.ReplyMessage(
	// 						&messaging_api.ReplyMessageRequest{
	// 							ReplyToken: e.ReplyToken,
	// 							Messages: []messaging_api.MessageInterface{
	// 								&tempFlexMessage,
	// 							},
	// 						},
	// 					); err != nil {
	// 						log.Print(err)
	// 					} else {
	// 						log.Println("Sent text reply.")
	// 					}

	// 					bot.PushMessage(
	// 						&messaging_api.PushMessageRequest{
	// 							To: "Ucc4721d41e54453d227d7f2ceec046b1", //Derrick的UID
	// 							//To: "U57b313b441f3b2c02d6f28890f242e96", //Yoyo的UID
	// 							Messages: []messaging_api.MessageInterface{
	// 								&tempFlexMessage,
	// 							},
	// 						},
	// 						"", // x-line-retry-key
	// 					)
	// 				} else if message.Text == "測試PushMessage" {
	// 					bot.PushMessage(
	// 						&messaging_api.PushMessageRequest{
	// 							To: "U57b313b441f3b2c02d6f28890f242e96",
	// 							Messages: []messaging_api.MessageInterface{
	// 								messaging_api.TextMessage{
	// 									Text: "這是個測試PushMessage!",
	// 								},
	// 							},
	// 						},
	// 						"", // x-line-retry-key
	// 					)
	// 				} else {
	// 					log.Println("進入繳款通知判斷!")
	// 					after10days := time.Now().AddDate(0, 0, 10)
	// 					deadline := after10days.Format("2006/01/02 15:04")

	// 					tempFlexBubble := messaging_api.FlexBubble{
	// 						Header: &messaging_api.FlexBox{
	// 							Layout:          "vertical",
	// 							Flex:            0,
	// 							BackgroundColor: "#998A82",
	// 							Contents: []messaging_api.FlexComponentInterface{
	// 								&messaging_api.FlexImage{
	// 									Url:          "https://i.imgur.com/20QxPnd.jpg",
	// 									Position:     "absolute",
	// 									AspectMode:   "cover",
	// 									Size:         "full",
	// 									OffsetStart:  "none",
	// 									OffsetBottom: "none",
	// 									AspectRatio:  "3:2",
	// 									OffsetEnd:    "none",
	// 									OffsetTop:    "none",
	// 								},
	// 								&messaging_api.FlexBox{
	// 									Layout: "vertical",
	// 									Contents: []messaging_api.FlexComponentInterface{
	// 										messaging_api.FlexText{
	// 											Text:     "OO租屋",
	// 											Flex:     0,
	// 											Size:     "sm",
	// 											Color:    "#ffffff",
	// 											Weight:   "bold",
	// 											Wrap:     true,
	// 											MaxLines: 0,
	// 											Scaling:  false,
	// 										},
	// 										messaging_api.FlexText{
	// 											Flex:     0,
	// 											Text:     "繳款通知",
	// 											Size:     "xxl",
	// 											Color:    "#ffffff",
	// 											Weight:   "bold",
	// 											Style:    "normal",
	// 											Margin:   "md",
	// 											Wrap:     true,
	// 											MaxLines: 0,
	// 											Scaling:  false,
	// 										},
	// 										messaging_api.FlexText{
	// 											Flex:     0,
	// 											Text:     "2023年11月(第六期)",
	// 											Size:     "sm",
	// 											Color:    "#ffffff",
	// 											Margin:   "xs",
	// 											Wrap:     true,
	// 											MaxLines: 0,
	// 											Scaling:  false,
	// 										},
	// 									},
	// 								},
	// 							},
	// 						},
	// 						Body: &messaging_api.FlexBox{
	// 							Layout: "vertical",
	// 							Flex:   0,
	// 							Contents: []messaging_api.FlexComponentInterface{
	// 								&messaging_api.FlexBox{
	// 									Layout:  "vertical",
	// 									Flex:    0,
	// 									Spacing: "sm",
	// 									Contents: []messaging_api.FlexComponentInterface{
	// 										&messaging_api.FlexBox{
	// 											Layout: "horizontal",
	// 											Flex:   0,
	// 											Contents: []messaging_api.FlexComponentInterface{
	// 												messaging_api.FlexText{
	// 													Text:     "房型",
	// 													Size:     "sm",
	// 													Color:    "#999999",
	// 													Flex:     1,
	// 													Wrap:     false,
	// 													Scaling:  false,
	// 													MaxLines: 0,
	// 												}, messaging_api.FlexText{
	// 													Text:     "中山路套房A室中山路套房A室中山路套房A室",
	// 													Flex:     2,
	// 													Size:     "sm",
	// 													Align:    "end",
	// 													Wrap:     true,
	// 													MaxLines: 0,
	// 													Scaling:  false,
	// 													Color:    "#222222",
	// 												},
	// 											},
	// 										},
	// 										&messaging_api.FlexBox{
	// 											Layout: "horizontal",
	// 											Flex:   0,
	// 											Contents: []messaging_api.FlexComponentInterface{
	// 												messaging_api.FlexText{
	// 													Text:     "基本月租",
	// 													Flex:     1,
	// 													Size:     "sm",
	// 													Color:    "#999999",
	// 													Wrap:     false,
	// 													MaxLines: 0,
	// 													Scaling:  false,
	// 												}, messaging_api.FlexText{
	// 													Text:     "$9500",
	// 													Flex:     2,
	// 													Size:     "sm",
	// 													Align:    "end",
	// 													Wrap:     false,
	// 													MaxLines: 0,
	// 													Scaling:  false,
	// 													Color:    "#222222",
	// 												},
	// 											},
	// 										},
	// 										&messaging_api.FlexBox{
	// 											Layout: "horizontal",
	// 											Flex:   0,
	// 											Contents: []messaging_api.FlexComponentInterface{
	// 												messaging_api.FlexText{
	// 													Text:     "電費",
	// 													Flex:     1,
	// 													Size:     "sm",
	// 													Color:    "#999999",
	// 													Wrap:     false,
	// 													MaxLines: 0,
	// 													Scaling:  false,
	// 												}, messaging_api.FlexText{
	// 													Text:     "140度 / $840",
	// 													Flex:     2,
	// 													Size:     "sm",
	// 													Align:    "end",
	// 													Wrap:     false,
	// 													MaxLines: 0,
	// 													Scaling:  false,
	// 													Color:    "#222222",
	// 												},
	// 											},
	// 										},
	// 										&messaging_api.FlexBox{
	// 											Layout: "horizontal",
	// 											Flex:   0,
	// 											Contents: []messaging_api.FlexComponentInterface{
	// 												messaging_api.FlexText{
	// 													Text:     "水費",
	// 													Flex:     1,
	// 													Size:     "sm",
	// 													Color:    "#999999",
	// 													Wrap:     false,
	// 													MaxLines: 0,
	// 													Scaling:  false,
	// 												}, messaging_api.FlexText{
	// 													Text:     "$700",
	// 													Flex:     2,
	// 													Size:     "sm",
	// 													Align:    "end",
	// 													Wrap:     false,
	// 													MaxLines: 0,
	// 													Scaling:  false,
	// 													Color:    "#222222",
	// 												},
	// 											},
	// 										},
	// 										&messaging_api.FlexBox{
	// 											Layout:          "vertical",
	// 											Flex:            0,
	// 											Margin:          "lg",
	// 											BackgroundColor: "#FEF3F2",
	// 											PaddingAll:      "md",
	// 											CornerRadius:    "md",
	// 											Contents: []messaging_api.FlexComponentInterface{
	// 												&messaging_api.FlexBox{
	// 													Layout: "horizontal",
	// 													Flex:   0,
	// 													Contents: []messaging_api.FlexComponentInterface{
	// 														messaging_api.FlexText{
	// 															Text:     "總計",
	// 															Flex:     1,
	// 															Size:     "md",
	// 															Color:    "#EB4D3D",
	// 															Weight:   "bold",
	// 															Wrap:     true,
	// 															MaxLines: 0,
	// 															Scaling:  false,
	// 														}, messaging_api.FlexText{
	// 															Text:     "$" + message.Text,
	// 															Flex:     2,
	// 															Size:     "md",
	// 															Align:    "end",
	// 															Color:    "#EB4D3D",
	// 															Wrap:     true,
	// 															MaxLines: 0,
	// 															Scaling:  false,
	// 															Weight:   "bold",
	// 														},
	// 													},
	// 												},
	// 											},
	// 										},
	// 										&messaging_api.FlexBox{
	// 											Layout:       "vertical",
	// 											Flex:         0,
	// 											Margin:       "md",
	// 											CornerRadius: "xl",
	// 											Contents: []messaging_api.FlexComponentInterface{
	// 												&messaging_api.FlexBox{
	// 													Layout:         "horizontal",
	// 													Flex:           0,
	// 													JustifyContent: "center",
	// 													Contents: []messaging_api.FlexComponentInterface{
	// 														messaging_api.FlexText{
	// 															Text:     fmt.Sprintf("請於%s前完成繳款", deadline),
	// 															Flex:     0,
	// 															Size:     "xs",
	// 															Color:    "#EB4D3D",
	// 															Weight:   "regular",
	// 															Wrap:     true,
	// 															MaxLines: 0,
	// 															Scaling:  false,
	// 														},
	// 													},
	// 												},
	// 											},
	// 										},
	// 									},
	// 								},
	// 								&messaging_api.FlexSeparator{
	// 									Margin: "md",
	// 								},
	// 								&messaging_api.FlexBox{
	// 									Layout:  "vertical",
	// 									Flex:    0,
	// 									Spacing: "sm",
	// 									Margin:  "md",
	// 									Contents: []messaging_api.FlexComponentInterface{
	// 										messaging_api.FlexText{
	// 											Text:     "匯款資訊",
	// 											Flex:     0,
	// 											Size:     "sm",
	// 											Color:    "#999999",
	// 											Wrap:     false,
	// 											MaxLines: 0,
	// 											Scaling:  false,
	// 										},
	// 										&messaging_api.FlexBox{
	// 											Layout: "vertical",
	// 											Flex:   0,
	// 											Contents: []messaging_api.FlexComponentInterface{
	// 												messaging_api.FlexText{
	// 													Text:     "陳某某",
	// 													Flex:     0,
	// 													Size:     "sm",
	// 													Align:    "start",
	// 													Wrap:     false,
	// 													MaxLines: 0,
	// 													Scaling:  false,
	// 													Weight:   "regular",
	// 													Color:    "#222222",
	// 												}, messaging_api.FlexText{
	// 													Text:     "台新銀行 812-28881006666588",
	// 													Flex:     0,
	// 													Size:     "sm",
	// 													Wrap:     true,
	// 													MaxLines: 0,
	// 													Scaling:  false,
	// 													Weight:   "regular",
	// 													Color:    "#222222",
	// 												},
	// 											},
	// 										},
	// 									},
	// 								},
	// 							},
	// 						},
	// 						Styles: &messaging_api.FlexBubbleStyles{
	// 							Footer: &messaging_api.FlexBlockStyle{
	// 								Separator: true,
	// 							},
	// 						},
	// 					}

	// 					tempFlexMessage := messaging_api.FlexMessage{}
	// 					tempFlexMessage.AltText = "這是個altText" + uID
	// 					tempFlexMessage.Contents = tempFlexBubble

	// 					// jsonBytes, err := json.Marshal(tempFlexBubble)
	// 					if err != nil {
	// 						log.Println("Error marshaling JSON:", err)
	// 					} else {
	// 						// log.Println("開始印出JSON : ", string(jsonBytes))
	// 					}

	// 					if _, err := bot.ReplyMessage(
	// 						&messaging_api.ReplyMessageRequest{
	// 							ReplyToken: e.ReplyToken,
	// 							Messages: []messaging_api.MessageInterface{
	// 								&tempFlexMessage,
	// 							},
	// 						},
	// 					); err != nil {
	// 						log.Print(err)
	// 					} else {
	// 						log.Println("Sent text reply.")
	// 					}

	// 					bot.PushMessage(
	// 						&messaging_api.PushMessageRequest{
	// 							To: "Ucc4721d41e54453d227d7f2ceec046b1", //Derrick的UID
	// 							//To: "U57b313b441f3b2c02d6f28890f242e96", //Yoyo的UID
	// 							Messages: []messaging_api.MessageInterface{
	// 								&tempFlexMessage,
	// 							},
	// 						},
	// 						"", // x-line-retry-key
	// 					)
	// 				}
	// 			case webhook.StickerMessageContent:
	// 				replyMessage := fmt.Sprintf(
	// 					"sticker id is %s, stickerResourceType is %s", message.StickerId, message.StickerResourceType)
	// 				if _, err = bot.ReplyMessage(
	// 					&messaging_api.ReplyMessageRequest{
	// 						ReplyToken: e.ReplyToken,
	// 						Messages: []messaging_api.MessageInterface{
	// 							messaging_api.TextMessage{
	// 								Text: replyMessage,
	// 							},
	// 						},
	// 					}); err != nil {
	// 					log.Print(err)
	// 				} else {
	// 					log.Println("Sent sticker reply.")
	// 				}
	// 			default:
	// 				log.Printf("Unsupported message content: %T\n", e.Message)
	// 			}
	// 		default:
	// 			log.Printf("Unsupported message: %T\n", event)
	// 		}
	// 	}
	// })

	router.POST("/linebot/callback", func(c *gin.Context) {
		// 驗證並解析 Webhook
		cb, err := webhook.ParseRequest(channelSecret, c.Request)
		if err != nil {
			c.AbortWithStatus(400)
			return
		}

		for _, event := range cb.Events {
			// 只處理文字訊息
			msgEvt, ok := event.(webhook.MessageEvent)
			if !ok {
				continue
			}
			// 將 textMsg 換成 _ ，避免未使用錯誤
			if _, ok := msgEvt.Message.(webhook.TextMessageContent); !ok {
				continue
			}

			// 取得使用者 ID 並呼叫 Profile API 取得名稱
			src, _ := msgEvt.Source.(webhook.UserSource)
			profile, err := bot.GetProfile(src.UserId)
			if err != nil {
				log.Printf("GetProfile error: %v", err)
				continue
			}

			profile, err = bot.GetProfile(src.UserId)
			if err != nil {
				log.Printf("取得使用者個人資料失敗: %v", err)
			} else {
				// 列印使用者 ID 與顯示名稱
				fmt.Printf("使用者 ID: %s, 名稱: %s\n", profile.UserId, profile.DisplayName)
			}

			// 回覆簡單文字
			replyText := fmt.Sprintf("您好: %s", profile.DisplayName)
			_, _ = bot.ReplyMessage(&messaging_api.ReplyMessageRequest{
				ReplyToken: msgEvt.ReplyToken,
				Messages:   []messaging_api.MessageInterface{messaging_api.TextMessage{Text: replyText}},
			})
		}

		c.Status(200)
	})

	router.POST("/linebot/definitePayment", func(c *gin.Context) {
		var req DefinitePaymentRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "缺少 or 格式錯誤: " + err.Error()})
			return
		}
		tempFlexBubble := messaging_api.FlexBubble{
			Header: &messaging_api.FlexBox{
				Layout:          "vertical",
				Flex:            0,
				BackgroundColor: "#5C8E55",
				Contents: []messaging_api.FlexComponentInterface{
					&messaging_api.FlexImage{
						Url:          "https://i.imgur.com/CvWgjoE.jpg",
						Position:     "absolute",
						Size:         "full",
						OffsetBottom: "none",
						OffsetStart:  "none",
						OffsetEnd:    "none",
						OffsetTop:    "none",
						AspectRatio:  "3:2",
						AspectMode:   "cover",
					},
					&messaging_api.FlexBox{
						Layout:   "vertical",
						Position: "relative",
						Contents: []messaging_api.FlexComponentInterface{
							messaging_api.FlexText{
								Text:     "OO租屋",
								Flex:     0,
								Color:    "#ffffff",
								Weight:   "bold",
								Size:     "sm",
								Wrap:     true,
								MaxLines: 0,
								Scaling:  false,
							},
							messaging_api.FlexText{
								Flex:     0,
								Text:     "確定繳款",
								Color:    "#ffffff",
								Weight:   "bold",
								Size:     "xxl",
								Margin:   "md",
								Style:    "normal",
								Wrap:     true,
								MaxLines: 0,
								Scaling:  false,
							},
							messaging_api.FlexText{
								Flex:     0,
								Text:     "2023年11月(第六期)",
								Color:    "#ffffff",
								Size:     "sm",
								Margin:   "xs",
								Wrap:     true,
								MaxLines: 0,
								Scaling:  false,
							},
						},
					},
				},
			},
			Body: &messaging_api.FlexBox{
				Layout: "vertical",
				Flex:   0,
				Contents: []messaging_api.FlexComponentInterface{
					&messaging_api.FlexBox{
						Layout:  "vertical",
						Flex:    0,
						Spacing: "sm",
						Contents: []messaging_api.FlexComponentInterface{
							&messaging_api.FlexBox{
								Layout: "horizontal",
								Flex:   0,
								Contents: []messaging_api.FlexComponentInterface{
									messaging_api.FlexText{
										Text:     "房型",
										Size:     "sm",
										Color:    "#555555",
										Flex:     1,
										Wrap:     false,
										MaxLines: 0,
										Scaling:  false,
									}, messaging_api.FlexText{
										Text:     "中山路套房A室中山路套房A室中山路套房A室",
										Flex:     2,
										Size:     "sm",
										Align:    "end",
										Wrap:     true,
										MaxLines: 0,
										Scaling:  false,
										Weight:   "regular",
									},
								},
							},
							&messaging_api.FlexBox{
								Layout: "horizontal",
								Flex:   0,
								Contents: []messaging_api.FlexComponentInterface{
									messaging_api.FlexText{
										Text:     "基本月租",
										Size:     "sm",
										Color:    "#555555",
										Flex:     1,
										Wrap:     false,
										MaxLines: 0,
										Scaling:  false,
									}, messaging_api.FlexText{
										Text:     "$9500",
										Flex:     2,
										Size:     "sm",
										Align:    "end",
										Wrap:     false,
										MaxLines: 0,
										Scaling:  false,
										Weight:   "regular",
									},
								},
							},
							&messaging_api.FlexBox{
								Layout: "horizontal",
								Flex:   0,
								Contents: []messaging_api.FlexComponentInterface{
									messaging_api.FlexText{
										Text:     "電費",
										Size:     "sm",
										Color:    "#555555",
										Flex:     1,
										Wrap:     false,
										MaxLines: 0,
										Scaling:  false,
									}, messaging_api.FlexText{
										Text:     "140度 / $840",
										Flex:     2,
										Size:     "sm",
										Align:    "end",
										Wrap:     false,
										MaxLines: 0,
										Scaling:  false,
										Weight:   "regular",
									},
								},
							},
							&messaging_api.FlexBox{
								Layout: "horizontal",
								Flex:   0,
								Contents: []messaging_api.FlexComponentInterface{
									messaging_api.FlexText{
										Text:     "水費",
										Size:     "sm",
										Color:    "#555555",
										Flex:     1,
										Wrap:     false,
										MaxLines: 0,
										Scaling:  false,
									}, messaging_api.FlexText{
										Text:     "$100",
										Flex:     2,
										Size:     "sm",
										Align:    "end",
										Wrap:     false,
										Scaling:  false,
										MaxLines: 0,
										Weight:   "regular",
									},
								},
							},
							messaging_api.FlexSeparator{
								Margin: "md",
							},
							&messaging_api.FlexBox{
								Layout:       "horizontal",
								Flex:         0,
								Margin:       "md",
								PaddingAll:   "none",
								CornerRadius: "none",
								Contents: []messaging_api.FlexComponentInterface{
									messaging_api.FlexText{
										Text:     "總計",
										Flex:     1,
										Size:     "md",
										Weight:   "regular",
										Wrap:     false,
										Scaling:  false,
										MaxLines: 0,
									}, messaging_api.FlexText{
										Text:     "$10300",
										Flex:     2,
										Size:     "md",
										Align:    "end",
										Weight:   "regular",
										Wrap:     true,
										MaxLines: 0,
										Scaling:  false,
									},
								},
							},
						},
					},
				},
			},
			Styles: &messaging_api.FlexBubbleStyles{
				Footer: &messaging_api.FlexBlockStyle{
					Separator: true,
				},
			},
		}
		tempFlexMessage := messaging_api.FlexMessage{}
		tempFlexMessage.AltText = "繳款成功通知"
		tempFlexMessage.Contents = tempFlexBubble

		bot.PushMessage(
			&messaging_api.PushMessageRequest{
				To: req.To[0],
				Messages: []messaging_api.MessageInterface{
					&tempFlexMessage,
				},
			},
			"", // x-line-retry-key
		)
	})

	router.POST("/linebot/paymentNotice", func(c *gin.Context) {
		after10days := time.Now().AddDate(0, 0, 10)
		deadline := after10days.Format("2006/01/02 15:04")

		var req DefinitePaymentRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "缺少 or 格式錯誤: " + err.Error()})
			return
		}

		tempFlexBubble := messaging_api.FlexBubble{
			Header: &messaging_api.FlexBox{
				Layout:          "vertical",
				Flex:            0,
				BackgroundColor: "#998A82",
				Contents: []messaging_api.FlexComponentInterface{
					&messaging_api.FlexImage{
						Url:          "https://i.imgur.com/20QxPnd.jpg",
						Position:     "absolute",
						AspectMode:   "cover",
						Size:         "full",
						OffsetStart:  "none",
						OffsetBottom: "none",
						AspectRatio:  "3:2",
						OffsetEnd:    "none",
						OffsetTop:    "none",
					},
					&messaging_api.FlexBox{
						Layout: "vertical",
						Contents: []messaging_api.FlexComponentInterface{
							messaging_api.FlexText{
								Text:     "OO租屋",
								Flex:     0,
								Size:     "sm",
								Color:    "#ffffff",
								Weight:   "bold",
								Wrap:     true,
								MaxLines: 0,
								Scaling:  false,
							},
							messaging_api.FlexText{
								Flex:     0,
								Text:     "繳款通知",
								Size:     "xxl",
								Color:    "#ffffff",
								Weight:   "bold",
								Style:    "normal",
								Margin:   "md",
								Wrap:     true,
								MaxLines: 0,
								Scaling:  false,
							},
							messaging_api.FlexText{
								Flex:     0,
								Text:     "2023年11月(第六期)",
								Size:     "sm",
								Color:    "#ffffff",
								Margin:   "xs",
								Wrap:     true,
								MaxLines: 0,
								Scaling:  false,
							},
						},
					},
				},
			},
			Body: &messaging_api.FlexBox{
				Layout: "vertical",
				Flex:   0,
				Contents: []messaging_api.FlexComponentInterface{
					&messaging_api.FlexBox{
						Layout:  "vertical",
						Flex:    0,
						Spacing: "sm",
						Contents: []messaging_api.FlexComponentInterface{
							&messaging_api.FlexBox{
								Layout: "horizontal",
								Flex:   0,
								Contents: []messaging_api.FlexComponentInterface{
									messaging_api.FlexText{
										Text:     "房型",
										Size:     "sm",
										Color:    "#999999",
										Flex:     1,
										Wrap:     false,
										Scaling:  false,
										MaxLines: 0,
									}, messaging_api.FlexText{
										Text:     "中山路套房A室中山路套房A室中山路套房A室",
										Flex:     2,
										Size:     "sm",
										Align:    "end",
										Wrap:     true,
										MaxLines: 0,
										Scaling:  false,
										Color:    "#222222",
									},
								},
							},
							&messaging_api.FlexBox{
								Layout: "horizontal",
								Flex:   0,
								Contents: []messaging_api.FlexComponentInterface{
									messaging_api.FlexText{
										Text:     "基本月租",
										Flex:     1,
										Size:     "sm",
										Color:    "#999999",
										Wrap:     false,
										MaxLines: 0,
										Scaling:  false,
									}, messaging_api.FlexText{
										Text:     "$9500",
										Flex:     2,
										Size:     "sm",
										Align:    "end",
										Wrap:     false,
										MaxLines: 0,
										Scaling:  false,
										Color:    "#222222",
									},
								},
							},
							&messaging_api.FlexBox{
								Layout: "horizontal",
								Flex:   0,
								Contents: []messaging_api.FlexComponentInterface{
									messaging_api.FlexText{
										Text:     "電費",
										Flex:     1,
										Size:     "sm",
										Color:    "#999999",
										Wrap:     false,
										MaxLines: 0,
										Scaling:  false,
									}, messaging_api.FlexText{
										Text:     "140度 / $840",
										Flex:     2,
										Size:     "sm",
										Align:    "end",
										Wrap:     false,
										MaxLines: 0,
										Scaling:  false,
										Color:    "#222222",
									},
								},
							},
							&messaging_api.FlexBox{
								Layout: "horizontal",
								Flex:   0,
								Contents: []messaging_api.FlexComponentInterface{
									messaging_api.FlexText{
										Text:     "水費",
										Flex:     1,
										Size:     "sm",
										Color:    "#999999",
										Wrap:     false,
										MaxLines: 0,
										Scaling:  false,
									}, messaging_api.FlexText{
										Text:     "$700",
										Flex:     2,
										Size:     "sm",
										Align:    "end",
										Wrap:     false,
										MaxLines: 0,
										Scaling:  false,
										Color:    "#222222",
									},
								},
							},
							&messaging_api.FlexBox{
								Layout:          "vertical",
								Flex:            0,
								Margin:          "lg",
								BackgroundColor: "#FEF3F2",
								PaddingAll:      "md",
								CornerRadius:    "md",
								Contents: []messaging_api.FlexComponentInterface{
									&messaging_api.FlexBox{
										Layout: "horizontal",
										Flex:   0,
										Contents: []messaging_api.FlexComponentInterface{
											messaging_api.FlexText{
												Text:     "總計",
												Flex:     1,
												Size:     "md",
												Color:    "#EB4D3D",
												Weight:   "bold",
												Wrap:     true,
												MaxLines: 0,
												Scaling:  false,
											}, messaging_api.FlexText{
												Text:     "$",
												Flex:     2,
												Size:     "md",
												Align:    "end",
												Color:    "#EB4D3D",
												Wrap:     true,
												MaxLines: 0,
												Scaling:  false,
												Weight:   "bold",
											},
										},
									},
								},
							},
							&messaging_api.FlexBox{
								Layout:       "vertical",
								Flex:         0,
								Margin:       "md",
								CornerRadius: "xl",
								Contents: []messaging_api.FlexComponentInterface{
									&messaging_api.FlexBox{
										Layout:         "horizontal",
										Flex:           0,
										JustifyContent: "center",
										Contents: []messaging_api.FlexComponentInterface{
											messaging_api.FlexText{
												Text:     fmt.Sprintf("請於%s前完成繳款", deadline),
												Flex:     0,
												Size:     "xs",
												Color:    "#EB4D3D",
												Weight:   "regular",
												Wrap:     true,
												MaxLines: 0,
												Scaling:  false,
											},
										},
									},
								},
							},
						},
					},
					&messaging_api.FlexSeparator{
						Margin: "md",
					},
					&messaging_api.FlexBox{
						Layout:  "vertical",
						Flex:    0,
						Spacing: "sm",
						Margin:  "md",
						Contents: []messaging_api.FlexComponentInterface{
							messaging_api.FlexText{
								Text:     "匯款資訊",
								Flex:     0,
								Size:     "sm",
								Color:    "#999999",
								Wrap:     false,
								MaxLines: 0,
								Scaling:  false,
							},
							&messaging_api.FlexBox{
								Layout: "vertical",
								Flex:   0,
								Contents: []messaging_api.FlexComponentInterface{
									messaging_api.FlexText{
										Text:     "陳某某",
										Flex:     0,
										Size:     "sm",
										Align:    "start",
										Wrap:     false,
										MaxLines: 0,
										Scaling:  false,
										Weight:   "regular",
										Color:    "#222222",
									}, messaging_api.FlexText{
										Text:     "台新銀行 812-28881006666588",
										Flex:     0,
										Size:     "sm",
										Wrap:     true,
										MaxLines: 0,
										Scaling:  false,
										Weight:   "regular",
										Color:    "#222222",
									},
								},
							},
						},
					},
				},
			},
			Styles: &messaging_api.FlexBubbleStyles{
				Footer: &messaging_api.FlexBlockStyle{
					Separator: true,
				},
			},
		}
		tempFlexMessage := messaging_api.FlexMessage{}
		tempFlexMessage.AltText = "繳款通知"
		tempFlexMessage.Contents = tempFlexBubble

		bot.PushMessage(
			&messaging_api.PushMessageRequest{
				To: req.To[0],
				Messages: []messaging_api.MessageInterface{
					&tempFlexMessage,
				},
			},
			"", // x-line-retry-key
		)
	})

	// 健康檢查端點
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 啟動伺服器
	port := os.Getenv("LINEBOT_PORT")
	if port == "" {
		port = "8082" // 預設使用 8082，避免與 customer (8081) 衝突
	}
	log.Printf("LINE Bot 服務監聽在 port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Error starting the server: ", err)
	}
}
