package handlers

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"lightpay-backend/internal/application/dto"
	"lightpay-backend/internal/domain/repositories"
	"log"
	"math"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

// FileUploadHandler 處理檔案上傳相關操作
type FileUploadHandler struct {
	baseDir       string                    // 儲存目錄
	publicBaseURL string                    // 公開存取URL
	maxUploadSize int64                     // 最大上傳大小
	maxFileCount  int                       // 最大檔案數量
	maxFileSizeMB int64                     // 單檔最大大小(MB)
	dbrepo        repositories.DatabaseRepo // 資料庫repository
}

// FileResult 檔案處理結果
type FileResult struct {
	Filename string                    `json:"filename"`
	Status   string                    `json:"status"` // "success", "partial", "failed" 或 "error"
	Message  string                    `json:"message"`
	Items    []dto.ApplicationExcelRow `json:"items,omitempty"`
}

// NewFileUploadHandler 創建檔案上傳處理器
func NewFileUploadHandler(baseDir, publicBaseURL string, dbrepo repositories.DatabaseRepo) *FileUploadHandler {
	return &FileUploadHandler{
		baseDir:       baseDir,
		publicBaseURL: publicBaseURL,
		maxUploadSize: 10 << 20, // 10MB
		maxFileCount:  10,
		maxFileSizeMB: 5,
		dbrepo:        dbrepo,
	}
}

// MultiUploadResult 多檔案上傳結果
type MultiUploadResult struct {
	URLs   []string `json:"urls"`
	Errors []string `json:"errors,omitempty"`
}

// ExcelRecord Excel 解析記錄
type ExcelRecord struct {
	// 撥款相關欄位
	CMRF                  string `json:"cmrf"`                    // 動保費
	NetDisbursementAmount string `json:"net_disbursement_amount"` // 內扣金額
	CompanyRevenue        string `json:"company_revenue"`         // 公司收入
	ChannelCommission     string `json:"channel_commission"`      // 通路獎金
	Payee1                string `json:"payee1"`                  // 受款人1
	RemittanceAmount1     string `json:"remittance_amount1"`      // 匯款金額1
	RemittanceDate1       string `json:"remittance_date1"`        // 匯款日期1
	Payee2                string `json:"payee2"`                  // 受款人2
	RemittanceAmount2     string `json:"remittance_amount2"`      // 匯款金額2
	RemittanceDate2       string `json:"remittance_date2"`        // 匯款日期2
	CaseStatus            string `json:"case_status"`             // 案件狀態
	// 基本資料欄位
	ApproveDate      string `json:"approve_date"`       // 進件日期
	StaffName        string `json:"staff_name"`         // 負責行政人員
	SalesName        string `json:"sales_name"`         // 所屬業務
	DepartmentName   string `json:"department_name"`    // 所屬部門
	DisbursementDate string `json:"disbursement_date"`  // 撥款日期
	CaseSerialNumber string `json:"case_serial_number"` // 案件編號
	ProjectName      string `json:"project_name"`       // 專案別
	LoanAmount       string `json:"loan_amount"`        // 申貸金額(萬)
	LoanTerm         string `json:"loan_term"`          // 申貸期數
	Name             string `json:"name"`               // 車主姓名
	NationalIDNumber string `json:"national_id_number"` // 身分證字號
	PhoneNumber      string `json:"phone_number"`       // 車主手機
	Birthday         string `json:"birthday"`           // 車主生日
	InterestRate     string `json:"interest_rate"`      // 利率
	Guarantor1Name   string `json:"guarantor1_name"`    // 保人1名字
	Guarantor1Phone  string `json:"guarantor1_phone"`   // 保人1電話
	Guarantor2Name   string `json:"guarantor2_name"`    // 保人2名字
	Guarantor2Phone  string `json:"guarantor2_phone"`   // 保人2電話
	Guarantor3Name   string `json:"guarantor3_name"`    // 保人3名字
	Guarantor3Phone  string `json:"guarantor3_phone"`   // 保人3電話
	Guarantor4Name   string `json:"guarantor4_name"`    // 保人4名字
	Guarantor4Phone  string `json:"guarantor4_phone"`   // 保人4電話
	Contact1Name     string `json:"contact1_name"`      // 聯絡人姓名1
	Contact1Phone    string `json:"contact1_phone"`     // 聯絡人電話1
	Contact2Name     string `json:"contact2_name"`      // 聯絡人姓名2
	Contact2Phone    string `json:"contact2_phone"`     // 聯絡人電話2
	Contact3Name     string `json:"contact3_name"`      // 聯絡人姓名3
	Contact3Phone    string `json:"contact3_phone"`     // 聯絡人電話3
	Contact4Name     string `json:"contact4_name"`      // 聯絡人姓名4
	Contact4Phone    string `json:"contact4_phone"`     // 聯絡人電話4
	Status           int    `json:"status"`             // 0: 正常, 1: 錯誤
}

// headerMap Excel 中文欄位到英文欄位的映射 (對齊 singda-backend)
var headerMap = map[string]string{
	// 撥款相關欄位
	"動保費":     "cmrf",
	"內扣金額":    "net_disbursement_amount",
	"公司收入":    "company_revenue",
	"通路獎金":    "channel_commission",
	"受款人1":    "payee1",
	"匯款金額1":   "remittance_amount1",
	"匯款日期1":   "remittance_date1",
	"受款人2":    "payee2",
	"匯款金額2":   "remittance_amount2",
	"匯款日期2":   "remittance_date2",
	"案件狀態":    "case_status",
	"進件日期":    "approve_date",
	"負責行政人員":  "staff_name",
	"所屬業務":    "sales_name",
	"所屬部門":    "department_name",
	"撥款日期":    "disbursement_date",
	"案件編號":    "case_serial_number",
	"專案別":     "project_name",
	"申貸金額(萬)": "loan_amount",
	"申貸期數":    "loan_term",
	"車主姓名":    "name",
	"身分證字號":   "national_id_number",
	"車主手機":    "phone_number",
	"車主生日":    "birthday",
	"利率":      "interest_rate",
	"保人1名字":   "guarantor1_name",
	"保人1電話":   "guarantor1_phone",
	"保人2名字":   "guarantor2_name",
	"保人2電話":   "guarantor2_phone",
	"保人3名字":   "guarantor3_name",
	"保人3電話":   "guarantor3_phone",
	"保人4名字":   "guarantor4_name",
	"保人4電話":   "guarantor4_phone",
	"聯絡人姓名1":  "contact1_name",
	"聯絡人電話1":  "contact1_phone",
	"聯絡人姓名2":  "contact2_name",
	"聯絡人電話2":  "contact2_phone",
	"聯絡人姓名3":  "contact3_name",
	"聯絡人電話3":  "contact3_phone",
	"聯絡人姓名4":  "contact4_name",
	"聯絡人電話4":  "contact4_phone",
}

// UploadImage 上傳圖片
// @Summary 上傳圖片
// @Tags Upload
// @Accept multipart/form-data
// @Produce json
// @Param files formData file true "圖片檔案"
// @Success 200 {object} MultiUploadResult
// @Router /upload-image [post]
func (h *FileUploadHandler) UploadImage(c *gin.Context) {
	// 確保目錄存在
	if err := os.MkdirAll(h.baseDir, 0o755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "建立儲存目錄失敗: " + err.Error(),
		})
		return
	}

	// 限制 multipart 緩衝（8MiB）
	if err := c.Request.ParseMultipartForm(8 << 20); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "解析表單失敗: " + err.Error(),
		})
		return
	}

	form := c.Request.MultipartForm
	files := form.File["files"]

	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "未收到任何檔案（欄位名應為 files）",
		})
		return
	}

	if len(files) > h.maxFileCount {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("檔案數量過多（%d），最多允許 %d 個", len(files), h.maxFileCount),
		})
		return
	}

	var urls []string
	var errs []string

	for i, fh := range files {
		log.Printf("處理檔案 %d: %s\n", i+1, fh.Filename)

		// 尺寸限制
		maxSize := h.maxFileSizeMB << 20
		if fh.Size > maxSize {
			errs = append(errs, fmt.Sprintf("檔案 %s 太大(>%dMB)", fh.Filename, h.maxFileSizeMB))
			continue
		}

		file, err := fh.Open()
		if err != nil {
			errs = append(errs, fmt.Sprintf("開啟檔案 %s 失敗: %v", fh.Filename, err))
			continue
		}

		// 讀到記憶體做 content-type 檢查
		buf := bytes.NewBuffer(nil)
		if _, err := io.Copy(buf, file); err != nil {
			file.Close()
			errs = append(errs, fmt.Sprintf("讀取檔案 %s 失敗: %v", fh.Filename, err))
			continue
		}
		file.Close()
		bts := buf.Bytes()

		ct := http.DetectContentType(bts)
		if !isImageContentType(ct) {
			errs = append(errs, fmt.Sprintf("檔案 %s 非圖片格式(%s)", fh.Filename, ct))
			continue
		}

		// 產生安全檔名
		name := safeFileName(fh.Filename)
		dstPath := filepath.Join(h.baseDir, name)

		// 防止路徑穿越攻擊
		if !strings.HasPrefix(dstPath, h.baseDir) {
			errs = append(errs, "不合法的目的路徑")
			continue
		}

		// 寫檔
		if err := os.WriteFile(dstPath, bts, 0o644); err != nil {
			errs = append(errs, fmt.Sprintf("儲存檔案 %s 失敗: %v", fh.Filename, err))
			continue
		}

		urls = append(urls, fmt.Sprintf("%s/%s", strings.TrimRight(h.publicBaseURL, "/"), name))
	}

	res := MultiUploadResult{URLs: urls, Errors: errs}

	if len(urls) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "所有檔案上傳失敗",
			"details": errs,
		})
		return
	}

	if len(errs) > 0 {
		c.JSON(http.StatusPartialContent, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

// ParseExcel 解析 Excel 檔案
// @Summary 解析 Excel 檔案
// @Tags Upload
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Excel 檔案"
// @Success 200 {array} ExcelRecord
// @Router /upload-excel [post]
func (h *FileUploadHandler) ParseExcel(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.maxUploadSize)

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "取得檔案失敗: " + err.Error(),
		})
		return
	}

	fReader, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "無法開啟檔案: " + err.Error(),
		})
		return
	}
	defer fReader.Close()

	f, err := excelize.OpenReader(fReader)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "解析 Excel 失敗: " + err.Error(),
		})
		return
	}
	defer f.Close()

	// 取得所有列
	rows, err := f.GetRows(f.GetSheetName(0))
	if err != nil || len(rows) < 4 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "無法讀取到第四列標題",
		})
		return
	}

	// DEBUG: 印出前10行
	log.Println("=== DEBUG: Excel A1~A10 ===")
	for i := 0; i < 10 && i < len(rows); i++ {
		log.Printf("第%d行: %v\n", i+1, rows[i])
	}
	log.Println("========================")

	// 第4行是標題行（索引3）- 對齊 singda-backend
	titleRow := rows[3]
	log.Println("=== 標題列 DEBUG ===")
	for i, title := range titleRow {
		log.Printf("欄位 %d: '%s'\n", i, title)
	}
	log.Println("==================")

	keys := make([]string, len(titleRow))
	for i, zh := range titleRow {
		zh = strings.TrimSpace(zh)
		if eng, ok := headerMap[zh]; ok {
			keys[i] = eng
			log.Printf("映射成功: '%s' -> '%s' (索引 %d)\n", zh, eng, i)
		} else {
			log.Printf("未找到映射: '%s' (索引 %d)\n", zh, i)
		}
	}

	var results []ExcelRecord
	// 從第5行開始是資料（索引4）
	for _, row := range rows[4:] {
		rec := ExcelRecord{}

		// 填值：所有欄位以 cell 字串賦值（空的即 ""）
		for j, cell := range row {
			if j >= len(keys) {
				break
			}

			switch keys[j] {
			// 撥款相關欄位
			case "cmrf":
				rec.CMRF = cell
			case "net_disbursement_amount":
				rec.NetDisbursementAmount = cell
			case "company_revenue":
				rec.CompanyRevenue = cell
			case "channel_commission":
				rec.ChannelCommission = cell
			case "payee1":
				rec.Payee1 = cell
			case "remittance_amount1":
				rec.RemittanceAmount1 = cell
			case "remittance_date1":
				rec.RemittanceDate1 = cell
			case "payee2":
				rec.Payee2 = cell
			case "remittance_amount2":
				rec.RemittanceAmount2 = cell
			case "remittance_date2":
				rec.RemittanceDate2 = cell
			case "case_status":
				rec.CaseStatus = cell
			// 基本資料欄位
			case "approve_date":
				rec.ApproveDate = cell
			case "staff_name":
				rec.StaffName = cell
			case "sales_name":
				rec.SalesName = cell
			case "department_name":
				rec.DepartmentName = cell
			case "disbursement_date":
				rec.DisbursementDate = cell
			case "case_serial_number":
				rec.CaseSerialNumber = cell
			case "project_name":
				rec.ProjectName = cell
			case "loan_amount":
				rec.LoanAmount = cell
			case "loan_term":
				rec.LoanTerm = cell
			case "interest_rate":
				rec.InterestRate = cell
			case "name":
				rec.Name = cell
			case "national_id_number":
				rec.NationalIDNumber = cell
			case "phone_number":
				rec.PhoneNumber = cell
			case "birthday":
				rec.Birthday = cell
			case "guarantor1_name":
				rec.Guarantor1Name = cell
			case "guarantor1_phone":
				rec.Guarantor1Phone = cell
			case "guarantor2_name":
				rec.Guarantor2Name = cell
			case "guarantor2_phone":
				rec.Guarantor2Phone = cell
			case "guarantor3_name":
				rec.Guarantor3Name = cell
			case "guarantor3_phone":
				rec.Guarantor3Phone = cell
			case "guarantor4_name":
				rec.Guarantor4Name = cell
			case "guarantor4_phone":
				rec.Guarantor4Phone = cell
			case "contact1_name":
				rec.Contact1Name = cell
			case "contact1_phone":
				rec.Contact1Phone = cell
			case "contact2_name":
				rec.Contact2Name = cell
			case "contact2_phone":
				rec.Contact2Phone = cell
			case "contact3_name":
				rec.Contact3Name = cell
			case "contact3_phone":
				rec.Contact3Phone = cell
			case "contact4_name":
				rec.Contact4Name = cell
			case "contact4_phone":
				rec.Contact4Phone = cell
			}
		}

		// 區分新舊案件驗證邏輯
		// - 新案件 (無 case_serial_number): 紅底欄位必填
		// - 舊案件 (有 case_serial_number): 紅底欄位可空,允許部分更新
		isOldCase := rec.CaseSerialNumber != ""

		if !isOldCase {
			// 新案件驗證: 必須有 national_id_number 和 project_name
			if rec.NationalIDNumber == "" || rec.ProjectName == "" {
				rec.Status = 1 // 錯誤：新案件缺少必填欄位
				log.Printf("[WARN] 新案件驗證失敗: 身份證=%s, 專案=%s\n", rec.NationalIDNumber, rec.ProjectName)
				results = append(results, rec)
				continue
			}
		} else {
			// 舊案件驗證: 只需要有 case_serial_number (允許紅底欄位為空)
			log.Printf("[INFO] 舊案件匯入: case_serial_number=%s (允許部分欄位為空)\n", rec.CaseSerialNumber)
		}

		// 設定初始狀態為成功
		rec.Status = 0

		// 查詢 Staff ID（根據 staff_name）
		var staffID *int
		if rec.StaffName != "" {
			staff, found, err := h.dbrepo.GetStaffByName(c.Request.Context(), rec.StaffName)
			if err != nil {
				log.Printf("查詢員工失敗: %v\n", err)
				rec.Status = 1
			} else if !found {
				log.Printf("找不到員工: %s\n", rec.StaffName)
				rec.StaffName = "" // 清空無效的員工名稱
			} else {
				staffID = &staff.ID
			}
		}

		// 查詢 Department ID（根據 department_name）
		var deptID *int
		if rec.DepartmentName != "" {
			dept, found, err := h.dbrepo.QueryDepartmentByName(c.Request.Context(), rec.DepartmentName)
			if err != nil {
				log.Printf("查詢部門失敗: %v\n", err)
				rec.Status = 1
			} else if !found {
				log.Printf("找不到部門: %s\n", rec.DepartmentName)
				rec.DepartmentName = "" // 清空無效的部門名稱
			} else {
				deptID = &dept.ID
			}
		}

		// 查詢 Project ID（根據 project_name）- 必填
		var projectID int
		project, found, err := h.dbrepo.GetProjectByName(c.Request.Context(), rec.ProjectName)
		if err != nil {
			log.Printf("查詢專案失敗: %v\n", err)
			rec.Status = 1
		} else if !found {
			log.Printf("找不到專案: %s\n", rec.ProjectName)
			rec.Status = 1
		} else {
			projectID = project.ID
		}

		// 如果查詢階段有錯誤,跳過創建
		if rec.Status != 0 {
			results = append(results, rec)
			continue
		}

		// Sales 必填: 查詢 Sales ID（根據 sales_name） - 優先於創建，若缺少或找不到則視為錯誤並跳過
		if rec.SalesName == "" {
			log.Printf("缺少業務名稱(sales_name), 無法建立案件: %s\n", rec.CaseSerialNumber)
			rec.Status = 1
			results = append(results, rec)
			continue
		}

		// 查詢 Sales ID（根據 sales_name） - 優先於創建，若找不到則視為錯誤並跳過
		var salesID *int
		if rec.SalesName != "" {
			sales, found, err := h.dbrepo.GetStaffByName(c.Request.Context(), rec.SalesName)
			if err != nil {
				log.Printf("查詢業務失敗: %v\n", err)
				rec.Status = 1
			}
			if !found {
				log.Printf("找不到業務: %s\n", rec.SalesName)
				// 將 sales_name 清空並視為錯誤，跳過此列 (避免 FK 1452)
				rec.SalesName = ""
				rec.Status = 1
			} else {
				salesID = &sales.ID
			}
		}

		// 如果查詢階段有錯誤(例如找不到業務),跳過創建
		if rec.Status != 0 {
			results = append(results, rec)
			continue
		}

		// 準備創建案件的請求
		createReq := &dto.CreateCaseForExcelRequest{
			CaseSerialNumber: &rec.CaseSerialNumber,
			StaffID:          staffID,
			DepartmentID:     0, // 如果 deptID 是 nil,使用 0
			SalesID:          salesID,
			ProjectID:        projectID,
			Customer: dto.CustomerForExcel{
				Name:             rec.Name,
				NationalIDNumber: rec.NationalIDNumber,
				IDType:           "1", // 預設為身分證
			},
		}

		// 設定部門ID (如果有)
		if deptID != nil {
			createReq.DepartmentID = *deptID
		}

		// 設定客戶電話和生日 (指標)
		if rec.PhoneNumber != "" {
			createReq.Customer.MobilePhone = &rec.PhoneNumber
		}
		if rec.Birthday != "" {
			createReq.Customer.BirthDate = &rec.Birthday
		}

		// 解析日期欄位
		if rec.DisbursementDate != "" {
			status := 0
			dateStr := parseDate(rec.DisbursementDate, &status)
			if status == 0 && dateStr != nil {
				createReq.DisbursementDate = dateStr
			}
		}
		if rec.ApproveDate != "" {
			status := 0
			dateStr := parseDate(rec.ApproveDate, &status)
			if status == 0 && dateStr != nil {
				createReq.ApproveDate = dateStr
			}
		}

		// 解析金額欄位
		if rec.LoanAmount != "" {
			status := 0
			createReq.LoanAmount = parseLoanAmountWan(rec.LoanAmount, &status)
		}
		if rec.LoanTerm != "" {
			status := 0
			createReq.LoanTerm = parseIntPtr(rec.LoanTerm, &status)
		}
		if rec.InterestRate != "" {
			status := 0
			createReq.InterestRate = parseInterestRate(rec.InterestRate, &status)
		}

		// 解析撥款相關金額
		if rec.CMRF != "" {
			createReq.CMRF = parseFloatPtr(rec.CMRF)
		}
		if rec.NetDisbursementAmount != "" {
			createReq.NetDisbursementAmount = parseFloatPtr(rec.NetDisbursementAmount)
		}
		if rec.CompanyRevenue != "" {
			createReq.CompanyRevenue = parseFloatPtr(rec.CompanyRevenue)
		}
		if rec.ChannelCommission != "" {
			createReq.ChannelCommission = parseFloatPtr(rec.ChannelCommission)
		}

		// 保證人資訊 (指標)
		if rec.Guarantor1Name != "" {
			createReq.Guarantor1Name = &rec.Guarantor1Name
		}
		if rec.Guarantor1Phone != "" {
			createReq.Guarantor1Phone = &rec.Guarantor1Phone
		}
		if rec.Guarantor2Name != "" {
			createReq.Guarantor2Name = &rec.Guarantor2Name
		}
		if rec.Guarantor2Phone != "" {
			createReq.Guarantor2Phone = &rec.Guarantor2Phone
		}
		if rec.Guarantor3Name != "" {
			createReq.Guarantor3Name = &rec.Guarantor3Name
		}
		if rec.Guarantor3Phone != "" {
			createReq.Guarantor3Phone = &rec.Guarantor3Phone
		}
		if rec.Guarantor4Name != "" {
			createReq.Guarantor4Name = &rec.Guarantor4Name
		}
		if rec.Guarantor4Phone != "" {
			createReq.Guarantor4Phone = &rec.Guarantor4Phone
		}

		// 聯絡人資訊 (指標)
		if rec.Contact1Name != "" {
			createReq.Contact1Name = &rec.Contact1Name
		}
		if rec.Contact1Phone != "" {
			createReq.Contact1Phone = &rec.Contact1Phone
		}
		if rec.Contact2Name != "" {
			createReq.Contact2Name = &rec.Contact2Name
		}
		if rec.Contact2Phone != "" {
			createReq.Contact2Phone = &rec.Contact2Phone
		}
		if rec.Contact3Name != "" {
			createReq.Contact3Name = &rec.Contact3Name
		}
		if rec.Contact3Phone != "" {
			createReq.Contact3Phone = &rec.Contact3Phone
		}
		if rec.Contact4Name != "" {
			createReq.Contact4Name = &rec.Contact4Name
		}
		if rec.Contact4Phone != "" {
			createReq.Contact4Phone = &rec.Contact4Phone
		}

		// 匯款資訊
		if rec.Payee1 != "" {
			createReq.Payee1 = &rec.Payee1
		}
		if rec.RemittanceAmount1 != "" {
			createReq.RemittanceAmount1 = parseFloatPtr(rec.RemittanceAmount1)
		}
		if rec.RemittanceDate1 != "" {
			status := 0
			dateStr := parseDate(rec.RemittanceDate1, &status)
			if status == 0 && dateStr != nil {
				createReq.RemittanceDate1 = dateStr
			}
		}
		if rec.Payee2 != "" {
			createReq.Payee2 = &rec.Payee2
		}
		if rec.RemittanceAmount2 != "" {
			createReq.RemittanceAmount2 = parseFloatPtr(rec.RemittanceAmount2)
		}
		if rec.RemittanceDate2 != "" {
			status := 0
			dateStr := parseDate(rec.RemittanceDate2, &status)
			if status == 0 && dateStr != nil {
				createReq.RemittanceDate2 = dateStr
			}
		}

		// 案件狀態 - 使用中文狀態轉換函式 (對齊 singda-backend)
		if rec.CaseStatus != "" {
			statusInt := caseStatusToInt(rec.CaseStatus)
			createReq.CaseStatus = &statusInt
			log.Printf("案件狀態轉換: '%s' -> %d\n", rec.CaseStatus, statusInt)
		}

		// 創建案件
		err = h.dbrepo.CreateCaseWithCustomerForExcel(c.Request.Context(), createReq)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate") {
				log.Printf("重複的案件編號: %s\n", rec.CaseSerialNumber)
				rec.Status = 2 // 重複
			} else {
				log.Printf("創建案件失敗: %v\n", err)
				rec.Status = 1 // 錯誤
			}
			results = append(results, rec)
			continue
		}

		log.Printf("成功創建案件: %s\n", rec.CaseSerialNumber)

		// 如果 case_status = 7 (已撥款),執行自動撥款並生成發票
		if createReq.CaseStatus != nil && *createReq.CaseStatus == 7 {
			log.Printf("案件狀態為已撥款(7),開始生成發票: %s\n", rec.CaseSerialNumber)

			// 先查詢剛創建的 case ID
			caseID, found, err := h.dbrepo.GetCaseIDByCaseSerial(c.Request.Context(), rec.CaseSerialNumber)
			if err != nil || !found {
				log.Printf("查詢案件ID失敗: %v\n", err)
				results = append(results, rec)
				continue
			}

			log.Printf("查詢到案件ID: %d\n", caseID)

			// 準備撥款請求
			disbursementReq := &dto.DisbursementRequest{}

			// 撥款日期
			if createReq.DisbursementDate != nil && *createReq.DisbursementDate != "" {
				disbursementReq.DisbursementDate = *createReq.DisbursementDate
			} else if createReq.ApproveDate != nil && *createReq.ApproveDate != "" {
				disbursementReq.DisbursementDate = *createReq.ApproveDate
			} else {
				now := time.Now().Format("2006-01-02")
				disbursementReq.DisbursementDate = now
			}

			// 填入其他必要欄位 (從 Excel 中已經有的資料)
			// 這些欄位如果為空則設為 0
			if createReq.NetDisbursementAmount != nil {
				disbursementReq.NetDisbursementAmt = *createReq.NetDisbursementAmount
			} else {
				disbursementReq.NetDisbursementAmt = 0
			}

			if createReq.CMRF != nil {
				disbursementReq.CMRF = *createReq.CMRF
			} else {
				disbursementReq.CMRF = 0
			}

			if createReq.ChannelCommission != nil {
				disbursementReq.ChannelCommission = *createReq.ChannelCommission
			} else {
				disbursementReq.ChannelCommission = 0
			}

			if createReq.CompanyRevenue != nil {
				disbursementReq.CompanyRevenue = *createReq.CompanyRevenue
			} else {
				disbursementReq.CompanyRevenue = 0
			}

			// 匯款資訊
			if createReq.Payee1 != nil {
				disbursementReq.Payee1 = *createReq.Payee1
			}
			if createReq.RemittanceAmount1 != nil {
				disbursementReq.RemittanceAmount1 = *createReq.RemittanceAmount1
			}
			if createReq.RemittanceDate1 != nil {
				disbursementReq.RemittanceDate1 = *createReq.RemittanceDate1
			}
			if createReq.Payee2 != nil {
				disbursementReq.Payee2 = *createReq.Payee2
			}
			if createReq.RemittanceAmount2 != nil {
				disbursementReq.RemittanceAmount2 = *createReq.RemittanceAmount2
			}
			if createReq.RemittanceDate2 != nil {
				disbursementReq.RemittanceDate2 = *createReq.RemittanceDate2
			}

			log.Printf("====== 撥款請求詳細資訊 ======\n")
			log.Printf("案件編號: %s\n", rec.CaseSerialNumber)
			log.Printf("案件ID: %d\n", caseID)
			log.Printf("撥款日期: %s\n", disbursementReq.DisbursementDate)
			log.Printf("實撥金額: %.2f\n", disbursementReq.NetDisbursementAmt)
			log.Printf("CMRF (動保費): %.2f\n", disbursementReq.CMRF)
			log.Printf("通路佣金: %.2f\n", disbursementReq.ChannelCommission)
			log.Printf("公司營收: %.2f\n", disbursementReq.CompanyRevenue)
			log.Printf("受款人1: %s\n", disbursementReq.Payee1)
			log.Printf("匯款金額1: %.2f\n", disbursementReq.RemittanceAmount1)
			log.Printf("匯款日期1: %s\n", disbursementReq.RemittanceDate1)
			log.Printf("受款人2: %s\n", disbursementReq.Payee2)
			log.Printf("匯款金額2: %.2f\n", disbursementReq.RemittanceAmount2)
			log.Printf("匯款日期2: %s\n", disbursementReq.RemittanceDate2)
			log.Printf("=============================\n")

			// 執行撥款並生成發票
			err = h.dbrepo.UpdateCaseDisbursement(caseID, disbursementReq)
			if err != nil {
				log.Printf("❌ 生成發票失敗: %v\n", err)
				// 不影響案件創建結果,繼續處理
			} else {
				log.Printf("✅ 成功生成發票: %s\n", rec.CaseSerialNumber)
			}
		}

		results = append(results, rec)
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Data: gin.H{
			"total": len(results),
			"items": results,
		},
	})
}

// isImageContentType 檢查是否為圖片格式
func isImageContentType(ct string) bool {
	return strings.HasPrefix(ct, "image/")
}

// safeFileName 產生安全的檔名（時間戳 + 原始副檔名）
func safeFileName(orig string) string {
	ext := strings.ToLower(filepath.Ext(orig))
	return fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
}

// ========== Excel 解析輔助函數 (對齊 singda-backend) ==========

// caseStatusToInt 將案件狀態中文轉換為數字 (對齊 singda-backend)
func caseStatusToInt(s string) int {
	s = strings.TrimSpace(s)
	switch s {
	case "草稿":
		return 0
	case "未成案":
		return 1
	case "待補件":
		return 2
	case "審核中":
		return 3
	case "待簽名":
		return 4
	case "已簽名":
		return 5
	case "待撥款":
		return 6
	case "已撥款":
		return 7
	case "已結清":
		return 8
	default:
		return 0
	}
}

// parseDate 解析日期字串,支援多種格式: Excel序號、MM-DD-YY、YYYY/M/D
func parseDate(raw string, status *int) *string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}

	// 嘗試 Excel 序號
	if f, err := strconv.ParseFloat(raw, 64); err == nil {
		if t, err2 := excelize.ExcelDateToTime(f, false); err2 == nil {
			out := t.Format("2006-01-02")
			return &out
		}
	}

	// 嘗試 MM-DD-YY
	if t, err := time.Parse("01-02-06", raw); err == nil {
		out := t.Format("2006-01-02")
		return &out
	}

	// 嘗試 YYYY/M/D
	if t, err := time.Parse("2006/1/2", raw); err == nil {
		out := t.Format("2006-01-02")
		return &out
	}

	// 解析失敗
	if status != nil {
		*status = 1
	}
	return nil
}

// parseLoanAmountWan 解析貸款金額(萬),自動轉換為實際金額
func parseLoanAmountWan(raw string, status *int) *int {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, " ", "")
	s = strings.TrimSuffix(s, "萬")

	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		if status != nil {
			*status = 1
		}
		return nil
	}
	v := int(math.Round(f * 10000))
	return &v
}

// parseInterestRate 解析利率,去除百分號和逗號
func parseInterestRate(s string, status *int) *float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	// 去逗號和空白
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, " ", "")
	// 去百分號
	s = strings.TrimSuffix(s, "%")

	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		if status != nil {
			*status = 1
		}
		return nil
	}
	return &v
}

// parseFloatPtr 解析字串為 float64 指標,自動移除逗號和空白
func parseFloatPtr(s string) *float64 {
	// 移除所有空白字元(包括全形空白)和逗號
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "　", "") // 全形空白
	s = strings.TrimSpace(s)

	// 檢查是否為空
	if s == "" {
		val := 0.0
		return &val
	}

	if val, err := strconv.ParseFloat(s, 64); err == nil {
		return &val
	}
	return nil
}

// parseIntPtr 解析字串為 int 指標,自動移除逗號和空白
func parseIntPtr(raw string, status *int) *int {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, " ", "")

	i, err := strconv.Atoi(s)
	if err != nil {
		if status != nil {
			*status = 1
		}
		return nil
	}
	return &i
}

// formatDate 格式化日期字串 (MM-DD-YY -> YYYY-MM-DD)
func formatDate(s string) string {
	s = strings.TrimSpace(s)
	if len(s) == 8 && strings.Count(s, "-") == 2 {
		// 例如 06-30-25
		parts := strings.Split(s, "-")
		if len(parts) == 3 {
			mm, dd, yy := parts[0], parts[1], parts[2]
			if len(yy) == 2 {
				// 假設 20xx
				return "20" + yy + "-" + mm + "-" + dd
			}
		}
	}
	return s
}

// ParseApplicationExcel 解析興達申請書 Excel 檔案 (支援單檔或多檔上傳)
// @Summary 解析興達申請書 Excel 檔案
// @Tags Upload
// @Accept multipart/form-data
// @Produce json
// @Param file formData file false "單一 Excel 檔案"
// @Param files formData file false "多個 Excel 檔案"
// @Success 200 {object} dto.SuccessResponse
// @Router /upload-application-excel [post]
func (h *FileUploadHandler) ParseApplicationExcel(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.maxUploadSize*10) // 提高限制支援多檔

	// 先嘗試取得多檔上傳
	form, err := c.MultipartForm()
	var fileHeaders []*multipart.FileHeader

	if err == nil && form != nil && form.File != nil {
		// Debug: 列出所有表單欄位
		log.Printf("[DEBUG] MultipartForm 欄位:")
		for key, files := range form.File {
			log.Printf("[DEBUG]   - 欄位名稱: '%s', 檔案數量: %d", key, len(files))
			for i, f := range files {
				log.Printf("[DEBUG]     [%d] %s", i, f.Filename)
			}
		}

		// 嘗試取得 files[] 陣列
		if files, exists := form.File["files"]; exists && len(files) > 0 {
			fileHeaders = files
			log.Printf("[INFO] 接收到 %d 個檔案批量上傳 (欄位名: files)\n", len(files))
		} else if files, exists := form.File["files[]"]; exists && len(files) > 0 {
			fileHeaders = files
			log.Printf("[INFO] 接收到 %d 個檔案批量上傳 (欄位名: files[])\n", len(files))
		} else if files, exists := form.File["file"]; exists && len(files) > 0 {
			// 有些情況下,多檔上傳也會用 "file" 欄位名
			fileHeaders = files
			log.Printf("[INFO] 接收到 %d 個檔案批量上傳 (欄位名: file)\n", len(files))
		}
	}

	// 如果沒有多檔,嘗試單檔上傳 (向下相容)
	if len(fileHeaders) == 0 {
		fileHeader, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "取得檔案失敗: " + err.Error(),
			})
			return
		}
		fileHeaders = []*multipart.FileHeader{fileHeader}
		log.Printf("[INFO] 接收到單一檔案上傳: %s\n", fileHeader.Filename)
	}

	// 處理所有檔案
	var allResults []FileResult
	var totalSuccess, totalFail int

	for _, fileHeader := range fileHeaders {
		log.Printf("[INFO] 開始處理檔案: %s\n", fileHeader.Filename)

		result := h.processApplicationExcelFile(c, fileHeader)
		allResults = append(allResults, result)

		// 統計成功和失敗的檔案數
		if result.Status == "success" {
			totalSuccess++
		} else if result.Status == "failed" {
			totalFail++
		}
		// partial 狀態不計入任何一方
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Data: gin.H{
			"total_files":   len(fileHeaders),
			"total_success": totalSuccess,
			"total_fail":    totalFail,
			"file_results":  allResults,
		},
	})
}

// processApplicationExcelFile 處理單一 Excel 檔案
func (h *FileUploadHandler) processApplicationExcelFile(c *gin.Context, fileHeader *multipart.FileHeader) FileResult {
	result := FileResult{
		Filename: fileHeader.Filename,
		Status:   "success",
	}

	// 檢查 application_excel_staging 表是否存在
	var stagingTableExists bool
	checkTableSQL := "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = 'application_excel_staging'"
	var tableCount int
	err := h.dbrepo.Connection().QueryRowContext(c.Request.Context(), checkTableSQL).Scan(&tableCount)
	if err == nil && tableCount > 0 {
		stagingTableExists = true
		log.Printf("[INFO] application_excel_staging 表存在，將寫入匯入日誌\n")
	} else {
		stagingTableExists = false
		log.Printf("[INFO] application_excel_staging 表不存在，跳過寫入匯入日誌\n")
	}

	fReader, err := fileHeader.Open()
	if err != nil {
		result.Status = "error"
		result.Message = "無法開啟檔案: " + err.Error()
		return result
	}
	defer fReader.Close()

	// 解析 Excel
	f, err := excelize.OpenReader(fReader)
	if err != nil {
		result.Status = "error"
		result.Message = "解析 Excel 失敗: " + err.Error()
		return result
	}
	defer f.Close()

	// 取得所有列
	rows, err := f.GetRows(f.GetSheetName(0))
	if err != nil || len(rows) < 4 {
		result.Status = "error"
		result.Message = "無法讀取到資料"
		return result
	}

	// 應用書 Excel 結構：根據 Excel 座標直接取值
	var results []dto.ApplicationExcelRow
	var successCount int
	var failCount int

	sheetName := f.GetSheetName(0)

	// 直接讀取固定座標（按照 mapping 表格）
	// 案件編號 C2 (選填,用於關聯現有案件)
	caseSerialNumber, _ := f.GetCellValue(sheetName, "C2")
	caseSerialNumber = strings.TrimSpace(caseSerialNumber)
	var caseSerialNumberPtr *string
	if caseSerialNumber != "" && caseSerialNumber != "無" {
		caseSerialNumberPtr = &caseSerialNumber
	}
	log.Printf("[DEBUG] 讀取案件編號 C2: %v\n", caseSerialNumberPtr)

	// 申請日 J2+K2 (合併: 114 + 10月29日 = 114年10月29日)
	j2, _ := f.GetCellValue(sheetName, "J2")
	k2, _ := f.GetCellValue(sheetName, "K2")
	j2 = strings.TrimSpace(j2)
	k2 = strings.TrimSpace(k2)
	var applicationDate string
	// 過濾「無」字
	if j2 == "無" {
		j2 = ""
	}
	if k2 == "無" {
		k2 = ""
	}
	if j2 != "" && k2 != "" {
		applicationDate = fmt.Sprintf("%s年%s", j2, k2)
	} else if j2 != "" {
		applicationDate = j2
	} else if k2 != "" {
		applicationDate = k2
	}
	applicationDate = strings.TrimSpace(applicationDate)

	// 申請人姓名 C4 (必填)
	applicantName, _ := f.GetCellValue(sheetName, "C4")
	applicantName = strings.TrimSpace(applicantName)

	// 身份證字號 E4 (必填)
	nationalID, _ := f.GetCellValue(sheetName, "E4")
	nationalID = strings.TrimSpace(nationalID)

	// 出生日期 J4 (必填)
	birthDate, _ := f.GetCellValue(sheetName, "J4")
	birthDate = strings.TrimSpace(birthDate)

	// 身分證補換發 C5
	idIssueDate, _ := f.GetCellValue(sheetName, "C5")
	idIssueDatePtr := convertNoneToNull(idIssueDate)

	// 初補換發 E5
	idIssueType, _ := f.GetCellValue(sheetName, "E5")
	idIssueTypePtr := convertNoneToNull(idIssueType)

	// 發證縣市 C6
	idIssueCity, _ := f.GetCellValue(sheetName, "C6")
	idIssueCityPtr := convertNoneToNull(idIssueCity)

	// 婚姻狀況 E6
	maritalStatus, _ := f.GetCellValue(sheetName, "E6")
	maritalStatusPtr := convertNoneToNull(maritalStatus)

	// 行動電話 J5
	mobilePhone, _ := f.GetCellValue(sheetName, "J5")
	mobilePhonePtr := convertNoneToNull(mobilePhone)

	// 其他備註 J6
	otherNote, _ := f.GetCellValue(sheetName, "J6")
	otherNotePtr := convertNoneToNull(otherNote)

	// 戶籍地址 C7+D7+E7 (合併)
	c7, _ := f.GetCellValue(sheetName, "C7")
	d7, _ := f.GetCellValue(sheetName, "D7")
	e7, _ := f.GetCellValue(sheetName, "E7")
	homeCity := strings.TrimSpace(c7) + strings.TrimSpace(d7) + strings.TrimSpace(e7)
	homeCityPtr := convertNoneToNull(homeCity)

	// 戶籍電話 J7
	homePhone, _ := f.GetCellValue(sheetName, "J7")
	homePhonePtr := convertNoneToNull(homePhone)

	// 現住地址 C8+D8+E8 (合併)
	c8, _ := f.GetCellValue(sheetName, "C8")
	d8, _ := f.GetCellValue(sheetName, "D8")
	e8, _ := f.GetCellValue(sheetName, "E8")
	currentAddress := strings.TrimSpace(c8) + strings.TrimSpace(d8) + strings.TrimSpace(e8)
	currentAddressPtr := convertNoneToNull(currentAddress)

	// 現住電話 J8
	currentPhone, _ := f.GetCellValue(sheetName, "J8")
	currentPhonePtr := convertNoneToNull(currentPhone)

	// 公司名稱 C9
	companyName, _ := f.GetCellValue(sheetName, "C9")
	companyNamePtr := convertNoneToNull(companyName)

	// 公司電話 G9
	companyPhone, _ := f.GetCellValue(sheetName, "G9")
	companyPhonePtr := convertNoneToNull(companyPhone)

	// 分機 J9
	companyExt, _ := f.GetCellValue(sheetName, "J9")
	companyExtPtr := convertNoneToNull(companyExt)

	// 公司地址 C10+D8+E8 (合併)
	c10, _ := f.GetCellValue(sheetName, "C10")
	companyAddress := strings.TrimSpace(c10) + strings.TrimSpace(d8) + strings.TrimSpace(e8)
	companyAddressPtr := convertNoneToNull(companyAddress)

	// 職稱 C11
	jobTitle, _ := f.GetCellValue(sheetName, "C11")
	jobTitlePtr := convertNoneToNull(jobTitle)

	// 月薪 E11
	monthlySalary, _ := f.GetCellValue(sheetName, "E11")
	monthlySalaryPtr := convertNoneToNull(monthlySalary)

	// 年資 G11 年 + I11 月 (合併)
	g11, _ := f.GetCellValue(sheetName, "G11")
	i11, _ := f.GetCellValue(sheetName, "I11")
	SeniorityYear := strings.TrimSpace(g11) + "年" + strings.TrimSpace(i11) + "月"
	seniorityYearPtr := convertNoneToNull(SeniorityYear)

	// 信用卡資料 C12
	cardInfo, _ := f.GetCellValue(sheetName, "C12")
	cardInfoPtr := convertNoneToNull(cardInfo)

	// 發卡銀行 G12
	cardBank, _ := f.GetCellValue(sheetName, "G12")
	cardBankPtr := convertNoneToNull(cardBank)

	// 有效期限 K12
	cardExpiry, _ := f.GetCellValue(sheetName, "K12")
	cardExpiryPtr := convertNoneToNull(cardExpiry)

	// 聯絡人資料
	// 聯絡人1 (C14、E14、H14、K14) - 必填
	contact1Name, _ := f.GetCellValue(sheetName, "C14")
	contact1Name = strings.TrimSpace(contact1Name)
	contact1Relationship, _ := f.GetCellValue(sheetName, "E14")
	contact1Relationship = strings.TrimSpace(contact1Relationship)
	contact1Phone, _ := f.GetCellValue(sheetName, "H14")
	contact1Phone = strings.TrimSpace(contact1Phone)
	contact1IsConfidential, _ := f.GetCellValue(sheetName, "K14")
	contact1IsConfidentialPtr := convertNoneToNull(contact1IsConfidential)

	// 聯絡人2 (C15、E15、H15、K15) - 必填
	contact2Name, _ := f.GetCellValue(sheetName, "C15")
	contact2Name = strings.TrimSpace(contact2Name)
	contact2Relationship, _ := f.GetCellValue(sheetName, "E15")
	contact2Relationship = strings.TrimSpace(contact2Relationship)
	contact2Phone, _ := f.GetCellValue(sheetName, "H15")
	contact2Phone = strings.TrimSpace(contact2Phone)
	contact2IsConfidential, _ := f.GetCellValue(sheetName, "K15")
	contact2IsConfidentialPtr := convertNoneToNull(contact2IsConfidential)

	// 聯絡人3 (C16、E16、H16、K16) - 選填
	contact3Name, _ := f.GetCellValue(sheetName, "C16")
	contact3NamePtr := convertNoneToNull(contact3Name)
	contact3Relationship, _ := f.GetCellValue(sheetName, "E16")
	contact3RelationshipPtr := convertNoneToNull(contact3Relationship)
	contact3Phone, _ := f.GetCellValue(sheetName, "H16")
	contact3PhonePtr := convertNoneToNull(contact3Phone)
	contact3IsConfidential, _ := f.GetCellValue(sheetName, "K16")
	contact3IsConfidentialPtr := convertNoneToNull(contact3IsConfidential)

	// DEBUG: 印出所有聯絡人座標的值
	log.Printf("[DEBUG] 聯絡人1 - C14=%s, E14=%s, H14=%s, K14=%s\n", contact1Name, contact1Relationship, contact1Phone, contact1IsConfidential)
	log.Printf("[DEBUG] 聯絡人2 - C15=%s, E15=%s, H15=%s, K15=%s\n", contact2Name, contact2Relationship, contact2Phone, contact2IsConfidential)
	log.Printf("[DEBUG] 聯絡人3 - C16=%s, E16=%s, H16=%s, K16=%s\n", contact3Name, contact3Relationship, contact3Phone, contact3IsConfidential)

	// 連帶保證人一資料 (全非必填)
	// 第18行：姓名（C18）、身份證字號（E18）、行動電話（H18）、關係（K18）
	guarantor1Name, _ := f.GetCellValue(sheetName, "C18")
	guarantor1NamePtr := convertNoneToNull(guarantor1Name)
	guarantor1NationalID, _ := f.GetCellValue(sheetName, "E18")
	guarantor1NationalIDPtr := convertNoneToNull(guarantor1NationalID)
	guarantor1Phone, _ := f.GetCellValue(sheetName, "H18")
	guarantor1PhonePtr := convertNoneToNull(guarantor1Phone)
	guarantor1Relationship, _ := f.GetCellValue(sheetName, "K18")
	guarantor1RelationshipPtr := convertNoneToNull(guarantor1Relationship)

	// 第19行：身分證補換發日（C19）、初補換發（E19）、出生日期（J19）
	guarantor1IDIssueDate, _ := f.GetCellValue(sheetName, "C19")
	guarantor1IDIssueDatePtr := convertNoneToNull(guarantor1IDIssueDate)
	guarantor1IDIssueType, _ := f.GetCellValue(sheetName, "E19")
	guarantor1IDIssueTypePtr := convertNoneToNull(guarantor1IDIssueType)
	guarantor1BirthDate, _ := f.GetCellValue(sheetName, "J19")
	guarantor1BirthDatePtr := convertNoneToNull(guarantor1BirthDate)

	// 第20行：發證縣市（C20）
	guarantor1IDIssueCity, _ := f.GetCellValue(sheetName, "C20")
	guarantor1IDIssueCityPtr := convertNoneToNull(guarantor1IDIssueCity)

	// 第21行：現住地址（C21+D21+E21）、現住電話（J21）
	c21, _ := f.GetCellValue(sheetName, "C21")
	d21, _ := f.GetCellValue(sheetName, "D21")
	e21, _ := f.GetCellValue(sheetName, "E21")
	guarantor1CurrentAddress := strings.TrimSpace(c21) + strings.TrimSpace(d21) + strings.TrimSpace(e21)
	guarantor1CurrentAddressPtr := convertNoneToNull(guarantor1CurrentAddress)
	guarantor1CurrentPhone, _ := f.GetCellValue(sheetName, "J21")
	guarantor1CurrentPhonePtr := convertNoneToNull(guarantor1CurrentPhone)

	// 第22行：戶籍地址（C22+D22+E22）、戶籍電話（J22）
	c22, _ := f.GetCellValue(sheetName, "C22")
	d22, _ := f.GetCellValue(sheetName, "D22")
	e22, _ := f.GetCellValue(sheetName, "E22")
	guarantor1HomeCity := strings.TrimSpace(c22) + strings.TrimSpace(d22) + strings.TrimSpace(e22)
	guarantor1HomeCityPtr := convertNoneToNull(guarantor1HomeCity)
	guarantor1HomePhone, _ := f.GetCellValue(sheetName, "J22")
	guarantor1HomePhonePtr := convertNoneToNull(guarantor1HomePhone)

	// 第23行：公司名稱（C23）、職稱（F23）、年資（I23）
	guarantor1CompanyName, _ := f.GetCellValue(sheetName, "C23")
	guarantor1CompanyNamePtr := convertNoneToNull(guarantor1CompanyName)
	guarantor1JobTitle, _ := f.GetCellValue(sheetName, "F23")
	guarantor1JobTitlePtr := convertNoneToNull(guarantor1JobTitle)
	guarantor1SeniorityYear, _ := f.GetCellValue(sheetName, "I23")
	guarantor1SeniorityYearPtr := convertNoneToNull(guarantor1SeniorityYear)

	// 第24行：公司地址（C24）、公司電話（F24）、分機（I24）、月薪（K24）
	guarantor1CompanyAddress, _ := f.GetCellValue(sheetName, "C24")
	guarantor1CompanyAddressPtr := convertNoneToNull(guarantor1CompanyAddress)
	guarantor1CompanyPhone, _ := f.GetCellValue(sheetName, "F24")
	guarantor1CompanyPhonePtr := convertNoneToNull(guarantor1CompanyPhone)
	guarantor1CompanyExt, _ := f.GetCellValue(sheetName, "I24")
	guarantor1CompanyExtPtr := convertNoneToNull(guarantor1CompanyExt)
	guarantor1MonthlySalary, _ := f.GetCellValue(sheetName, "K24")
	guarantor1MonthlySalaryPtr := convertNoneToNull(guarantor1MonthlySalary)

	// 連帶保證人二資料 (全非必填)
	// 第26行：姓名（C26）、身份證字號（E26）、行動電話（H26）、關係（K26）
	guarantor2Name, _ := f.GetCellValue(sheetName, "C26")
	guarantor2NamePtr := convertNoneToNull(guarantor2Name)
	guarantor2NationalID, _ := f.GetCellValue(sheetName, "E26")
	guarantor2NationalIDPtr := convertNoneToNull(guarantor2NationalID)
	guarantor2Phone, _ := f.GetCellValue(sheetName, "H26")
	guarantor2PhonePtr := convertNoneToNull(guarantor2Phone)
	guarantor2Relationship, _ := f.GetCellValue(sheetName, "K26")
	guarantor2RelationshipPtr := convertNoneToNull(guarantor2Relationship)

	// 第27行：身分證補換發日（C27）、初補換發（E27）、出生日期（J27）
	guarantor2IDIssueDate, _ := f.GetCellValue(sheetName, "C27")
	guarantor2IDIssueDatePtr := convertNoneToNull(guarantor2IDIssueDate)
	guarantor2IDIssueType, _ := f.GetCellValue(sheetName, "E27")
	guarantor2IDIssueTypePtr := convertNoneToNull(guarantor2IDIssueType)
	guarantor2BirthDate, _ := f.GetCellValue(sheetName, "J27")
	guarantor2BirthDatePtr := convertNoneToNull(guarantor2BirthDate)

	// 第28行：發證縣市（C28）
	guarantor2IDIssueCity, _ := f.GetCellValue(sheetName, "C28")
	guarantor2IDIssueCityPtr := convertNoneToNull(guarantor2IDIssueCity)

	// 第29行：現住地址（C29+D29+E29）、現住電話（J29）
	c29, _ := f.GetCellValue(sheetName, "C29")
	d29, _ := f.GetCellValue(sheetName, "D29")
	e29, _ := f.GetCellValue(sheetName, "E29")
	guarantor2CurrentAddress := strings.TrimSpace(c29) + strings.TrimSpace(d29) + strings.TrimSpace(e29)
	guarantor2CurrentAddressPtr := convertNoneToNull(guarantor2CurrentAddress)
	guarantor2CurrentPhone, _ := f.GetCellValue(sheetName, "J29")
	guarantor2CurrentPhonePtr := convertNoneToNull(guarantor2CurrentPhone)

	// 第30行：戶籍地址（C30+D30+E30）、戶籍電話（J30）
	c30, _ := f.GetCellValue(sheetName, "C30")
	d30, _ := f.GetCellValue(sheetName, "D30")
	e30, _ := f.GetCellValue(sheetName, "E30")
	guarantor2HomeCity := strings.TrimSpace(c30) + strings.TrimSpace(d30) + strings.TrimSpace(e30)
	guarantor2HomeCityPtr := convertNoneToNull(guarantor2HomeCity)
	guarantor2HomePhone, _ := f.GetCellValue(sheetName, "J30")
	guarantor2HomePhonePtr := convertNoneToNull(guarantor2HomePhone)

	// 第31行：公司名稱（C31）、職稱（F31）、年資（I31）
	guarantor2CompanyName, _ := f.GetCellValue(sheetName, "C31")
	guarantor2CompanyNamePtr := convertNoneToNull(guarantor2CompanyName)
	guarantor2JobTitle, _ := f.GetCellValue(sheetName, "F31")
	guarantor2JobTitlePtr := convertNoneToNull(guarantor2JobTitle)
	guarantor2SeniorityYear, _ := f.GetCellValue(sheetName, "I31")
	guarantor2SeniorityYearPtr := convertNoneToNull(guarantor2SeniorityYear)

	// 第32行：公司地址（C32）、公司電話（F32）、分機（I32）、月薪（K32）
	guarantor2CompanyAddress, _ := f.GetCellValue(sheetName, "C32")
	guarantor2CompanyAddressPtr := convertNoneToNull(guarantor2CompanyAddress)
	guarantor2CompanyPhone, _ := f.GetCellValue(sheetName, "F32")
	guarantor2CompanyPhonePtr := convertNoneToNull(guarantor2CompanyPhone)
	guarantor2CompanyExt, _ := f.GetCellValue(sheetName, "I32")
	guarantor2CompanyExtPtr := convertNoneToNull(guarantor2CompanyExt)
	guarantor2MonthlySalary, _ := f.GetCellValue(sheetName, "K32")
	guarantor2MonthlySalaryPtr := convertNoneToNull(guarantor2MonthlySalary)

	// 分期付款買賣契約書 (全非必填)
	// 第35行：商品名稱/型號/規格（C35）、商品總價（D35）、數量（E35）、分期總金額（F35）、期數（H35）、每期應繳金額（I35）
	productName, _ := f.GetCellValue(sheetName, "C35")
	productNamePtr := convertNoneToNull(productName)
	productPrice, _ := f.GetCellValue(sheetName, "D35")
	productPricePtr := parseIntPointer(productPrice)
	productQuantity, _ := f.GetCellValue(sheetName, "E35")
	productQuantityPtr := parseIntPointer(productQuantity)
	installmentTotal, _ := f.GetCellValue(sheetName, "F35")
	installmentTotalPtr := parseIntPointer(installmentTotal)
	totalInstallment, _ := f.GetCellValue(sheetName, "H35")
	totalInstallmentPtr := parseIntPointer(totalInstallment)
	instAmountDue, _ := f.GetCellValue(sheetName, "I35")
	instAmountDuePtr := parseIntPointer(instAmountDue)

	// DEBUG: 印出讀取的值
	log.Printf("[DEBUG] 申請人姓名: %s, 身份證: %s, 出生日期: %s\n", applicantName, nationalID, birthDate)
	if caseSerialNumberPtr != nil {
		log.Printf("[DEBUG] 案件編號: %s (舊案件模式)\n", *caseSerialNumberPtr)
	}

	// 必填欄位檢查:
	// - 舊案件 (有案件編號): 只需要案件編號
	// - 新案件 (無案件編號): 需要完整必填欄位
	isOldCase := caseSerialNumberPtr != nil && *caseSerialNumberPtr != ""

	shouldProcess := false
	var validationError string

	if isOldCase {
		// 舊案件: 只檢查案件編號
		shouldProcess = true
		log.Printf("[INFO] 舊案件匯入,允許必填欄位空白: %s\n", *caseSerialNumberPtr)
	} else {
		// 新案件: 檢查完整必填欄位
		var missingFields []string

		// 基本資料
		if applicationDate == "" {
			missingFields = append(missingFields, "申請日期(J2+K2)")
		}
		if applicantName == "" {
			missingFields = append(missingFields, "申請人姓名(C4)")
		}
		if nationalID == "" {
			missingFields = append(missingFields, "身份證字號(E4)")
		}
		if birthDate == "" {
			missingFields = append(missingFields, "出生日期(J4)")
		}
		if idIssueDatePtr == nil || *idIssueDatePtr == "" {
			missingFields = append(missingFields, "身分證補換發日期(C5)")
		}
		if idIssueTypePtr == nil || *idIssueTypePtr == "" {
			missingFields = append(missingFields, "初補換發(E5)")
		}
		if idIssueCityPtr == nil || *idIssueCityPtr == "" {
			missingFields = append(missingFields, "發證縣市(C6)")
		}
		if mobilePhonePtr == nil || *mobilePhonePtr == "" {
			missingFields = append(missingFields, "行動電話(J5)")
		}
		if homeCityPtr == nil || *homeCityPtr == "" {
			missingFields = append(missingFields, "戶籍地址(C7+D7+E7)")
		}
		if homePhonePtr == nil || *homePhonePtr == "" {
			missingFields = append(missingFields, "戶籍電話(J7)")
		}
		if currentAddressPtr == nil || *currentAddressPtr == "" {
			missingFields = append(missingFields, "現住地址(C8+D8+E8)")
		}
		if currentPhonePtr == nil || *currentPhonePtr == "" {
			missingFields = append(missingFields, "現住電話(J8)")
		}
		if companyNamePtr == nil || *companyNamePtr == "" {
			missingFields = append(missingFields, "公司名稱(C9)")
		}
		if companyPhonePtr == nil || *companyPhonePtr == "" {
			missingFields = append(missingFields, "公司電話(G9)")
		}
		if companyAddressPtr == nil || *companyAddressPtr == "" {
			missingFields = append(missingFields, "公司地址(C10)")
		}
		if jobTitlePtr == nil || *jobTitlePtr == "" {
			missingFields = append(missingFields, "職稱(C11)")
		}
		if monthlySalaryPtr == nil || *monthlySalaryPtr == "" {
			missingFields = append(missingFields, "月薪(E11)")
		}
		if seniorityYearPtr == nil || *seniorityYearPtr == "" {
			missingFields = append(missingFields, "年資(G11+I11)")
		}

		// 聯絡人
		if contact1Name == "" {
			missingFields = append(missingFields, "聯絡人1姓名(C14)")
		}
		if contact1Relationship == "" {
			missingFields = append(missingFields, "聯絡人1關係(E14)")
		}
		if contact1Phone == "" {
			missingFields = append(missingFields, "聯絡人1電話(H14)")
		}
		if contact2Name == "" {
			missingFields = append(missingFields, "聯絡人2姓名(C15)")
		}
		if contact2Relationship == "" {
			missingFields = append(missingFields, "聯絡人2關係(E15)")
		}
		if contact2Phone == "" {
			missingFields = append(missingFields, "聯絡人2電話(H15)")
		}

		// 分期付款買賣契約書
		if productNamePtr == nil || *productNamePtr == "" {
			missingFields = append(missingFields, "商品名稱/型號/規格(C35)")
		}
		if productPricePtr == nil {
			missingFields = append(missingFields, "商品總價(D35)")
		}
		if productQuantityPtr == nil {
			missingFields = append(missingFields, "數量(E35)")
		}
		if instAmountDuePtr == nil {
			missingFields = append(missingFields, "每期應繳金額(I35)")
		}

		if len(missingFields) > 0 {
			shouldProcess = false
			validationError = "必填欄位缺少: " + strings.Join(missingFields, ", ")
			log.Printf("[WARN] 新案件必填欄位不完整: %s\n", validationError)
		} else {
			shouldProcess = true
		}
	}

	// 如果驗證失敗,直接跳過此筆記錄
	if !shouldProcess {
		failCount++
		rec := dto.ApplicationExcelRow{
			CaseSerialNumber: caseSerialNumberPtr,
			CustomerName:     applicantName,
			Contact1Name:     contact1Name,
			Contact1Phone:    contact1Phone,
			ErrorMessage:     validationError,
		}
		results = append(results, rec)
		log.Printf("[ERROR] 驗證失敗: %s\n", validationError)
	} else {
		rec := dto.ApplicationExcelRow{
			ApplicationDate:          applicationDate,
			CustomerName:             applicantName,
			NationalID:               nationalID,
			BirthDate:                birthDate,
			IDIssueDate:              idIssueDatePtr,
			IDIssueType:              idIssueTypePtr,
			IDIssueCity:              idIssueCityPtr,
			MaritalStatus:            maritalStatusPtr,
			MobilePhone:              mobilePhonePtr,
			OtherNote:                otherNotePtr,
			HomeCity:                 homeCityPtr,
			HomePhone:                homePhonePtr,
			CurrentAddress:           currentAddressPtr,
			CurrentPhone:             currentPhonePtr,
			CompanyName:              companyNamePtr,
			CompanyPhone:             companyPhonePtr,
			CompanyExt:               companyExtPtr,
			CompanyAddress:           companyAddressPtr,
			JobTitle:                 jobTitlePtr,
			MonthlySalary:            monthlySalaryPtr,
			SeniorityYear:            seniorityYearPtr,
			CardInfo:                 cardInfoPtr,
			CardBank:                 cardBankPtr,
			CardExpiry:               cardExpiryPtr,
			Contact1Name:             contact1Name,
			Contact1Relationship:     contact1Relationship,
			Contact1Phone:            contact1Phone,
			Contact1IsConfidential:   contact1IsConfidentialPtr,
			Contact2Name:             contact2Name,
			Contact2Relationship:     contact2Relationship,
			Contact2Phone:            contact2Phone,
			Contact2IsConfidential:   contact2IsConfidentialPtr,
			Contact3Name:             contact3NamePtr,
			Contact3Relationship:     contact3RelationshipPtr,
			Contact3Phone:            contact3PhonePtr,
			Contact3IsConfidential:   contact3IsConfidentialPtr,
			Guarantor1Name:           guarantor1NamePtr,
			Guarantor1NationalID:     guarantor1NationalIDPtr,
			Guarantor1Phone:          guarantor1PhonePtr,
			Guarantor1Relationship:   guarantor1RelationshipPtr,
			Guarantor1IDIssueDate:    guarantor1IDIssueDatePtr,
			Guarantor1IDIssueType:    guarantor1IDIssueTypePtr,
			Guarantor1BirthDate:      guarantor1BirthDatePtr,
			Guarantor1IDIssueCity:    guarantor1IDIssueCityPtr,
			Guarantor1CurrentAddress: guarantor1CurrentAddressPtr,
			Guarantor1CurrentPhone:   guarantor1CurrentPhonePtr,
			Guarantor1HomeCity:       guarantor1HomeCityPtr,
			Guarantor1HomePhone:      guarantor1HomePhonePtr,
			Guarantor1CompanyName:    guarantor1CompanyNamePtr,
			Guarantor1JobTitle:       guarantor1JobTitlePtr,
			Guarantor1SeniorityYear:  guarantor1SeniorityYearPtr,
			Guarantor1CompanyAddress: guarantor1CompanyAddressPtr,
			Guarantor1CompanyPhone:   guarantor1CompanyPhonePtr,
			Guarantor1CompanyExt:     guarantor1CompanyExtPtr,
			Guarantor1MonthlySalary:  guarantor1MonthlySalaryPtr,
			Guarantor2Name:           guarantor2NamePtr,
			Guarantor2NationalID:     guarantor2NationalIDPtr,
			Guarantor2Phone:          guarantor2PhonePtr,
			Guarantor2Relationship:   guarantor2RelationshipPtr,
			Guarantor2IDIssueDate:    guarantor2IDIssueDatePtr,
			Guarantor2IDIssueType:    guarantor2IDIssueTypePtr,
			Guarantor2BirthDate:      guarantor2BirthDatePtr,
			Guarantor2IDIssueCity:    guarantor2IDIssueCityPtr,
			Guarantor2CurrentAddress: guarantor2CurrentAddressPtr,
			Guarantor2CurrentPhone:   guarantor2CurrentPhonePtr,
			Guarantor2HomeCity:       guarantor2HomeCityPtr,
			Guarantor2HomePhone:      guarantor2HomePhonePtr,
			Guarantor2CompanyName:    guarantor2CompanyNamePtr,
			Guarantor2JobTitle:       guarantor2JobTitlePtr,
			Guarantor2SeniorityYear:  guarantor2SeniorityYearPtr,
			Guarantor2CompanyAddress: guarantor2CompanyAddressPtr,
			Guarantor2CompanyPhone:   guarantor2CompanyPhonePtr,
			Guarantor2CompanyExt:     guarantor2CompanyExtPtr,
			Guarantor2MonthlySalary:  guarantor2MonthlySalaryPtr,
			ProductName:              productNamePtr,
			ProductPrice:             productPricePtr,
			ProductQuantity:          productQuantityPtr,
			TotalAmount:              installmentTotalPtr,
			TotalInstallment:         totalInstallmentPtr,
			InstAmountDue:            instAmountDuePtr,
			CaseSerialNumber:         caseSerialNumberPtr, // 案件編號 C2 (選填,用於舊案件補充)
		}

		var stagingID int64 = 0

		// 如果 staging 表存在，才寫入日誌
		if stagingTableExists {
			insertSQL := `
			INSERT INTO application_excel_staging (
				application_date, customer_name, customer_id, national_id, birth_date,
				id_issue_date, id_issue_type, id_issue_city, marital_status,
				mobile_phone, other_note, home_city, home_phone, current_address,
				current_phone, company_name, company_phone, company_ext, company_address,
				job_title, monthly_salary, seniority_year, card_info, card_bank,
				card_expiry, contact1_name, contact1_relationship, contact1_phone,
				contact1_is_confidential, contact2_name, contact2_relationship, contact2_phone,
				contact2_is_confidential, contact3_name, contact3_relationship, contact3_phone,
				contact3_is_confidential, guarantor1_name, guarantor1_national_id, guarantor1_phone,
				guarantor1_relationship, guarantor1_id_issue_date, guarantor1_id_issue_type, guarantor1_birth_date,
				guarantor1_id_issue_city, guarantor1_current_address, guarantor1_current_phone, guarantor1_home_city,
				guarantor1_home_phone, guarantor1_company_name, guarantor1_job_title, guarantor1_seniority_year,
				guarantor1_company_address, guarantor1_company_phone, guarantor1_company_ext, guarantor1_monthly_salary,
				guarantor2_name, guarantor2_national_id, guarantor2_phone, guarantor2_relationship,
				guarantor2_id_issue_date, guarantor2_id_issue_type, guarantor2_birth_date, guarantor2_id_issue_city,
				guarantor2_current_address, guarantor2_current_phone, guarantor2_home_city, guarantor2_home_phone,
				guarantor2_company_name, guarantor2_job_title, guarantor2_seniority_year, guarantor2_company_address,
				guarantor2_company_phone, guarantor2_company_ext, guarantor2_monthly_salary,
				product_name, product_price, product_quantity, total_amount, total_installment, inst_amount_due, status
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`

			result, err := h.dbrepo.Connection().ExecContext(c.Request.Context(), insertSQL,
				rec.ApplicationDate, rec.CustomerName, rec.CustomerID, rec.NationalID, rec.BirthDate,
				rec.IDIssueDate, rec.IDIssueType, rec.IDIssueCity, rec.MaritalStatus,
				rec.MobilePhone, rec.OtherNote, rec.HomeCity, rec.HomePhone, rec.CurrentAddress,
				rec.CurrentPhone, rec.CompanyName, rec.CompanyPhone, rec.CompanyExt, rec.CompanyAddress,
				rec.JobTitle, rec.MonthlySalary, rec.SeniorityYear, rec.CardInfo, rec.CardBank,
				rec.CardExpiry, rec.Contact1Name, rec.Contact1Relationship, rec.Contact1Phone,
				rec.Contact1IsConfidential, rec.Contact2Name, rec.Contact2Relationship, rec.Contact2Phone,
				rec.Contact2IsConfidential, rec.Contact3Name, rec.Contact3Relationship, rec.Contact3Phone,
				rec.Contact3IsConfidential, rec.Guarantor1Name, rec.Guarantor1NationalID, rec.Guarantor1Phone,
				rec.Guarantor1Relationship, rec.Guarantor1IDIssueDate, rec.Guarantor1IDIssueType, rec.Guarantor1BirthDate,
				rec.Guarantor1IDIssueCity, rec.Guarantor1CurrentAddress, rec.Guarantor1CurrentPhone, rec.Guarantor1HomeCity,
				rec.Guarantor1HomePhone, rec.Guarantor1CompanyName, rec.Guarantor1JobTitle, rec.Guarantor1SeniorityYear,
				rec.Guarantor1CompanyAddress, rec.Guarantor1CompanyPhone, rec.Guarantor1CompanyExt, rec.Guarantor1MonthlySalary,
				rec.Guarantor2Name, rec.Guarantor2NationalID, rec.Guarantor2Phone, rec.Guarantor2Relationship,
				rec.Guarantor2IDIssueDate, rec.Guarantor2IDIssueType, rec.Guarantor2BirthDate, rec.Guarantor2IDIssueCity,
				rec.Guarantor2CurrentAddress, rec.Guarantor2CurrentPhone, rec.Guarantor2HomeCity, rec.Guarantor2HomePhone,
				rec.Guarantor2CompanyName, rec.Guarantor2JobTitle, rec.Guarantor2SeniorityYear, rec.Guarantor2CompanyAddress,
				rec.Guarantor2CompanyPhone, rec.Guarantor2CompanyExt, rec.Guarantor2MonthlySalary,
				rec.ProductName, rec.ProductPrice, rec.ProductQuantity, rec.TotalAmount, rec.TotalInstallment, rec.InstAmountDue, 0)

			if err != nil {
				log.Printf("[ERROR] 插入 staging 表失敗: %v\n", err)
				log.Printf("[DEBUG] SQL: %s\n", insertSQL)
				log.Printf("[DEBUG] Values: ApplicationDate=%s, CustomerName=%s, NationalID=%s, BirthDate=%s\n",
					rec.ApplicationDate, rec.CustomerName, rec.NationalID, rec.BirthDate)
				rec.ErrorMessage = "寫入 staging 表失敗: " + err.Error()
			} else {
				// 獲取剛插入記錄的 ID
				var idErr error
				stagingID, idErr = result.LastInsertId()
				if idErr != nil {
					log.Printf("[WARN] 無法獲取插入記錄的 ID: %v\n", idErr)
				}
				log.Printf("匯入記錄成功寫入 staging 表: %s - %s (ID: %d)\n", rec.ApplicationDate, rec.CustomerName, stagingID)
			}
		} // 結束 if stagingTableExists

		// 判斷是新案件還是舊案件（不論 staging 表是否存在都要處理）
		isOldCase := rec.CaseSerialNumber != nil && *rec.CaseSerialNumber != ""

		if isOldCase {
			// 舊案件: 執行 PATCH 更新
			log.Printf("[INFO] 偵測到舊案件,案件編號: %s\n", *rec.CaseSerialNumber)
			patchCaseID, patchCustomerID, patchErr := h.dbrepo.PatchCaseAndCustomerForExcel(c.Request.Context(), *rec.CaseSerialNumber, &rec)
			if patchErr != nil {
				log.Printf("[ERROR] 更新舊案件失敗: %v\n", patchErr)
				// 舊案件更新失敗,計入 failCount 並設置錯誤訊息
				failCount++
				rec.ErrorMessage = patchErr.Error()
			} else {
				log.Printf("[INFO] ✅ 成功更新舊案件: %s (case_id=%d, customer_id=%d)\n", *rec.CaseSerialNumber, patchCaseID, patchCustomerID)
				rec.CaseID = &patchCaseID
				rec.CustomerID = &patchCustomerID
				successCount++

				// 回寫 case_id 和 customer_id 到 staging 表（如果表存在）
				if stagingTableExists && stagingID > 0 {
					updateStagingSQL := "UPDATE application_excel_staging SET case_id = ?, customer_id = ? WHERE id = ?"
					_, updateErr := h.dbrepo.Connection().ExecContext(c.Request.Context(), updateStagingSQL, patchCaseID, patchCustomerID, stagingID)
					if updateErr != nil {
						log.Printf("[WARN] 回寫舊案件 ID 到 staging 表失敗: %v\n", updateErr)
					} else {
						log.Printf("[INFO] 已將舊案件 ID (case_id=%d, customer_id=%d) 關聯到 staging 記錄 ID: %d\n", patchCaseID, patchCustomerID, stagingID)
					}
				}
			}
		} else {
			// 新案件: 執行 CREATE 流程
			log.Printf("[INFO] 偵測到新案件,開始建立客戶和案件\n")

			// 自動建立 customer 記錄
			customerID, err := h.createCustomerFromApplicationExcel(c.Request.Context(), rec)
			if err != nil {
				log.Printf("[WARN] 建立客戶失敗: %v\n", err)
				rec.ErrorMessage = err.Error()
				failCount++
			} else {
				log.Printf("[INFO] 成功建立客戶 ID: %d\n", *customerID)
				rec.CustomerID = customerID
				successCount++

				// 更新 staging 表的 customer_id（如果表存在）
				if stagingTableExists && stagingID > 0 {
					updateSQL := "UPDATE application_excel_staging SET customer_id = ? WHERE id = ?"
					_, updateErr := h.dbrepo.Connection().ExecContext(c.Request.Context(), updateSQL, *customerID, stagingID)
					if updateErr != nil {
						log.Printf("[WARN] 更新 customer_id 失敗: %v\n", updateErr)
					} else {
						log.Printf("[INFO] 已關聯客戶 ID: %d 到申請記錄 ID: %d\n", *customerID, stagingID)
					}
				}

				// 自動建立 cases 記錄 (草稿狀態)
				caseID, caseErr := h.createCaseFromApplicationExcel(c.Request.Context(), stagingID, int64(*customerID), rec)
				if caseErr != nil {
					log.Printf("[WARN] 建立案件失敗: %v\n", caseErr)
					rec.ErrorMessage = caseErr.Error()
					failCount++
					successCount-- // 抵銷之前的 successCount++
				} else {
					log.Printf("[INFO] 成功建立案件 ID: %d (草稿狀態)\n", caseID)
					caseIDInt := int(caseID)
					rec.CaseID = &caseIDInt

					// 回寫 case_id 到 staging 表（如果表存在）
					if stagingTableExists && stagingID > 0 {
						updateCaseSQL := "UPDATE application_excel_staging SET case_id = ? WHERE id = ?"
						_, updateCaseErr := h.dbrepo.Connection().ExecContext(c.Request.Context(), updateCaseSQL, caseID, stagingID)
						if updateCaseErr != nil {
							log.Printf("[WARN] 更新 case_id 失敗: %v\n", updateCaseErr)
						} else {
							log.Printf("[INFO] 已將案件 ID %d 關聯到申請記錄 ID: %d\n", caseID, stagingID)
						}
					}
				}
			}
		}

		// 將處理完的記錄加入結果陣列（不論成功或失敗）
		results = append(results, rec)
	}

	// 返回處理結果
	result.Items = results

	// 根據處理結果設定檔案狀態和訊息
	if failCount > 0 && successCount == 0 {
		result.Status = "failed"
		result.Message = "處理失敗"
	} else if failCount > 0 && successCount > 0 {
		result.Status = "partial"
		result.Message = "部分處理成功"
	} else {
		result.Status = "success"
		result.Message = "處理成功"
	}

	return result
}

// getValue 安全地取得 row 中指定索引的值
func getValue(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

// convertNoneToNull 將「無」轉換為 nil（資料庫 NULL）
func convertNoneToNull(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" || value == "無" {
		return nil
	}
	return &value
}

// parseIntPointer 將字串轉換為 *int，支援小數四捨五入，「無」或空字串回傳 nil
func parseIntPointer(s string) *int {
	s = strings.TrimSpace(s)
	if s == "" || s == "無" {
		return nil
	}
	// 先嘗試解析為浮點數（支援小數）
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	// 四捨五入成整數
	intVal := int(math.Round(v))
	return &intVal
}

// createCustomerFromApplicationExcel 從 Excel 申請書資料建立客戶記錄
func (h *FileUploadHandler) createCustomerFromApplicationExcel(ctx context.Context, rec dto.ApplicationExcelRow) (*int, error) {
	// 轉換 monthly_salary 為 monthly_income (float64)
	var monthlyIncome *float64
	if rec.MonthlySalary != nil {
		// 嘗試從字串轉換成 float64
		salaryStr := strings.TrimSpace(*rec.MonthlySalary)
		log.Printf("[DEBUG] MonthlySalary 原始值: '%s'\n", salaryStr)
		if salaryStr != "" && salaryStr != "無" {
			// 移除千分位逗號
			salaryStr = strings.ReplaceAll(salaryStr, ",", "")
			if val, err := strconv.ParseFloat(salaryStr, 64); err == nil {
				monthlyIncome = &val
				log.Printf("[DEBUG] MonthlySalary 轉換成功: %.2f\n", val)
			} else {
				log.Printf("[WARN] MonthlySalary 轉換失敗: %v\n", err)
			}
		} else {
			log.Printf("[DEBUG] MonthlySalary 為空或「無」，跳過\n")
		}
	} else {
		log.Printf("[DEBUG] MonthlySalary 為 nil\n")
	}

	// 準備 INSERT 語句（單行格式）
	insertSQL := "INSERT INTO customer (name, national_id_number, id_type, birth_date, mobile_phone, home_phone, household_phone, home_address, household_address, company_name, job_title, monthly_income, company_phone, company_address, time_added, time_modified) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())"

	// 執行 INSERT
	result, err := h.dbrepo.Connection().ExecContext(ctx,
		insertSQL,
		rec.CustomerName,   // name
		rec.NationalID,     // national_id_number
		rec.IDIssueType,    // id_type（初補換發 E5）
		rec.BirthDate,      // birth_date
		rec.MobilePhone,    // mobile_phone
		rec.CurrentPhone,   // home_phone（現住電話 J8）
		rec.HomePhone,      // household_phone（戶籍電話 J7）
		rec.CurrentAddress, // home_address（現住地址）
		rec.HomeCity,       // household_address（戶籍地址）
		rec.CompanyName,    // company_name
		rec.JobTitle,       // job_title
		monthlyIncome,      // monthly_income
		rec.CompanyPhone,   // company_phone
		rec.CompanyAddress, // company_address
	)

	if err != nil {
		log.Printf("[ERROR] 建立客戶失敗: %v\n", err)
		return nil, err
	}

	// 取得新插入的 customer ID
	lastInsertID, err := result.LastInsertId()
	if err != nil {
		log.Printf("[ERROR] 取得客戶 ID 失敗: %v\n", err)
		return nil, err
	}

	customerID := int(lastInsertID)
	return &customerID, nil
}

// createCaseFromApplicationExcel 根據 Excel 申請表資料建立 cases 記錄
func (h *FileUploadHandler) createCaseFromApplicationExcel(
	ctx context.Context,
	stagingID int64,
	customerID int64,
	rec dto.ApplicationExcelRow,
) (int64, error) {

	// 查詢 project_id（根據 ProductName）
	var projectID int = 1 // 預設值
	if rec.ProductName != nil && *rec.ProductName != "" {
		project, found, err := h.dbrepo.GetProjectByName(ctx, *rec.ProductName)
		if err != nil {
			log.Printf("[WARN] 查詢專案失敗 (name=%s): %v，使用預設 project_id=1\n", *rec.ProductName, err)
		} else if !found {
			log.Printf("[WARN] 找不到專案: %s，使用預設 project_id=1\n", *rec.ProductName)
		} else {
			projectID = project.ID
			log.Printf("[INFO] 找到專案: %s (ID=%d)\n", *rec.ProductName, projectID)
		}
	} else {
		log.Printf("[INFO] ProductName 為空，使用預設 project_id=1\n")
	}

	// 建立 cases 記錄 (草稿狀態) - 包含所有申請表欄位
	insertCase := `
		INSERT INTO cases (
			case_serial_number, customer_id, department_id, sales_id, project_id,
			application_date, customer_name, national_id, birth_date,
			id_issue_date, id_issue_type, id_issue_city, marital_status,
			mobile_phone, other_note, home_city, home_phone, current_address, current_phone,
			company_name, company_phone, company_ext, company_address, job_title, monthly_salary, seniority_year,
			card_info, card_bank, card_expiry,
			contact1_name, contact1_relationship, contact1_phone, contact1_is_confidential,
			contact2_name, contact2_relationship, contact2_phone, contact2_is_confidential,
			contact3_name, contact3_relationship, contact3_phone, contact3_is_confidential,
			guarantor1_name, guarantor1_national_id, guarantor1_phone, guarantor1_relationship,
			guarantor1_id_issue_date, guarantor1_id_issue_type, guarantor1_birth_date, guarantor1_id_issue_city,
			guarantor1_current_address, guarantor1_current_phone, guarantor1_home_address, guarantor1_home_phone,
			guarantor1_company_name, guarantor1_job_title, guarantor1_seniority_year, guarantor1_company_address,
			guarantor1_company_phone, guarantor1_company_ext, guarantor1_monthly_salary,
			guarantor2_name, guarantor2_national_id, guarantor2_phone, guarantor2_relationship,
			guarantor2_id_issue_date, guarantor2_id_issue_type, guarantor2_birth_date, guarantor2_id_issue_city,
			guarantor2_current_address, guarantor2_current_phone, guarantor2_home_address, guarantor2_home_phone,
			guarantor2_company_name, guarantor2_job_title, guarantor2_seniority_year, guarantor2_company_address,
			guarantor2_company_phone, guarantor2_company_ext, guarantor2_monthly_salary,
			product_price, product_quantity, inst_amount_due,
			loan_amount, loan_term, accounts_receivable
		) VALUES (
			NULL, ?, 1, 1, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?, ?, ?,
			?, ?, ?, ?, ?, ?, ?,
			?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?,
			?, ?, ?,
			?, ?, ?
		)
	`

	result, err := h.dbrepo.Connection().ExecContext(ctx, insertCase,
		customerID,                   // customer_id
		projectID,                    // project_id
		rec.ApplicationDate,          // application_date
		rec.CustomerName,             // customer_name
		rec.NationalID,               // national_id
		rec.BirthDate,                // birth_date
		rec.IDIssueDate,              // id_issue_date
		rec.IDIssueType,              // id_issue_type
		rec.IDIssueCity,              // id_issue_city
		rec.MaritalStatus,            // marital_status
		rec.MobilePhone,              // mobile_phone
		rec.OtherNote,                // other_note
		rec.HomeCity,                 // home_city
		rec.HomePhone,                // home_phone
		rec.CurrentAddress,           // current_address
		rec.CurrentPhone,             // current_phone
		rec.CompanyName,              // company_name
		rec.CompanyPhone,             // company_phone
		rec.CompanyExt,               // company_ext
		rec.CompanyAddress,           // company_address
		rec.JobTitle,                 // job_title
		rec.MonthlySalary,            // monthly_salary
		rec.SeniorityYear,            // seniority_year
		rec.CardInfo,                 // card_info
		rec.CardBank,                 // card_bank
		rec.CardExpiry,               // card_expiry
		rec.Contact1Name,             // contact1_name
		rec.Contact1Relationship,     // contact1_relationship
		rec.Contact1Phone,            // contact1_phone
		rec.Contact1IsConfidential,   // contact1_is_confidential
		rec.Contact2Name,             // contact2_name
		rec.Contact2Relationship,     // contact2_relationship
		rec.Contact2Phone,            // contact2_phone
		rec.Contact2IsConfidential,   // contact2_is_confidential
		rec.Contact3Name,             // contact3_name
		rec.Contact3Relationship,     // contact3_relationship
		rec.Contact3Phone,            // contact3_phone
		rec.Contact3IsConfidential,   // contact3_is_confidential
		rec.Guarantor1Name,           // guarantor1_name
		rec.Guarantor1NationalID,     // guarantor1_national_id
		rec.Guarantor1Phone,          // guarantor1_phone
		rec.Guarantor1Relationship,   // guarantor1_relationship
		rec.Guarantor1IDIssueDate,    // guarantor1_id_issue_date
		rec.Guarantor1IDIssueType,    // guarantor1_id_issue_type
		rec.Guarantor1BirthDate,      // guarantor1_birth_date
		rec.Guarantor1IDIssueCity,    // guarantor1_id_issue_city
		rec.Guarantor1CurrentAddress, // guarantor1_current_address
		rec.Guarantor1CurrentPhone,   // guarantor1_current_phone
		rec.Guarantor1HomeCity,       // guarantor1_home_address (對應 HomeCity)
		rec.Guarantor1HomePhone,      // guarantor1_home_phone
		rec.Guarantor1CompanyName,    // guarantor1_company_name
		rec.Guarantor1JobTitle,       // guarantor1_job_title
		rec.Guarantor1SeniorityYear,  // guarantor1_seniority_year
		rec.Guarantor1CompanyAddress, // guarantor1_company_address
		rec.Guarantor1CompanyPhone,   // guarantor1_company_phone
		rec.Guarantor1CompanyExt,     // guarantor1_company_ext
		rec.Guarantor1MonthlySalary,  // guarantor1_monthly_salary
		rec.Guarantor2Name,           // guarantor2_name
		rec.Guarantor2NationalID,     // guarantor2_national_id
		rec.Guarantor2Phone,          // guarantor2_phone
		rec.Guarantor2Relationship,   // guarantor2_relationship
		rec.Guarantor2IDIssueDate,    // guarantor2_id_issue_date
		rec.Guarantor2IDIssueType,    // guarantor2_id_issue_type
		rec.Guarantor2BirthDate,      // guarantor2_birth_date
		rec.Guarantor2IDIssueCity,    // guarantor2_id_issue_city
		rec.Guarantor2CurrentAddress, // guarantor2_current_address
		rec.Guarantor2CurrentPhone,   // guarantor2_current_phone
		rec.Guarantor2HomeCity,       // guarantor2_home_address (對應 HomeCity)
		rec.Guarantor2HomePhone,      // guarantor2_home_phone
		rec.Guarantor2CompanyName,    // guarantor2_company_name
		rec.Guarantor2JobTitle,       // guarantor2_job_title
		rec.Guarantor2SeniorityYear,  // guarantor2_seniority_year
		rec.Guarantor2CompanyAddress, // guarantor2_company_address
		rec.Guarantor2CompanyPhone,   // guarantor2_company_phone
		rec.Guarantor2CompanyExt,     // guarantor2_company_ext
		rec.Guarantor2MonthlySalary,  // guarantor2_monthly_salary
		nil,                          // product_price (設為 NULL)
		rec.ProductQuantity,          // product_quantity
		rec.InstAmountDue,            // inst_amount_due
		rec.ProductPrice,             // loan_amount (D35 商品總價)
		rec.TotalInstallment,         // loan_term
		rec.TotalAmount,              // accounts_receivable (F35 分期總金額)
	)

	if err != nil {
		return 0, fmt.Errorf("create case from excel: %w", err)
	}

	caseID, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get case last insert id: %w", err)
	}

	return caseID, nil
}

// CreateApplicationCase 直接建立申請案件（POST API）
func (h *FileUploadHandler) CreateApplicationCase(c *gin.Context) {
	var req dto.ApplicationExcelRow

	// 解析 JSON body
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_request",
			"message": "請求格式錯誤: " + err.Error(),
		})
		return
	}

	// 驗證必填欄位
	if err := validateApplicationRequired(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_error",
			"message": err.Error(),
		})
		return
	}

	ctx := c.Request.Context()

	// 1. 建立 customer 記錄
	customerID, err := h.createCustomerFromApplicationExcel(ctx, req)
	if err != nil {
		log.Printf("[ERROR] 建立客戶失敗: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "create_customer_failed",
			"message": "建立客戶資料失敗: " + err.Error(),
		})
		return
	}

	log.Printf("[INFO] 成功建立客戶 ID: %d\n", *customerID)

	// 2. 建立 case 記錄（草稿狀態）
	caseID, err := h.createCaseFromApplicationExcel(ctx, 0, int64(*customerID), req)
	if err != nil {
		log.Printf("[ERROR] 建立案件失敗: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "create_case_failed",
			"message": "建立案件資料失敗: " + err.Error(),
		})
		return
	}

	log.Printf("[INFO] 成功建立案件 ID: %d\n", caseID)

	// 3. 回傳成功結果
	c.JSON(http.StatusCreated, gin.H{
		"status":      "success",
		"message":     "申請案件建立成功",
		"case_id":     caseID,
		"customer_id": *customerID,
		"data": gin.H{
			"application_date": req.ApplicationDate,
			"customer_name":    req.CustomerName,
			"national_id":      req.NationalID,
			"case_id":          caseID,
			"customer_id":      *customerID,
		},
	})
}

// validateApplicationRequired 驗證申請案件必填欄位
func validateApplicationRequired(req *dto.ApplicationExcelRow) error {
	// 申請人基本資料（必填）
	if req.ApplicationDate == "" {
		return fmt.Errorf("application_date（申請日期）為必填欄位")
	}
	if req.CustomerName == "" {
		return fmt.Errorf("customer_name（申請人姓名）為必填欄位")
	}
	if req.NationalID == "" {
		return fmt.Errorf("national_id（身份證字號）為必填欄位")
	}
	if req.BirthDate == "" {
		return fmt.Errorf("birth_date（出生日期）為必填欄位")
	}

	// 聯絡人1（必填）
	if req.Contact1Name == "" {
		return fmt.Errorf("contact1_name（聯絡人1姓名）為必填欄位")
	}
	if req.Contact1Relationship == "" {
		return fmt.Errorf("contact1_relationship（聯絡人1關係）為必填欄位")
	}
	if req.Contact1Phone == "" {
		return fmt.Errorf("contact1_phone（聯絡人1電話）為必填欄位")
	}

	// 聯絡人2（必填）
	if req.Contact2Name == "" {
		return fmt.Errorf("contact2_name（聯絡人2姓名）為必填欄位")
	}
	if req.Contact2Relationship == "" {
		return fmt.Errorf("contact2_relationship（聯絡人2關係）為必填欄位")
	}
	if req.Contact2Phone == "" {
		return fmt.Errorf("contact2_phone（聯絡人2電話）為必填欄位")
	}

	// 商品資料（必填）
	if req.ProductPrice == nil || *req.ProductPrice <= 0 {
		return fmt.Errorf("product_price（商品價格）為必填欄位且必須大於0")
	}
	if req.ProductQuantity == nil || *req.ProductQuantity <= 0 {
		return fmt.Errorf("product_quantity（商品數量）為必填欄位且必須大於0")
	}
	if req.InstAmountDue == nil || *req.InstAmountDue <= 0 {
		return fmt.Errorf("inst_amount_due（每期應繳金額）為必填欄位且必須大於0")
	}

	return nil
}
