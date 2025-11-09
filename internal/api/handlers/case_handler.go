package handlers

import (
	"database/sql"
	"fmt"
	"lightpay-backend/internal/application/dto"
	"lightpay-backend/internal/application/service"
	"lightpay-backend/internal/domain/repositories"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type CaseHandler struct {
	caseService        *service.CaseService
	contractService    *service.ContractService
	contractServiceURL string
	dbrepo             repositories.DatabaseRepo
}

func NewCaseHandler(caseService *service.CaseService, contractService *service.ContractService, dbrepo repositories.DatabaseRepo) *CaseHandler {
	return &CaseHandler{
		caseService:        caseService,
		contractService:    contractService,
		contractServiceURL: os.Getenv("CONTRACT_SERVICE_URL"),
		dbrepo:             dbrepo,
	}
}

// validateApplicationExcelRow 驗證申請表必填欄位（統一驗證邏輯）
func validateApplicationExcelRow(req *dto.ApplicationExcelRow) []string {
	var missingFields []string

	// 基本資料
	if req.ApplicationDate == "" {
		missingFields = append(missingFields, "申請日期(application_date)")
	}
	if req.CustomerName == "" {
		missingFields = append(missingFields, "申請人姓名(customer_name)")
	}
	if req.NationalID == "" {
		missingFields = append(missingFields, "身份證字號(national_id)")
	}
	if req.BirthDate == "" {
		missingFields = append(missingFields, "出生日期(birth_date)")
	}
	if req.IDIssueDate == nil || *req.IDIssueDate == "" {
		missingFields = append(missingFields, "身分證補換發日期(id_issue_date)")
	}
	if req.IDIssueType == nil || *req.IDIssueType == "" {
		missingFields = append(missingFields, "初補換發(id_issue_type)")
	}
	if req.IDIssueCity == nil || *req.IDIssueCity == "" {
		missingFields = append(missingFields, "發證縣市(id_issue_city)")
	}
	if req.MobilePhone == nil || *req.MobilePhone == "" {
		missingFields = append(missingFields, "行動電話(mobile_phone)")
	}
	if req.HomeCity == nil || *req.HomeCity == "" {
		missingFields = append(missingFields, "戶籍地址(home_city)")
	}
	if req.HomePhone == nil || *req.HomePhone == "" {
		missingFields = append(missingFields, "戶籍電話(home_phone)")
	}
	if req.CurrentAddress == nil || *req.CurrentAddress == "" {
		missingFields = append(missingFields, "現住地址(current_address)")
	}
	if req.CurrentPhone == nil || *req.CurrentPhone == "" {
		missingFields = append(missingFields, "現住電話(current_phone)")
	}
	if req.CompanyName == nil || *req.CompanyName == "" {
		missingFields = append(missingFields, "公司名稱(company_name)")
	}
	if req.CompanyPhone == nil || *req.CompanyPhone == "" {
		missingFields = append(missingFields, "公司電話(company_phone)")
	}
	if req.CompanyAddress == nil || *req.CompanyAddress == "" {
		missingFields = append(missingFields, "公司地址(company_address)")
	}
	if req.JobTitle == nil || *req.JobTitle == "" {
		missingFields = append(missingFields, "職稱(job_title)")
	}
	if req.MonthlySalary == nil || *req.MonthlySalary == "" {
		missingFields = append(missingFields, "月薪(monthly_salary)")
	}
	if req.SeniorityYear == nil || *req.SeniorityYear == "" {
		missingFields = append(missingFields, "年資(seniority_year)")
	}

	// 聯絡人
	if req.Contact1Name == "" {
		missingFields = append(missingFields, "聯絡人1姓名(contact1_name)")
	}
	if req.Contact1Relationship == "" {
		missingFields = append(missingFields, "聯絡人1關係(contact1_relationship)")
	}
	if req.Contact1Phone == "" {
		missingFields = append(missingFields, "聯絡人1電話(contact1_phone)")
	}
	if req.Contact2Name == "" {
		missingFields = append(missingFields, "聯絡人2姓名(contact2_name)")
	}
	if req.Contact2Relationship == "" {
		missingFields = append(missingFields, "聯絡人2關係(contact2_relationship)")
	}
	if req.Contact2Phone == "" {
		missingFields = append(missingFields, "聯絡人2電話(contact2_phone)")
	}

	// 分期付款買賣契約書
	if req.ProductName == nil || *req.ProductName == "" {
		missingFields = append(missingFields, "商品名稱/型號/規格(product_name)")
	}
	if req.ProductPrice == nil {
		missingFields = append(missingFields, "商品總價(product_price)")
	}
	if req.ProductQuantity == nil {
		missingFields = append(missingFields, "數量(product_quantity)")
	}
	if req.InstAmountDue == nil {
		missingFields = append(missingFields, "每期應繳金額(inst_amount_due)")
	}

	return missingFields
}

// GetCaseList 獲取案件列表
// GET /api/v1/cases?page=1&page_size=20
func (h *CaseHandler) GetCaseList(c *gin.Context) {
	var req struct {
		Page         int    `form:"page" binding:"required,min=1"`
		Size         int    `form:"page_size" binding:"required,min=1,max=200"`
		CaseSerial   string `form:"case_serial_number"`
		CustomerName string `form:"customer_name"`
		ProjectID    *int   `form:"project_id"`
		CaseStatus   *int   `form:"case_status"`
		DepartmentID *int   `form:"department_id"`
		SalesID      *int   `form:"sales_id"`
		OrderBy      string `form:"order_by"`
	}

	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "查詢參數格式錯誤",
			Errors:  err.Error(),
		})
		return
	}

	offset := (req.Page - 1) * req.Size

	// 處理排序參數
	orderBy := "c.case_serial_number DESC"
	if req.OrderBy == "asc" {
		orderBy = "c.case_serial_number ASC"
	} else if req.OrderBy == "desc" {
		orderBy = "c.case_serial_number DESC"
	}

	filter := dto.CaseListFilter{
		CaseSerial:   strings.TrimSpace(req.CaseSerial),
		CustomerName: strings.TrimSpace(req.CustomerName),
		ProjectID:    req.ProjectID,
		CaseStatus:   req.CaseStatus,
		DepartmentID: req.DepartmentID,
		SalesID:      req.SalesID,
	}

	response, err := h.caseService.GetCaseList(offset, req.Size, filter, orderBy)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "無法取得案件列表",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code: 200,
		Data: response,
	})
}

// GetCaseById 獲取案件詳情
// GET /api/v1/cases/:case_id
func (h *CaseHandler) GetCaseById(c *gin.Context) {
	caseID, err := strconv.Atoi(c.Param("case_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "案件ID格式錯誤",
		})
		return
	}

	caseDetail, exists, err := h.caseService.GetCaseByID(caseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "查詢失敗",
			"error":   err.Error(),
		})
		return
	}

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "id not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "獲取案件詳情成功",
		"data":    caseDetail,
	})
}

// CreateCase 建立新案件
// POST /api/v1/cases
func (h *CaseHandler) CreateCase(c *gin.Context) {
	var req dto.ApplicationExcelRow
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "JSON 格式錯誤",
			Errors:  err.Error(),
		})
		return
	}

	// 使用統一的驗證邏輯
	missingFields := validateApplicationExcelRow(&req)
	if len(missingFields) > 0 {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40002,
			Message: "必填欄位缺失",
			Errors:  "必填欄位缺少: " + strings.Join(missingFields, ", "),
		})
		return
	}

	// 呼叫 service 層建立申請案件
	err := h.caseService.CreateApplicationCase(c.Request.Context(), &req)
	if err != nil {
		log.Printf("[ERROR] CreateCase failed: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "建立申請案件失敗",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "申請案件建立成功",
		Data: gin.H{
			"customer_name":    req.CustomerName,
			"application_date": req.ApplicationDate,
			"customer_id":      req.CustomerID,
		},
	})
}

// UpdateCase 更新案件資訊
// PUT /api/v1/cases/:case_id
func (h *CaseHandler) UpdateCase(c *gin.Context) {
	// 1. 解析 caseId
	idStr := c.Param("case_id")
	caseID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    40001,
			"message": "caseId 格式錯誤",
			"errors":  err.Error(),
		})
		return
	}

	// 2. 綁定輸入
	var req dto.UpdateCaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    40002,
			"message": "參數錯誤",
			"errors":  err.Error(),
		})
		return
	}

	// 3. 呼叫 Service 更新
	err = h.caseService.UpdateCase(caseID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    50002,
			"message": "更新失敗",
			"errors":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "更新成功",
	})
}

// UpdateCaseStatus 更新案件狀態
// PATCH /api/v1/cases/:case_id
func (h *CaseHandler) UpdateCaseStatus(c *gin.Context) {
	// 1. 解析 caseId
	idStr := c.Param("case_id")
	caseID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    40001,
			"message": "caseId 格式錯誤",
			"errors":  err.Error(),
		})
		return
	}

	// 2. 綁定請求
	var req dto.UpdateCaseStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    40001,
			"message": "請提供正確的 status",
			"errors":  err.Error(),
		})
		return
	}

	// 3. 呼叫 Service 更新狀態
	err = h.caseService.UpdateCaseStatus(caseID, req.CaseStatus)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    40401,
				"message": "找不到該案件",
				"errors":  err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    50001,
			"message": "更新案件狀態失敗",
			"errors":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"case_id": caseID,
			"status":  req.CaseStatus,
		},
		// "message": "狀態更新成功",
	})
}

// DeleteCase 刪除案件
// DELETE /api/v1/cases/delete/:case_serial_number
func (h *CaseHandler) DeleteCase(c *gin.Context) {
	caseSerial := c.Param("case_serial_number")
	if caseSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    40001,
			"message": "缺少 case_serial_number 參數",
			"errors":  "case_serial_number is required",
		})
		return
	}

	err := h.caseService.DeleteCase(caseSerial)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    50001,
			"message": "刪除案件失敗",
			"errors":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "案件刪除成功",
	})
}

// ApproveCase 核准案件
// PUT /api/v1/cases/:case_id/approve
func (h *CaseHandler) ApproveCase(c *gin.Context) {
	// 1. 解析 caseId
	idStr := c.Param("case_id")
	caseID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    40001,
			"message": "caseId 格式錯誤",
			"errors":  err.Error(),
		})
		return
	}

	// 2. 查詢案件詳情
	caseDetail, exists, err := h.caseService.GetCaseByID(caseID)
	if err != nil || !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    40401,
			"message": "找不到該案件",
			"errors":  err,
		})
		return
	}

	// 3. 計算每期應繳金額(用於合約) - 使用 math.Pow 確保精度與 singda-backend 一致
	var instAmountDue int
	loanAmount := float64(caseDetail.LoanAmount)
	loanTerm := float64(caseDetail.LoanTerm)
	interestRate := caseDetail.InterestRate
	monthlyRate := interestRate / 12.0 / 100.0

	if monthlyRate > 0 {
		// 使用 math.Pow 替代手動迴圈計算，確保精度
		amt := loanAmount * monthlyRate * math.Pow(1+monthlyRate, loanTerm) / (math.Pow(1+monthlyRate, loanTerm) - 1)
		instAmountDue = int(math.Round(amt)) // 使用 math.Round 確保四捨五入精度
	} else {
		instAmountDue = int(loanAmount / loanTerm)
	}

	totalAmount := instAmountDue * caseDetail.LoanTerm

	// 4. 組裝合約請求
	contractReq := &dto.CreateContractRequest{
		Signatory: dto.SignatoryInput{
			CustomerID:          caseDetail.Customer.ID,
			Name:                caseDetail.Customer.Name,
			NationalIDNumber:    caseDetail.Customer.NationalIDNumber,
			IDType:              &caseDetail.Customer.IDType,
			BirthDate:           caseDetail.Customer.BirthDate,
			MobilePhone:         caseDetail.Customer.MobilePhone,
			RegistrationAddress: caseDetail.Customer.HouseholdAddress,
			CurrentAddress:      caseDetail.Customer.HomeAddress,
			RegAddrPhone:        caseDetail.Customer.HomePhone,
			CurrentAddrPhone:    caseDetail.Customer.HouseholdPhone,
			CompanyName:         caseDetail.Customer.CompanyName,
			JobTitle:            caseDetail.Customer.JobTitle,
			AnnualIncome:        convertFloatToIntPtr(caseDetail.Customer.AnnualIncome),
			MonthlyIncome:       convertFloatToIntPtr(caseDetail.Customer.MonthlyIncome),
			CompanyAddress:      caseDetail.Customer.CompanyAddress,
			CompanyPhone:        caseDetail.Customer.CompanyPhone,
		},
		Deed: dto.DeedInput{
			ProductName:      &caseDetail.ProjectName,
			SalesName:        &caseDetail.SalesName,
			TotalInstallment: &caseDetail.LoanTerm,
			InstAmountDue:    &instAmountDue,
			TotalAmount:      &totalAmount,
		},
		Contacts: []dto.ContactInput{},
	}

	// 加入聯絡人資訊
	if caseDetail.Contact1Name != "" {
		contact1 := dto.ContactInput{
			ContactName: caseDetail.Contact1Name,
		}
		if caseDetail.Contact1Phone != "" {
			phone := caseDetail.Contact1Phone
			if strings.HasPrefix(phone, "09") {
				contact1.MobilePhone = &phone
			} else {
				contact1.CurrentAddrPhone = &phone
			}
		}
		contractReq.Contacts = append(contractReq.Contacts, contact1)
	}

	if caseDetail.Contact2Name != "" {
		contact2 := dto.ContactInput{
			ContactName: caseDetail.Contact2Name,
		}
		if caseDetail.Contact2Phone != "" {
			phone := caseDetail.Contact2Phone
			if strings.HasPrefix(phone, "09") {
				contact2.MobilePhone = &phone
			} else {
				contact2.CurrentAddrPhone = &phone
			}
		}
		contractReq.Contacts = append(contractReq.Contacts, contact2)
	}

	// 5. 呼叫 ContractService 建立合約
	contractID, err := h.contractService.CreateContract(contractReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    50001,
			"message": "無法建立合約",
			"errors":  err.Error(),
		})
		return
	}

	// 6. 呼叫 CaseService 核准案件並生成序號
	caseSerial, err := h.caseService.ApproveCase(caseID, contractID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "案件核准失敗",
			Errors:  err.Error(),
		})
		return
	}

	// 7. 生成合約 URL（照 singda-backend 方式）
	contractURL := fmt.Sprintf("%s/#/%d", h.contractServiceURL, contractID)

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "案件已核准",
		"data": gin.H{
			"case_serial_number": caseSerial,
			"contract_url":       contractURL,
		},
	})
}

// convertFloatToIntPtr 將 *float64 轉換為 *int
func convertFloatToIntPtr(f *float64) *int {
	if f == nil {
		return nil
	}
	v := int(*f)
	return &v
}

// UpdateDisbursement 更新撥款資料並產生還款表
// PUT /api/v1/cases/:case_id/disbursement
func (h *CaseHandler) UpdateDisbursement(c *gin.Context) {
	// 1. 解析 caseId
	idStr := c.Param("case_id")
	caseID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    40001,
			"message": "caseId 格式錯誤",
			"errors":  err.Error(),
		})
		return
	}

	// 2. 綁定請求
	var req dto.DisbursementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    40002,
			"message": "參數錯誤",
			"errors":  err.Error(),
		})
		return
	}

	// 3. 呼叫 Service 更新撥款並產生invoice
	err = h.caseService.UpdateDisbursement(caseID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    50001,
			"message": "更新撥款資料失敗",
			"errors":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "撥款資料更新成功",
		Data:    nil,
	})
}

// UpdateDisbursementData 更新撥款資料（不產生還款表）
// PUT /api/v1/cases/:case_id/disbursement_data
func (h *CaseHandler) UpdateDisbursementData(c *gin.Context) {
	// 1. 解析 caseId
	idStr := c.Param("case_id")
	caseID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    40001,
			"message": "caseId 格式錯誤",
			"errors":  err.Error(),
		})
		return
	}

	// 2. 綁定請求
	var req dto.DisbursementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    40002,
			"message": "參數錯誤",
			"errors":  err.Error(),
		})
		return
	}

	// 3. 呼叫 Service 更新撥款資料（不產生invoice）
	err = h.caseService.UpdateDisbursementDataOnly(caseID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    50001,
			"message": "更改撥款資料失敗",
			"errors":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "撥款資料更改成功",
		Data:    nil,
	})
}

// GetRepaymentSchedule 獲取還款表試算
// GET /api/v1/cases/:case_id/repayment_schedule
func (h *CaseHandler) GetRepaymentSchedule(c *gin.Context) {
	// 1. 解析 caseId
	idStr := c.Param("case_id")
	caseID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "caseId 參數錯誤",
			Errors:  err.Error(),
		})
		return
	}

	// 2. 呼叫 Service 計算還款表
	response, err := h.caseService.GetRepaymentSchedule(caseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    50001,
			"message": "無法計算還款表",
			"errors":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "取得還款試算表成功",
		Data:    response,
	})
}

// GetInvoicesByCase 獲取案件的發票列表
// GET /api/v1/cases/:case_id/invoices
func (h *CaseHandler) GetInvoicesByCase(c *gin.Context) {
	// 1. 解析 caseId
	idStr := c.Param("case_id")
	caseID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40003,
			Message: "查詢參數格式錯誤",
			Errors:  err.Error(),
		})
		return
	}

	// 2. 呼叫 Service
	response, err := h.caseService.GetInvoicesByCase(caseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50004,
			Message: "無法取得該案件帳單列表",
			Errors:  err.Error(),
		})
		return
	}

	// 3. 按照 singda-backend 的格式回傳：data 為物件，包含 items 和 total
	c.JSON(http.StatusOK, dto.SuccessResponse{
		Data: gin.H{
			"total": response.Total,
			"items": response.Items,
		},
	})
}

// DeleteCaseByID 根據案件ID刪除案件及其發票
// DELETE /api/v1/cases/:case_id
func (h *CaseHandler) DeleteCaseByID(c *gin.Context) {
	// 1. 解析 case_id
	idStr := c.Param("case_id")
	caseID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "無效的 case_id 格式",
			Errors:  "case_id must be a valid integer",
		})
		return
	}

	// 2. 呼叫 Service 刪除
	deleted, err := h.caseService.DeleteCaseByID(caseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "刪除案件時發生錯誤",
			Errors:  err.Error(),
		})
		return
	}

	// 3. 檢查是否有刪除
	if !deleted {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Code:    40401,
			Message: "找不到要刪除的案件",
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "案件及帳單刪除成功",
		Data:    gin.H{"case_id": caseID},
	})
}
