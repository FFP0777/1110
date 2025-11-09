package util

const (
	// 成功
	CodeSuccess = 200

	// 4xx 客戶端錯誤
	CodeBadRequest         = 40001 // 請求格式錯誤
	CodeUnauthorized       = 40002 // 未認證
	CodeForbidden          = 40003 // 權限不足
	CodeNotFound           = 40004 // 資源不存在
	CodeConflict           = 40005 // 資源衝突
	CodeValidationFailed   = 40006 // 驗證失敗
	CodeInvalidCredentials = 40007 // 憑證錯誤

	// 認證相關錯誤 401xx
	CodeMissingAuthHeader  = 40101 // 缺少認證標頭
	CodeInvalidAuthFormat  = 40102 // 認證格式錯誤
	CodeInvalidToken       = 40103 // 無效token
	CodeTokenExpired       = 40104 // token過期
	CodeMissingTokenField  = 40105 // token缺少必要欄位
	CodeVerificationFailed = 40106 // 驗證碼錯誤

	// 權限相關錯誤 403xx
	CodeInsufficientPrivileges = 40301 // 權限不足
	CodeNoUserRoles            = 40302 // 無用戶角色
	CodeInvalidRoleFormat      = 40303 // 角色格式錯誤
	CodeRoleNotFound           = 40304 // 角色不存在

	// 資源不存在錯誤 404xx
	CodeStaffNotFound     = 40401 // 員工不存在
	CodeRoleNotExists     = 40402 // 角色不存在
	CodeCommunityNotFound = 40403 // 社區不存在
	CodePropertyNotFound  = 40404 // 物件不存在
	CodeLandlordNotFound  = 40405 // 房東不存在
	CodeLeaseNotFound     = 40406 // 租約不存在

	// 衝突錯誤 409xx
	CodeRoleAlreadyAssigned = 40901 // 角色已分配
	CodeStaffAlreadyExists  = 40902 // 員工已存在
	CodeDuplicateResource   = 40903 // 資源重複

	// 5xx 伺服器錯誤
	CodeInternalError        = 50001 // 內部伺服器錯誤
	CodeDatabaseError        = 50002 // 資料庫錯誤
	CodeExternalAPIError     = 50003 // 外部API錯誤
	CodeFileOperationError   = 50004 // 檔案操作錯誤
	CodeTokenGenerationError = 50005 // Token生成錯誤
	CodeHashingError         = 50006 // 密碼雜湊錯誤
	CodeSMSError             = 50007 // 簡訊服務錯誤
)

// 錯誤訊息映射
var ErrorMessages = map[int]string{
	// 成功
	CodeSuccess: "操作成功",

	// 4xx 客戶端錯誤
	CodeBadRequest:         "請求格式錯誤",
	CodeUnauthorized:       "未認證用戶",
	CodeForbidden:          "權限不足",
	CodeNotFound:           "資源不存在",
	CodeConflict:           "資源衝突",
	CodeValidationFailed:   "驗證失敗",
	CodeInvalidCredentials: "憑證錯誤",

	// 認證相關錯誤
	CodeMissingAuthHeader:  "缺少認證",
	CodeInvalidAuthFormat:  "認證格式錯誤",
	CodeInvalidToken:       "無效的認證token",
	CodeTokenExpired:       "認證token已過期",
	CodeMissingTokenField:  "認證token缺少必要欄位",
	CodeVerificationFailed: "驗證碼錯誤",

	// 權限相關錯誤
	CodeInsufficientPrivileges: "權限不足",
	CodeNoUserRoles:            "用戶沒有任何角色",
	CodeInvalidRoleFormat:      "用戶角色信息格式錯誤",
	CodeRoleNotFound:           "角色不存在",

	// 資源不存在錯誤
	CodeStaffNotFound:     "找不到指定的員工",
	CodeRoleNotExists:     "找不到指定的角色",
	CodeCommunityNotFound: "找不到指定的社區",
	CodePropertyNotFound:  "找不到指定的物件",
	CodeLandlordNotFound:  "找不到指定的房東",
	CodeLeaseNotFound:     "找不到指定的租約",

	// 衝突錯誤
	CodeRoleAlreadyAssigned: "角色已分配給該員工",
	CodeStaffAlreadyExists:  "員工已存在",
	CodeDuplicateResource:   "資源重複",

	// 5xx 伺服器錯誤
	CodeInternalError:        "內部伺服器錯誤",
	CodeDatabaseError:        "資料庫操作失敗",
	CodeExternalAPIError:     "外部服務調用失敗",
	CodeFileOperationError:   "檔案操作失敗",
	CodeTokenGenerationError: "認證token生成失敗",
	CodeHashingError:         "密碼處理失敗",
	CodeSMSError:             "簡訊服務失敗",
}

// 獲取錯誤訊息
func GetErrorMessage(code int) string {
	if message, exists := ErrorMessages[code]; exists {
		return message
	}
	return "未知錯誤"
}

// 錯誤回應結構
type ErrorResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
}

// 成功回應結構
type SuccessResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// 便利函數：創建錯誤回應
func NewErrorResponse(code int, details interface{}, errors interface{}) ErrorResponse {
	return ErrorResponse{
		Code:    code,
		Message: GetErrorMessage(code),
		Details: details,
		Errors:  errors,
	}
}

// 便利函數：創建成功回應
func NewSuccessResponse(message string, data interface{}) SuccessResponse {
	return SuccessResponse{
		Code:    CodeSuccess,
		Message: message,
		Data:    data,
	}
}

// 便利函數：快速創建常用錯誤回應
func BadRequestError(details interface{}) ErrorResponse {
	return NewErrorResponse(CodeBadRequest, details, nil)
}

func UnauthorizedError(details interface{}) ErrorResponse {
	return NewErrorResponse(CodeUnauthorized, details, nil)
}

func ForbiddenError(details interface{}) ErrorResponse {
	return NewErrorResponse(CodeForbidden, details, nil)
}

func NotFoundError(details interface{}) ErrorResponse {
	return NewErrorResponse(CodeNotFound, details, nil)
}

func ConflictError(details interface{}) ErrorResponse {
	return NewErrorResponse(CodeConflict, details, nil)
}

func ValidationFailedError(details interface{}) ErrorResponse {
	return NewErrorResponse(CodeValidationFailed, details, nil)
}

func InvalidCredentialsError() ErrorResponse {
	return NewErrorResponse(CodeInvalidCredentials, nil, nil)
}

// 認證相關錯誤
func MissingAuthHeaderError() ErrorResponse {
	return NewErrorResponse(CodeMissingAuthHeader, nil, nil)
}

func InvalidAuthFormatError() ErrorResponse {
	return NewErrorResponse(CodeInvalidAuthFormat, nil, nil)
}

func InvalidTokenError(errors interface{}) ErrorResponse {
	return NewErrorResponse(CodeInvalidToken, nil, errors)
}

func TokenExpiredError() ErrorResponse {
	return NewErrorResponse(CodeTokenExpired, nil, nil)
}

func MissingTokenFieldError() ErrorResponse {
	return NewErrorResponse(CodeMissingTokenField, nil, nil)
}

func VerificationFailedError() ErrorResponse {
	return NewErrorResponse(CodeVerificationFailed, nil, nil)
}

// 權限相關錯誤
func InsufficientPrivilegesError(details interface{}) ErrorResponse {
	return NewErrorResponse(CodeInsufficientPrivileges, details, nil)
}

func NoUserRolesError() ErrorResponse {
	return NewErrorResponse(CodeNoUserRoles, nil, nil)
}

func InvalidRoleFormatError(details interface{}) ErrorResponse {
	return NewErrorResponse(CodeInvalidRoleFormat, details, nil)
}

func RoleNotFoundError() ErrorResponse {
	return NewErrorResponse(CodeRoleNotFound, nil, nil)
}

// 資源不存在錯誤
func StaffNotFoundError() ErrorResponse {
	return NewErrorResponse(CodeStaffNotFound, nil, nil)
}

func RoleNotExistsError() ErrorResponse {
	return NewErrorResponse(CodeRoleNotExists, nil, nil)
}

func CommunityNotFoundError() ErrorResponse {
	return NewErrorResponse(CodeCommunityNotFound, nil, nil)
}

func PropertyNotFoundError() ErrorResponse {
	return NewErrorResponse(CodePropertyNotFound, nil, nil)
}

func LandlordNotFoundError() ErrorResponse {
	return NewErrorResponse(CodeLandlordNotFound, nil, nil)
}

func LeaseNotFoundError() ErrorResponse {
	return NewErrorResponse(CodeLeaseNotFound, nil, nil)
}

// 衝突錯誤
func RoleAlreadyAssignedError() ErrorResponse {
	return NewErrorResponse(CodeRoleAlreadyAssigned, nil, nil)
}

func StaffAlreadyExistsError() ErrorResponse {
	return NewErrorResponse(CodeStaffAlreadyExists, nil, nil)
}

func DuplicateResourceError() ErrorResponse {
	return NewErrorResponse(CodeDuplicateResource, nil, nil)
}

// 伺服器錯誤
func InternalServerError(errors interface{}) ErrorResponse {
	return NewErrorResponse(CodeInternalError, nil, errors)
}

func DatabaseError(errors interface{}) ErrorResponse {
	return NewErrorResponse(CodeDatabaseError, nil, errors)
}

func ExternalAPIError(errors interface{}) ErrorResponse {
	return NewErrorResponse(CodeExternalAPIError, nil, errors)
}

func FileOperationError(errors interface{}) ErrorResponse {
	return NewErrorResponse(CodeFileOperationError, nil, errors)
}

func TokenGenerationError(errors interface{}) ErrorResponse {
	return NewErrorResponse(CodeTokenGenerationError, nil, errors)
}

func HashingError(errors interface{}) ErrorResponse {
	return NewErrorResponse(CodeHashingError, nil, errors)
}

func SMSError(errors interface{}) ErrorResponse {
	return NewErrorResponse(CodeSMSError, nil, errors)
}

// 錯誤代碼分類檢查函數
func IsClientError(code int) bool {
	return code >= 40000 && code < 50000
}

func IsServerError(code int) bool {
	return code >= 50000 && code < 60000
}

func IsAuthError(code int) bool {
	return code >= 40100 && code < 40200
}

func IsPermissionError(code int) bool {
	return code >= 40300 && code < 40400
}

func IsNotFoundError(code int) bool {
	return code >= 40400 && code < 40500
}

func IsConflictError(code int) bool {
	return code >= 40900 && code < 41000
}

// 錯誤統計結構
type ErrorStats struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Count     int    `json:"count"`
	LastOccur string `json:"last_occur"`
}

// 錯誤分類映射
var ErrorCategories = map[string][]int{
	"client_errors": {
		CodeBadRequest, CodeUnauthorized, CodeForbidden, CodeNotFound,
		CodeConflict, CodeValidationFailed, CodeInvalidCredentials,
	},
	"auth_errors": {
		CodeMissingAuthHeader, CodeInvalidAuthFormat, CodeInvalidToken,
		CodeTokenExpired, CodeMissingTokenField, CodeVerificationFailed,
	},
	"permission_errors": {
		CodeInsufficientPrivileges, CodeNoUserRoles,
		CodeInvalidRoleFormat, CodeRoleNotFound,
	},
	"resource_errors": {
		CodeStaffNotFound, CodeRoleNotExists, CodeCommunityNotFound,
		CodePropertyNotFound, CodeLandlordNotFound, CodeLeaseNotFound,
	},
	"conflict_errors": {
		CodeRoleAlreadyAssigned, CodeStaffAlreadyExists, CodeDuplicateResource,
	},
	"server_errors": {
		CodeInternalError, CodeDatabaseError, CodeExternalAPIError,
		CodeFileOperationError, CodeTokenGenerationError,
		CodeHashingError, CodeSMSError,
	},
}

// 根據錯誤代碼獲取錯誤分類
func GetErrorCategory(code int) string {
	for category, codes := range ErrorCategories {
		for _, c := range codes {
			if c == code {
				return category
			}
		}
	}
	return "unknown"
}

// 獲取分類下的所有錯誤代碼
func GetErrorsByCategory(category string) []int {
	if codes, exists := ErrorCategories[category]; exists {
		return codes
	}
	return []int{}
}

// 驗證錯誤代碼是否有效
func IsValidErrorCode(code int) bool {
	_, exists := ErrorMessages[code]
	return exists
}

// 錯誤代碼範圍檢查
type ErrorCodeRange struct {
	Start int    `json:"start"`
	End   int    `json:"end"`
	Name  string `json:"name"`
	Desc  string `json:"description"`
}

// 錯誤代碼範圍定義
var ErrorCodeRanges = []ErrorCodeRange{
	{40001, 40099, "general_client", "一般客戶端錯誤"},
	{40100, 40199, "auth_errors", "認證相關錯誤"},
	{40300, 40399, "permission_errors", "權限相關錯誤"},
	{40400, 40499, "resource_errors", "資源不存在錯誤"},
	{40900, 40999, "conflict_errors", "衝突錯誤"},
	{50000, 59999, "server_errors", "伺服器錯誤"},
}

// 根據錯誤代碼獲取範圍信息
func GetErrorCodeRange(code int) *ErrorCodeRange {
	for _, r := range ErrorCodeRanges {
		if code >= r.Start && code <= r.End {
			return &r
		}
	}
	return nil
}

// HTTP狀態碼映射
var HTTPStatusMap = map[int]int{
	// 4xx 客戶端錯誤
	CodeBadRequest:         400,
	CodeUnauthorized:       401,
	CodeForbidden:          403,
	CodeNotFound:           404,
	CodeConflict:           409,
	CodeValidationFailed:   400,
	CodeInvalidCredentials: 401,

	// 認證相關錯誤
	CodeMissingAuthHeader:  401,
	CodeInvalidAuthFormat:  401,
	CodeInvalidToken:       401,
	CodeTokenExpired:       401,
	CodeMissingTokenField:  401,
	CodeVerificationFailed: 401,

	// 權限相關錯誤
	CodeInsufficientPrivileges: 403,
	CodeNoUserRoles:            403,
	CodeInvalidRoleFormat:      403,
	CodeRoleNotFound:           404,

	// 資源不存在錯誤
	CodeStaffNotFound:     404,
	CodeRoleNotExists:     404,
	CodeCommunityNotFound: 404,
	CodePropertyNotFound:  404,
	CodeLandlordNotFound:  404,
	CodeLeaseNotFound:     404,

	// 衝突錯誤
	CodeRoleAlreadyAssigned: 409,
	CodeStaffAlreadyExists:  409,
	CodeDuplicateResource:   409,

	// 5xx 伺服器錯誤
	CodeInternalError:        500,
	CodeDatabaseError:        500,
	CodeExternalAPIError:     502,
	CodeFileOperationError:   500,
	CodeTokenGenerationError: 500,
	CodeHashingError:         500,
	CodeSMSError:             502,
}

// 根據錯誤代碼獲取HTTP狀態碼
func GetHTTPStatus(code int) int {
	if status, exists := HTTPStatusMap[code]; exists {
		return status
	}
	// 默認根據前三位數字決定HTTP狀態碼
	if code >= 40000 && code < 50000 {
		return 400
	}
	if code >= 50000 && code < 60000 {
		return 500
	}
	return 500 // 默認伺服器錯誤
}

// 錯誤響應建構器
type ErrorResponseBuilder struct {
	code    int
	details interface{}
	errors  interface{}
}

func NewErrorBuilder(code int) *ErrorResponseBuilder {
	return &ErrorResponseBuilder{code: code}
}

func (b *ErrorResponseBuilder) WithDetails(details interface{}) *ErrorResponseBuilder {
	b.details = details
	return b
}

func (b *ErrorResponseBuilder) WithErrors(errors interface{}) *ErrorResponseBuilder {
	b.errors = errors
	return b
}

func (b *ErrorResponseBuilder) Build() ErrorResponse {
	return NewErrorResponse(b.code, b.details, b.errors)
}
