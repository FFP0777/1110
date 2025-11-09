package dbrepo

import (
	"context"
	"database/sql"
	"fmt"
	"lightpay-backend/internal/application/dto"
	"lightpay-backend/internal/domain/entities"
	"lightpay-backend/internal/domain/repositories"
	"log"
	"strings"

	"github.com/go-sql-driver/mysql"
)

// mysqlDBRepo 實作 DatabaseRepo 介面
type mysqlDBRepo struct {
	DB *sql.DB
}

// NewMySQLRepo creates a new MySQL repository
func NewMySQLRepo(db *sql.DB) repositories.DatabaseRepo {
	return &mysqlDBRepo{
		DB: db,
	}
}

// Connection returns the database connection
func (m *mysqlDBRepo) Connection() *sql.DB {
	return m.DB
}

// HealthCheck performs a health check
func (m *mysqlDBRepo) HealthCheck(ctx context.Context) error {
	return m.DB.PingContext(ctx)
}

// Staff operations
func (m *mysqlDBRepo) CreateStaff(ctx context.Context, req *dto.CreateStaffRequest) (int, error) {
	// 使用 NULLIF(TRIM(?), '') 處理 staff_no 空字串，與 singda-backend 一致
	query := `INSERT INTO staff (staff_no, staff_name, department_id, email, phone) VALUES (NULLIF(TRIM(?), ''), ?, ?, ?, ?)`

	var deptID interface{}
	if req.DepartmentID != nil {
		deptID = *req.DepartmentID
	} else {
		deptID = nil
	}

	log.Printf("[CreateStaff Repository] SQL: %s", query)
	log.Printf("[CreateStaff Repository] Values: StaffNo=%s, Name=%s, DeptID=%v, Email=%s, Phone=%s",
		req.StaffNo, req.Name, deptID, req.Email, req.Phone)

	result, err := m.DB.ExecContext(ctx, query, req.StaffNo, req.Name, deptID, req.Email, req.Phone)
	if err != nil {
		return 0, fmt.Errorf("failed to create staff: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert id: %w", err)
	}

	log.Printf("[CreateStaff Repository] Created staff with ID: %d", id)

	return int(id), nil
}

func (m *mysqlDBRepo) GetStaffByID(ctx context.Context, staffID int) (*dto.StaffDetailResponse, error) {
	query := `
		SELECT 
			s.id,
			COALESCE(s.staff_no, '') AS staff_no,
			s.staff_name,
			s.department_id,
			COALESCE(MIN(r.id), 0) AS role_id,
			COALESCE(MIN(r.name), '') AS role_name,
			COALESCE(s.phone, '') AS phone,
			COALESCE(s.email, '') AS email
		FROM staff s
		LEFT JOIN project_staff_roles psr ON psr.staff_id = s.id
		LEFT JOIN roles r ON r.id = psr.role_id
		WHERE s.id = ?
		GROUP BY s.id, s.staff_no, s.staff_name, s.department_id, s.phone, s.email
		LIMIT 1
	`

	var staff dto.StaffDetailResponse
	var deptID sql.NullInt64

	err := m.DB.QueryRowContext(ctx, query, staffID).Scan(
		&staff.ID,
		&staff.StaffNo,
		&staff.StaffName,
		&deptID,
		&staff.RoleID,
		&staff.RoleName,
		&staff.Phone,
		&staff.Email,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get staff by id: %w", err)
	}

	// Handle NULL department_id
	if deptID.Valid {
		deptIDInt := int(deptID.Int64)
		staff.DepartmentID = &deptIDInt
	}

	return &staff, nil
}

func (m *mysqlDBRepo) QueryStaffList(ctx context.Context, offset, limit int, roleID *int, deptID *int) (*dto.StaffListResponse, error) {
	where := "1=1"
	args := make([]interface{}, 0)

	if roleID != nil && *roleID > 0 {
		where += " AND psr.role_id = ?"
		args = append(args, *roleID)
	}
	if deptID != nil && *deptID > 0 {
		where += " AND s.department_id = ?"
		args = append(args, *deptID)
	}

	// Get total count
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM (
			SELECT s.id
			FROM staff s
			LEFT JOIN project_staff_roles psr ON psr.staff_id = s.id
			LEFT JOIN roles r ON r.id = psr.role_id
			WHERE %s
			GROUP BY s.id
		) t
	`, where)

	var total int
	err := m.DB.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to get total count: %w", err)
	}

	// Get staff list with role info
	listQuery := fmt.Sprintf(`
		SELECT
			s.id,
			COALESCE(s.staff_no, '') AS staff_no,
			s.staff_name,
			s.department_id,
			COALESCE(d.dept_name, '') AS dept_name,
			COALESCE(s.email, '') AS email,
			COALESCE(s.phone, '') AS phone,
			COALESCE(MIN(r.id), 0) AS role_id,
			COALESCE(GROUP_CONCAT(DISTINCT r.name ORDER BY r.id SEPARATOR ','), '') AS role_name
		FROM staff s
		LEFT JOIN department d ON d.id = s.department_id
		LEFT JOIN project_staff_roles psr ON psr.staff_id = s.id
		LEFT JOIN roles r ON r.id = psr.role_id
		WHERE %s
		GROUP BY s.id, s.staff_no, s.staff_name, s.department_id, d.dept_name, s.email, s.phone
		ORDER BY s.id DESC
		LIMIT ? OFFSET ?
	`, where)

	listArgs := append(args, limit, offset)
	rows, err := m.DB.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, fmt.Errorf("failed to query staff list: %w", err)
	}
	defer rows.Close()

	var items []dto.StaffResponse
	for rows.Next() {
		var staff dto.StaffResponse
		var deptID sql.NullInt64
		var deptName, email sql.NullString

		err := rows.Scan(
			&staff.ID,
			&staff.StaffNo,
			&staff.StaffName,
			&deptID,
			&deptName,
			&email,
			&staff.Phone,
			&staff.RoleID,
			&staff.RoleName,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan staff row: %w", err)
		}

		if deptID.Valid {
			deptIDInt := int(deptID.Int64)
			staff.Department = &deptIDInt
		}
		if deptName.Valid {
			staff.DepartmentName = &deptName.String
		}
		if email.Valid {
			staff.Email = &email.String
		}

		items = append(items, staff)
	}

	return &dto.StaffListResponse{
		Total: total,
		Items: items,
	}, nil
}

func (m *mysqlDBRepo) UpdateStaff(ctx context.Context, staffID int, req *dto.UpdateStaffReq) error {
	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// 1. 更新 staff 表的基本資料（學singda-backend）
	query := `
		UPDATE staff 
		SET staff_no = ?, staff_name = ?, department_id = ?, phone = ?, email = ?, avatar_url = ?
		WHERE id = ?
	`
	_, err = tx.ExecContext(ctx, query, req.StaffNo, req.StaffName, req.DeptID, req.Phone, req.Email, req.AvatarURL, staffID)
	if err != nil {
		return fmt.Errorf("failed to update staff: %w", err)
	}

	// 2. 全量取代角色（先刪除舊角色，再插入新角色）
	_, err = tx.ExecContext(ctx, `DELETE FROM project_staff_roles WHERE staff_id = ?`, staffID)
	if err != nil {
		return fmt.Errorf("failed to clear roles: %w", err)
	}

	// 3. 插入新角色（req.RoleID 必須 > 0，由 binding 驗證確保）
	if req.RoleID > 0 {
		_, err = tx.ExecContext(ctx, `INSERT INTO project_staff_roles (staff_id, role_id) VALUES (?, ?)`, staffID, req.RoleID)
		if err != nil {
			return fmt.Errorf("failed to assign role: %w", err)
		}
	}

	return tx.Commit()
}

func (m *mysqlDBRepo) DeleteStaff(ctx context.Context, staffID int) error {
	query := `DELETE FROM staff WHERE id = ?`
	_, err := m.DB.ExecContext(ctx, query, staffID)
	if err != nil {
		return fmt.Errorf("failed to delete staff: %w", err)
	}

	return nil
}

func (m *mysqlDBRepo) StaffExists(ctx context.Context, staffNo string) (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM staff WHERE staff_no = ?`
	err := m.DB.QueryRowContext(ctx, query, staffNo).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to check staff exists: %w", err)
	}

	return count > 0, nil
}

func (m *mysqlDBRepo) GetStaffByNo(ctx context.Context, staffNo string) (*dto.StaffResponse, error) {
	query := `SELECT s.id, s.staff_no, s.staff_name, s.phone, s.email, s.password_hash 
	          FROM staff s WHERE s.staff_no = ?`

	var staff dto.StaffResponse
	var email sql.NullString
	var passwordHash sql.NullString

	err := m.DB.QueryRowContext(ctx, query, staffNo).Scan(
		&staff.ID,
		&staff.StaffNo,
		&staff.StaffName,
		&staff.Phone,
		&email,
		&passwordHash,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get staff by no: %w", err)
	}

	if email.Valid {
		staff.Email = &email.String
	}
	if passwordHash.Valid {
		staff.PasswordHash = passwordHash.String
	}

	return &staff, nil
}

func (m *mysqlDBRepo) GetStaffByName(ctx context.Context, staffName string) (*dto.StaffResponse, bool, error) {
	query := `
		SELECT 
			s.id,
			s.staff_no,
			s.staff_name,
			d.id as dept_id,
			d.dept_name,
			s.email,
			s.phone,
			s.password_hash
		FROM staff s
		LEFT JOIN department d ON s.department_id = d.id
		WHERE s.staff_name = ?
		LIMIT 1
	`

	var staff dto.StaffResponse
	var deptID sql.NullInt64
	var deptName sql.NullString
	var email sql.NullString
	var phone sql.NullString
	var passwordHash sql.NullString

	err := m.DB.QueryRowContext(ctx, query, staffName).Scan(
		&staff.ID,
		&staff.StaffNo,
		&staff.StaffName,
		&deptID,
		&deptName,
		&email,
		&phone,
		&passwordHash,
	)

	if err == sql.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("failed to get staff by name: %w", err)
	}

	// Handle nullable fields
	if deptID.Valid {
		deptIDInt := int(deptID.Int64)
		staff.Department = &deptIDInt
	}
	if deptName.Valid {
		staff.DepartmentName = &deptName.String
	}
	if email.Valid {
		staff.Email = &email.String
	}
	if phone.Valid {
		staff.Phone = phone.String
	}
	if passwordHash.Valid {
		staff.PasswordHash = passwordHash.String
	}

	return &staff, true, nil
}

func (m *mysqlDBRepo) UpdatePassword(ctx context.Context, staffNo, hash string) error {
	query := `UPDATE staff SET password_hash = ? WHERE staff_no = ?`
	_, err := m.DB.ExecContext(ctx, query, hash, staffNo)
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}

// Role operations
func (m *mysqlDBRepo) GetAllRoles(ctx context.Context) ([]entities.Role, error) {
	query := `SELECT id, name, description, abac_policies, time_added, time_modified 
	          FROM roles ORDER BY id`

	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query roles: %w", err)
	}
	defer rows.Close()

	var roles []entities.Role
	for rows.Next() {
		var role entities.Role
		err := rows.Scan(&role.ID, &role.Name, &role.Description,
			&role.AbacPolicies, &role.TimeAdded, &role.TimeModified)
		if err != nil {
			return nil, fmt.Errorf("failed to scan role row: %w", err)
		}
		roles = append(roles, role)
	}

	return roles, nil
}

func (m *mysqlDBRepo) GetRoleByID(ctx context.Context, roleID int) (*entities.Role, error) {
	query := `SELECT id, name, description, abac_policies, time_added, time_modified 
	          FROM roles WHERE id = ?`

	var role entities.Role
	err := m.DB.QueryRowContext(ctx, query, roleID).Scan(
		&role.ID, &role.Name, &role.Description,
		&role.AbacPolicies, &role.TimeAdded, &role.TimeModified,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get role by id: %w", err)
	}

	return &role, nil
}

// ==========================================
// 🚫 註釋：new/singda-backend 沒有 CreateRole repository 方法
// ==========================================
// func (m *mysqlDBRepo) CreateRole(ctx context.Context, name, description string, projectID int, policies entities.AbacPolicies) (int, error) {
// 	query := `INSERT INTO roles (name, description, abac_policies) VALUES (?, ?, ?)`
// 	result, err := m.DB.ExecContext(ctx, query, name, description, policies)
// 	if err != nil {
// 		return 0, fmt.Errorf("failed to create role: %w", err)
// 	}

// 	id, err := result.LastInsertId()
// 	if err != nil {
// 		return 0, fmt.Errorf("failed to get last insert id: %w", err)
// 	}

// 	return int(id), nil
// }

// ==========================================
// 🚫 註釋：new/singda-backend 沒有 UpdateRole repository 方法
// ==========================================
// func (m *mysqlDBRepo) UpdateRole(ctx context.Context, roleID int, name, description string, policies entities.AbacPolicies) error {
// 	query := `UPDATE roles SET name = ?, description = ?, abac_policies = ? WHERE id = ?`
// 	_, err := m.DB.ExecContext(ctx, query, name, description, policies, roleID)
// 	if err != nil {
// 		return fmt.Errorf("failed to update role: %w", err)
// 	}

// 	return nil
// }

// ==========================================
// 🚫 註釋：new/singda-backend 沒有 DeleteRole repository 方法
// ==========================================
// func (m *mysqlDBRepo) DeleteRole(ctx context.Context, roleID int) error {
// 	query := `DELETE FROM roles WHERE id = ?`
// 	_, err := m.DB.ExecContext(ctx, query, roleID)
// 	if err != nil {
// 		return fmt.Errorf("failed to delete role: %w", err)
// 	}

// 	return nil
// }

func (m *mysqlDBRepo) UpdateRoleAbacPolicy(ctx context.Context, roleID int, policies entities.AbacPolicies) error {
	query := `UPDATE roles SET abac_policies = ? WHERE id = ?`
	_, err := m.DB.ExecContext(ctx, query, policies, roleID)
	if err != nil {
		return fmt.Errorf("failed to update role abac policy: %w", err)
	}

	return nil
}

// Staff-Role operations
func (m *mysqlDBRepo) AssignStaffRole(ctx context.Context, staffID, roleID int) error {
	// 檢查員工是否存在
	_, err := m.GetStaffByID(ctx, staffID)
	if err != nil {
		return fmt.Errorf("員工ID %d 不存在", staffID)
	}

	// 檢查角色是否存在
	_, err = m.GetRoleByID(ctx, roleID)
	if err != nil {
		return fmt.Errorf("角色ID %d 不存在", roleID)
	}

	// 插入角色分配（使用 IGNORE 避免重複分配）
	stmt := `
		INSERT IGNORE INTO project_staff_roles (staff_id, role_id)
		VALUES (?, ?)
	`

	result, err := m.DB.ExecContext(ctx, stmt, staffID, roleID)
	if err != nil {
		return fmt.Errorf("分配角色失敗: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("取得影響行數失敗: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("員工ID %d 已經擁有角色ID %d", staffID, roleID)
	}

	return nil
}

func (m *mysqlDBRepo) UnassignStaffRole(ctx context.Context, staffID, roleID int) error {
	query := `DELETE FROM project_staff_roles WHERE staff_id = ? AND role_id = ?`
	_, err := m.DB.ExecContext(ctx, query, staffID, roleID)
	if err != nil {
		return fmt.Errorf("failed to unassign staff role: %w", err)
	}

	return nil
}

func (m *mysqlDBRepo) BatchAssignStaffRoles(ctx context.Context, staffID int, roleIDs []int) error {
	if len(roleIDs) == 0 {
		return fmt.Errorf("角色ID列表不能為空")
	}

	// 開始交易
	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("開始交易失敗: %w", err)
	}

	// 準備批量插入語句
	stmt, err := tx.PrepareContext(ctx, `
		INSERT IGNORE INTO project_staff_roles (staff_id, role_id)
		VALUES (?, ?)
	`)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("準備語句失敗: %w", err)
	}
	defer stmt.Close()

	// 批量執行插入
	for _, roleID := range roleIDs {
		if _, err := stmt.ExecContext(ctx, staffID, roleID); err != nil {
			tx.Rollback()
			return fmt.Errorf("分配角色ID %d 失敗: %w", roleID, err)
		}
	}

	// 提交交易
	if err := tx.Commit(); err != nil {
		tx.Rollback()
		return fmt.Errorf("提交交易失敗: %w", err)
	}

	return nil
}

func (m *mysqlDBRepo) ClearStaffRoles(ctx context.Context, staffID int) error {
	query := `DELETE FROM project_staff_roles WHERE staff_id = ?`
	_, err := m.DB.ExecContext(ctx, query, staffID)
	if err != nil {
		return fmt.Errorf("failed to clear staff roles: %w", err)
	}

	return nil
}

func (m *mysqlDBRepo) GetStaffRoles(ctx context.Context, staffID int) ([]entities.Role, error) {
	query := `SELECT r.id, r.name, r.description, r.abac_policies, r.time_added, r.time_modified 
	          FROM roles r
	          INNER JOIN project_staff_roles psr ON r.id = psr.role_id
	          WHERE psr.staff_id = ?`

	rows, err := m.DB.QueryContext(ctx, query, staffID)
	if err != nil {
		return nil, fmt.Errorf("failed to get staff roles: %w", err)
	}
	defer rows.Close()

	var roles []entities.Role
	for rows.Next() {
		var role entities.Role
		err := rows.Scan(&role.ID, &role.Name, &role.Description,
			&role.AbacPolicies, &role.TimeAdded, &role.TimeModified)
		if err != nil {
			return nil, fmt.Errorf("failed to scan role row: %w", err)
		}
		roles = append(roles, role)
	}

	return roles, nil
}

func (m *mysqlDBRepo) GetRoleStaffs(ctx context.Context, roleID int) ([]entities.Staff, error) {
	query := `SELECT s.id, s.staff_no, s.staff_name, s.email, s.phone 
	          FROM staff s
	          INNER JOIN project_staff_roles psr ON s.id = psr.staff_id
	          WHERE psr.role_id = ?`

	rows, err := m.DB.QueryContext(ctx, query, roleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get role staffs: %w", err)
	}
	defer rows.Close()

	var staffs []entities.Staff
	for rows.Next() {
		var staff entities.Staff
		err := rows.Scan(&staff.ID, &staff.StaffNo, &staff.Name, &staff.Email, &staff.Phone)
		if err != nil {
			return nil, fmt.Errorf("failed to scan staff row: %w", err)
		}
		staffs = append(staffs, staff)
	}

	return staffs, nil
}

func (m *mysqlDBRepo) GetUserAbacPolicies(ctx context.Context, staffID int) (entities.AbacPolicies, error) {
	// 取得員工的所有角色
	roles, err := m.GetStaffRoles(ctx, staffID)
	if err != nil {
		return nil, err
	}

	// 合併所有角色的 ABAC 策略
	// 如果多個角色對同一資源有不同權限,後面的會覆蓋前面的
	merged := make(entities.AbacPolicies)
	for _, role := range roles {
		for resource, permission := range role.AbacPolicies {
			merged[resource] = permission
		}
	}

	return merged, nil
}

// Department operations
func (m *mysqlDBRepo) CreateDepartment(ctx context.Context, req *dto.CreateDepartmentReq) (int, error) {
	query := `
		INSERT INTO department (code, dept_name, store_name, store_phone, store_fax, tax_id, self_disbursement) 
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	result, err := m.DB.ExecContext(ctx, query,
		req.Code,
		req.DeptName,
		req.StoreName,
		req.StorePhone,
		req.StoreFax,
		req.TaxID,
		req.SelfDisbursement,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create department: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert id: %w", err)
	}

	return int(id), nil
}

func (m *mysqlDBRepo) QueryDepartmentList(ctx context.Context) (*dto.DepartmentListResponse, error) {
	// 1) 取得總數
	var total int
	if err := m.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM department`).Scan(&total); err != nil {
		return nil, fmt.Errorf("count departments: %w", err)
	}

	// 2) 查詢資料
	const listSQL = `
		SELECT id, code, dept_name, store_name, store_phone,
		       store_fax, tax_id, self_disbursement
		FROM department
		ORDER BY id
	`
	rows, err := m.DB.QueryContext(ctx, listSQL)
	if err != nil {
		return nil, fmt.Errorf("query departments: %w", err)
	}
	defer rows.Close()

	var items []dto.DepartmentResponse
	for rows.Next() {
		var d dto.DepartmentResponse
		if err := rows.Scan(
			&d.ID, &d.Code, &d.DeptName, &d.StoreName,
			&d.StorePhone, &d.StoreFax, &d.TaxID, &d.SelfDisbursement,
		); err != nil {
			return nil, fmt.Errorf("scan department: %w", err)
		}
		items = append(items, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return &dto.DepartmentListResponse{Total: total, Items: items}, nil
}

func (m *mysqlDBRepo) QueryDepartmentByID(ctx context.Context, deptID int) (*dto.DepartmentResponse, error) {
	const q = `
		SELECT id, code, dept_name, store_name, store_phone,
		       store_fax, tax_id, self_disbursement
		FROM department
		WHERE id = ?
		LIMIT 1
	`
	var d dto.DepartmentResponse
	err := m.DB.QueryRowContext(ctx, q, deptID).Scan(
		&d.ID, &d.Code, &d.DeptName, &d.StoreName,
		&d.StorePhone, &d.StoreFax, &d.TaxID, &d.SelfDisbursement,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // 找不到
		}
		return nil, fmt.Errorf("query department by id: %w", err)
	}
	return &d, nil
}

func (m *mysqlDBRepo) QueryDepartmentByName(ctx context.Context, deptName string) (*dto.DepartmentResponse, bool, error) {
	query := `
		SELECT 
			id, 
			code, 
			dept_name, 
			store_name, 
			store_phone, 
			store_fax, 
			tax_id, 
			self_disbursement 
		FROM department 
		WHERE dept_name = ? 
		LIMIT 1
	`

	var dept dto.DepartmentResponse
	var code sql.NullString
	var storeName sql.NullString
	var storePhone sql.NullString
	var storeFax sql.NullString
	var taxID sql.NullString
	var selfDisbursement sql.NullBool

	err := m.DB.QueryRowContext(ctx, query, deptName).Scan(
		&dept.ID,
		&code,
		&dept.DeptName,
		&storeName,
		&storePhone,
		&storeFax,
		&taxID,
		&selfDisbursement,
	)

	if err == sql.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("failed to get department by name: %w", err)
	}

	// Handle nullable fields
	if code.Valid {
		dept.Code = code.String
	}
	if storeName.Valid {
		dept.StoreName = storeName.String
	}
	if storePhone.Valid {
		dept.StorePhone = storePhone.String
	}
	if storeFax.Valid {
		dept.StoreFax = storeFax.String
	}
	if taxID.Valid {
		dept.TaxID = taxID.String
	}
	if selfDisbursement.Valid {
		dept.SelfDisbursement = selfDisbursement.Bool
	}

	return &dept, true, nil
}

func (m *mysqlDBRepo) UpdateDepartment(ctx context.Context, deptID int, req *dto.UpdateDepartmentReq) error {
	set := []string{}
	args := []interface{}{}

	if req.Code != nil {
		set = append(set, "code = ?")
		args = append(args, *req.Code)
	}
	if req.DeptName != nil {
		set = append(set, "dept_name = ?")
		args = append(args, *req.DeptName)
	}
	if req.StoreName != nil {
		set = append(set, "store_name = ?")
		args = append(args, *req.StoreName)
	}
	if req.StorePhone != nil {
		set = append(set, "store_phone = ?")
		args = append(args, *req.StorePhone)
	}
	if req.StoreFax != nil {
		set = append(set, "store_fax = ?")
		args = append(args, *req.StoreFax)
	}
	if req.TaxID != nil {
		set = append(set, "tax_id = ?")
		args = append(args, *req.TaxID)
	}
	if req.SelfDisbursement != nil {
		set = append(set, "self_disbursement = ?")
		args = append(args, *req.SelfDisbursement)
	}

	// 沒任何欄位需要更新
	if len(set) == 0 {
		return nil
	}

	query := fmt.Sprintf(`
		UPDATE department
		   SET %s,
		       time_modified = CURRENT_TIMESTAMP
		 WHERE id = ?`, strings.Join(set, ", "))

	args = append(args, deptID)

	res, err := m.DB.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to update department: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("找不到該單位或無任何變更")
	}

	return nil
}

func (m *mysqlDBRepo) DeleteDepartment(ctx context.Context, deptID int) error {
	query := `DELETE FROM department WHERE id = ?`
	res, err := m.DB.ExecContext(ctx, query, deptID)
	if err != nil {
		// 若違反 FK（MySQL 錯誤 1451）回傳特定錯誤
		if mysqlErr, ok := err.(*mysql.MySQLError); ok && mysqlErr.Number == 1451 {
			return fmt.Errorf("此單位仍被其他資料使用，無法刪除")
		}
		return fmt.Errorf("failed to delete department: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("找不到該單位")
	}

	return nil
}

func (m *mysqlDBRepo) AssignDepartmentStaff(ctx context.Context, req *dto.AssignDepartmentStaffReq) error {
	query := `INSERT INTO department_staffs (department_id, staff_id) VALUES (?, ?)`
	_, err := m.DB.ExecContext(ctx, query, req.DepartmentID, req.StaffID)
	if err != nil {
		return fmt.Errorf("failed to assign department staff: %w", err)
	}

	return nil
}

// Project operations
func (m *mysqlDBRepo) CreateProject(ctx context.Context, req *dto.CreateProjectReq) (int, error) {
	query := `INSERT INTO project (project_name) VALUES (?)`
	result, err := m.DB.ExecContext(ctx, query, req.Name)
	if err != nil {
		return 0, fmt.Errorf("failed to create project: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert id: %w", err)
	}

	return int(id), nil
}

func (m *mysqlDBRepo) QueryProjectList(ctx context.Context) (*dto.ProjectListResponse, error) {
	query := `SELECT id, project_name FROM project ORDER BY id`

	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query project list: %w", err)
	}
	defer rows.Close()

	var items []dto.ProjectResponse
	for rows.Next() {
		var proj dto.ProjectResponse
		err := rows.Scan(&proj.ID, &proj.ProjectName)
		if err != nil {
			return nil, fmt.Errorf("failed to scan project row: %w", err)
		}
		items = append(items, proj)
	}

	return &dto.ProjectListResponse{
		Total: len(items),
		Items: items,
	}, nil
}

func (m *mysqlDBRepo) GetProjectByID(ctx context.Context, projectID int) (*dto.ProjectResponse, error) {
	query := `SELECT id, project_name FROM project WHERE id = ?`

	var proj dto.ProjectResponse
	err := m.DB.QueryRowContext(ctx, query, projectID).Scan(&proj.ID, &proj.ProjectName)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get project by id: %w", err)
	}

	return &proj, nil
}

func (m *mysqlDBRepo) GetProjectByName(ctx context.Context, projectName string) (*dto.ProjectResponse, bool, error) {
	query := `SELECT id, project_name FROM project WHERE project_name = ? LIMIT 1`

	var proj dto.ProjectResponse
	err := m.DB.QueryRowContext(ctx, query, projectName).Scan(&proj.ID, &proj.ProjectName)

	if err == sql.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("failed to get project by name: %w", err)
	}

	return &proj, true, nil
}

func (m *mysqlDBRepo) UpdateProject(ctx context.Context, projectID int, req *dto.UpdateProjectReq) error {
	query := `UPDATE project SET project_name = COALESCE(?, project_name) WHERE id = ?`
	_, err := m.DB.ExecContext(ctx, query, req.Name, projectID)
	if err != nil {
		return fmt.Errorf("failed to update project: %w", err)
	}

	return nil
}

func (m *mysqlDBRepo) DeleteProject(ctx context.Context, projectID int) error {
	query := `DELETE FROM project WHERE id = ?`
	res, err := m.DB.ExecContext(ctx, query, projectID)
	if err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("找不到要刪除的專案")
	}

	return nil
}

// Case operations for Excel import
func (m *mysqlDBRepo) GetCaseIDByCaseSerial(ctx context.Context, caseSerial string) (int, bool, error) {
	query := `SELECT id FROM cases WHERE case_serial_number = ? LIMIT 1`

	var caseID int
	err := m.DB.QueryRowContext(ctx, query, caseSerial).Scan(&caseID)

	if err == sql.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("failed to get case by serial: %w", err)
	}

	return caseID, true, nil
}

func (m *mysqlDBRepo) CreateCaseWithCustomerForExcel(ctx context.Context, req *dto.CreateCaseForExcelRequest) error {
	// Start transaction
	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Validate case serial number
	if req.CaseSerialNumber == nil || *req.CaseSerialNumber == "" {
		return fmt.Errorf("case serial number is required")
	}

	// Check for duplicate case serial number
	var existingID int
	checkQuery := `SELECT id FROM cases WHERE case_serial_number = ? LIMIT 1`
	err = tx.QueryRowContext(ctx, checkQuery, *req.CaseSerialNumber).Scan(&existingID)
	if err == nil {
		// Found duplicate
		return fmt.Errorf("duplicate case serial number: %s", *req.CaseSerialNumber)
	}
	if err != sql.ErrNoRows {
		return fmt.Errorf("failed to check case serial: %w", err)
	}

	// Find or create customer
	var customerID int
	customerQuery := `SELECT id FROM customer WHERE national_id_number = ? LIMIT 1`
	err = tx.QueryRowContext(ctx, customerQuery, req.Customer.NationalIDNumber).Scan(&customerID)

	if err == sql.ErrNoRows {
		// Create new customer - 完全仿照 singda-backend
		insertCustomerQuery := `
			INSERT INTO customer (
				name, national_id_number, email, avatar_url,
				id_type, birth_date, mobile_phone, home_phone,
				household_phone, home_address, household_address,
				company_name, job_title, annual_income, monthly_income,
				company_phone, company_address
			) VALUES (
				?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
			)
		`
		result, err := tx.ExecContext(ctx, insertCustomerQuery,
			req.Customer.Name,
			req.Customer.NationalIDNumber,
			req.Customer.Email,
			req.Customer.AvatarURL,
			req.Customer.IDType,
			req.Customer.BirthDate,
			req.Customer.MobilePhone,
			req.Customer.HomePhone,
			req.Customer.HouseholdPhone,
			req.Customer.HomeAddress,
			req.Customer.HouseholdAddress,
			req.Customer.CompanyName,
			req.Customer.JobTitle,
			req.Customer.AnnualIncome,
			req.Customer.MonthlyIncome,
			req.Customer.CompanyPhone,
			req.Customer.CompanyAddress,
		)
		if err != nil {
			return fmt.Errorf("failed to create customer: %w", err)
		}

		lastID, err := result.LastInsertId()
		if err != nil {
			return fmt.Errorf("failed to get customer id: %w", err)
		}
		customerID = int(lastID)
	} else if err != nil {
		return fmt.Errorf("failed to query customer: %w", err)
	}

	// Create case - use NULLIF to handle empty strings for date fields
	insertCaseQuery := `
		INSERT INTO cases (
			case_serial_number, customer_id, staff_id, sales_id, department_id, project_id,
			disbursement_date, approve_date, loan_amount, loan_term, interest_rate,
			guarantor1_name, guarantor1_phone, guarantor2_name, guarantor2_phone,
			contact1_name, contact1_phone, contact2_name, contact2_phone,
			cmrf, net_disbursement_amount, company_revenue, channel_commission,
			payee1, remittance_amount1, remittance_date1,
			payee2, remittance_amount2, remittance_date2,
			case_status
		) VALUES (
			?, ?, ?, ?, ?, ?,
			NULLIF(?, ''), NULLIF(?, ''), ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, NULLIF(?, ''),
			?, ?, NULLIF(?, ''),
			?
		)
	`

	_, err = tx.ExecContext(ctx, insertCaseQuery,
		req.CaseSerialNumber, customerID, req.StaffID, req.SalesID, req.DepartmentID, req.ProjectID,
		req.DisbursementDate, req.ApproveDate, req.LoanAmount, req.LoanTerm, req.InterestRate,
		req.Guarantor1Name, req.Guarantor1Phone, req.Guarantor2Name, req.Guarantor2Phone,
		req.Contact1Name, req.Contact1Phone, req.Contact2Name, req.Contact2Phone,
		req.CMRF, req.NetDisbursementAmount, req.CompanyRevenue, req.ChannelCommission,
		req.Payee1, req.RemittanceAmount1, req.RemittanceDate1,
		req.Payee2, req.RemittanceAmount2, req.RemittanceDate2,
		req.CaseStatus,
	)

	if err != nil {
		return fmt.Errorf("failed to create case: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// PatchCaseAndCustomerForExcel 根據案件編號更新案件和客戶資料 (只更新有填寫的欄位)
func (m *mysqlDBRepo) PatchCaseAndCustomerForExcel(ctx context.Context, caseSerialNumber string, data *dto.ApplicationExcelRow) (int, int, error) {
	// Start transaction
	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// 1. 查詢案件是否存在,並取得 case_id 和 customer_id
	var caseID, customerID int
	queryCase := `SELECT id, customer_id FROM cases WHERE case_serial_number = ? LIMIT 1`
	err = tx.QueryRowContext(ctx, queryCase, caseSerialNumber).Scan(&caseID, &customerID)
	if err == sql.ErrNoRows {
		return 0, 0, fmt.Errorf("案件編號不存在: %s", caseSerialNumber)
	}
	if err != nil {
		return 0, 0, fmt.Errorf("查詢案件失敗: %w", err)
	}

	log.Printf("[PATCH] 找到案件: case_id=%d, customer_id=%d, case_serial=%s\n", caseID, customerID, caseSerialNumber)

	// 2. 更新 customers 表 (只更新有填寫的欄位)
	customerUpdates := []string{}
	customerArgs := []interface{}{}

	if data.CustomerName != "" {
		customerUpdates = append(customerUpdates, "name = ?")
		customerArgs = append(customerArgs, data.CustomerName)
	}
	if data.NationalID != "" {
		customerUpdates = append(customerUpdates, "national_id_number = ?")
		customerArgs = append(customerArgs, data.NationalID)
	}
	if data.BirthDate != "" {
		customerUpdates = append(customerUpdates, "birth_date = ?")
		customerArgs = append(customerArgs, data.BirthDate)
	}
	if data.IDIssueType != nil && *data.IDIssueType != "" {
		customerUpdates = append(customerUpdates, "id_type = ?")
		customerArgs = append(customerArgs, *data.IDIssueType)
	}
	// 注意：id_issue_date, id_issue_city, marital_status 屬於 cases 表，不在 customer 表
	if data.MobilePhone != nil && *data.MobilePhone != "" {
		customerUpdates = append(customerUpdates, "mobile_phone = ?")
		customerArgs = append(customerArgs, *data.MobilePhone)
	}
	if data.HomePhone != nil && *data.HomePhone != "" {
		customerUpdates = append(customerUpdates, "household_phone = ?")
		customerArgs = append(customerArgs, *data.HomePhone)
	}
	if data.CurrentPhone != nil && *data.CurrentPhone != "" {
		customerUpdates = append(customerUpdates, "home_phone = ?")
		customerArgs = append(customerArgs, *data.CurrentPhone)
	}
	if data.HomeCity != nil && *data.HomeCity != "" {
		customerUpdates = append(customerUpdates, "household_address = ?")
		customerArgs = append(customerArgs, *data.HomeCity)
	}
	if data.CurrentAddress != nil && *data.CurrentAddress != "" {
		customerUpdates = append(customerUpdates, "home_address = ?")
		customerArgs = append(customerArgs, *data.CurrentAddress)
	}
	if data.CompanyName != nil && *data.CompanyName != "" {
		customerUpdates = append(customerUpdates, "company_name = ?")
		customerArgs = append(customerArgs, *data.CompanyName)
	}
	if data.JobTitle != nil && *data.JobTitle != "" {
		customerUpdates = append(customerUpdates, "job_title = ?")
		customerArgs = append(customerArgs, *data.JobTitle)
	}
	if data.CompanyPhone != nil && *data.CompanyPhone != "" {
		customerUpdates = append(customerUpdates, "company_phone = ?")
		customerArgs = append(customerArgs, *data.CompanyPhone)
	}
	if data.CompanyAddress != nil && *data.CompanyAddress != "" {
		customerUpdates = append(customerUpdates, "company_address = ?")
		customerArgs = append(customerArgs, *data.CompanyAddress)
	}

	// 執行客戶資料更新
	if len(customerUpdates) > 0 {
		customerArgs = append(customerArgs, customerID)
		updateCustomerSQL := fmt.Sprintf("UPDATE customer SET %s WHERE id = ?", strings.Join(customerUpdates, ", "))
		log.Printf("[PATCH] 更新客戶 SQL: %s, args: %v\n", updateCustomerSQL, customerArgs)

		_, err = tx.ExecContext(ctx, updateCustomerSQL, customerArgs...)
		if err != nil {
			return 0, 0, fmt.Errorf("更新客戶資料失敗: %w", err)
		}
		log.Printf("[PATCH] 成功更新客戶資料: customer_id=%d, 欄位數=%d\n", customerID, len(customerUpdates))
	}

	// 3. 更新 cases 表 (申請人基本資料、聯絡人資訊、保證人資訊等)
	caseUpdates := []string{}
	caseArgs := []interface{}{}

	// 申請人基本資料（這些欄位在 cases 表，不在 customer 表）
	if data.ApplicationDate != "" {
		caseUpdates = append(caseUpdates, "application_date = ?")
		caseArgs = append(caseArgs, data.ApplicationDate)
	}
	if data.CustomerName != "" {
		caseUpdates = append(caseUpdates, "customer_name = ?")
		caseArgs = append(caseArgs, data.CustomerName)
	}
	if data.NationalID != "" {
		caseUpdates = append(caseUpdates, "national_id = ?")
		caseArgs = append(caseArgs, data.NationalID)
	}
	if data.BirthDate != "" {
		caseUpdates = append(caseUpdates, "birth_date = ?")
		caseArgs = append(caseArgs, data.BirthDate)
	}
	if data.IDIssueDate != nil && *data.IDIssueDate != "" {
		caseUpdates = append(caseUpdates, "id_issue_date = ?")
		caseArgs = append(caseArgs, *data.IDIssueDate)
	}
	if data.IDIssueType != nil && *data.IDIssueType != "" {
		caseUpdates = append(caseUpdates, "id_issue_type = ?")
		caseArgs = append(caseArgs, *data.IDIssueType)
	}
	if data.IDIssueCity != nil && *data.IDIssueCity != "" {
		caseUpdates = append(caseUpdates, "id_issue_city = ?")
		caseArgs = append(caseArgs, *data.IDIssueCity)
	}
	if data.MaritalStatus != nil && *data.MaritalStatus != "" {
		caseUpdates = append(caseUpdates, "marital_status = ?")
		caseArgs = append(caseArgs, *data.MaritalStatus)
	}
	if data.MobilePhone != nil && *data.MobilePhone != "" {
		caseUpdates = append(caseUpdates, "mobile_phone = ?")
		caseArgs = append(caseArgs, *data.MobilePhone)
	}
	if data.OtherNote != nil && *data.OtherNote != "" {
		caseUpdates = append(caseUpdates, "other_note = ?")
		caseArgs = append(caseArgs, *data.OtherNote)
	}
	if data.HomeCity != nil && *data.HomeCity != "" {
		caseUpdates = append(caseUpdates, "home_city = ?")
		caseArgs = append(caseArgs, *data.HomeCity)
	}
	if data.HomePhone != nil && *data.HomePhone != "" {
		caseUpdates = append(caseUpdates, "home_phone = ?")
		caseArgs = append(caseArgs, *data.HomePhone)
	}
	if data.CurrentAddress != nil && *data.CurrentAddress != "" {
		caseUpdates = append(caseUpdates, "current_address = ?")
		caseArgs = append(caseArgs, *data.CurrentAddress)
	}
	if data.CurrentPhone != nil && *data.CurrentPhone != "" {
		caseUpdates = append(caseUpdates, "current_phone = ?")
		caseArgs = append(caseArgs, *data.CurrentPhone)
	}
	if data.CompanyName != nil && *data.CompanyName != "" {
		caseUpdates = append(caseUpdates, "company_name = ?")
		caseArgs = append(caseArgs, *data.CompanyName)
	}
	if data.CompanyPhone != nil && *data.CompanyPhone != "" {
		caseUpdates = append(caseUpdates, "company_phone = ?")
		caseArgs = append(caseArgs, *data.CompanyPhone)
	}
	if data.CompanyExt != nil && *data.CompanyExt != "" {
		caseUpdates = append(caseUpdates, "company_ext = ?")
		caseArgs = append(caseArgs, *data.CompanyExt)
	}
	if data.CompanyAddress != nil && *data.CompanyAddress != "" {
		caseUpdates = append(caseUpdates, "company_address = ?")
		caseArgs = append(caseArgs, *data.CompanyAddress)
	}
	if data.JobTitle != nil && *data.JobTitle != "" {
		caseUpdates = append(caseUpdates, "job_title = ?")
		caseArgs = append(caseArgs, *data.JobTitle)
	}
	if data.MonthlySalary != nil && *data.MonthlySalary != "" {
		caseUpdates = append(caseUpdates, "monthly_salary = ?")
		caseArgs = append(caseArgs, *data.MonthlySalary)
	}
	if data.SeniorityYear != nil && *data.SeniorityYear != "" {
		caseUpdates = append(caseUpdates, "seniority_year = ?")
		caseArgs = append(caseArgs, *data.SeniorityYear)
	}
	if data.CardInfo != nil && *data.CardInfo != "" {
		caseUpdates = append(caseUpdates, "card_info = ?")
		caseArgs = append(caseArgs, *data.CardInfo)
	}
	if data.CardBank != nil && *data.CardBank != "" {
		caseUpdates = append(caseUpdates, "card_bank = ?")
		caseArgs = append(caseArgs, *data.CardBank)
	}
	if data.CardExpiry != nil && *data.CardExpiry != "" {
		caseUpdates = append(caseUpdates, "card_expiry = ?")
		caseArgs = append(caseArgs, *data.CardExpiry)
	}

	// 聯絡人1
	if data.Contact1Name != "" {
		caseUpdates = append(caseUpdates, "contact1_name = ?")
		caseArgs = append(caseArgs, data.Contact1Name)
	}
	if data.Contact1Phone != "" {
		caseUpdates = append(caseUpdates, "contact1_phone = ?")
		caseArgs = append(caseArgs, data.Contact1Phone)
	}
	if data.Contact1Relationship != "" {
		caseUpdates = append(caseUpdates, "contact1_relationship = ?")
		caseArgs = append(caseArgs, data.Contact1Relationship)
	}
	if data.Contact1IsConfidential != nil && *data.Contact1IsConfidential != "" {
		caseUpdates = append(caseUpdates, "contact1_is_confidential = ?")
		caseArgs = append(caseArgs, *data.Contact1IsConfidential)
	}

	// 聯絡人2
	if data.Contact2Name != "" {
		caseUpdates = append(caseUpdates, "contact2_name = ?")
		caseArgs = append(caseArgs, data.Contact2Name)
	}
	if data.Contact2Phone != "" {
		caseUpdates = append(caseUpdates, "contact2_phone = ?")
		caseArgs = append(caseArgs, data.Contact2Phone)
	}
	if data.Contact2Relationship != "" {
		caseUpdates = append(caseUpdates, "contact2_relationship = ?")
		caseArgs = append(caseArgs, data.Contact2Relationship)
	}
	if data.Contact2IsConfidential != nil && *data.Contact2IsConfidential != "" {
		caseUpdates = append(caseUpdates, "contact2_is_confidential = ?")
		caseArgs = append(caseArgs, *data.Contact2IsConfidential)
	}

	// 聯絡人3
	if data.Contact3Name != nil && *data.Contact3Name != "" {
		caseUpdates = append(caseUpdates, "contact3_name = ?")
		caseArgs = append(caseArgs, *data.Contact3Name)
	}
	if data.Contact3Phone != nil && *data.Contact3Phone != "" {
		caseUpdates = append(caseUpdates, "contact3_phone = ?")
		caseArgs = append(caseArgs, *data.Contact3Phone)
	}
	if data.Contact3Relationship != nil && *data.Contact3Relationship != "" {
		caseUpdates = append(caseUpdates, "contact3_relationship = ?")
		caseArgs = append(caseArgs, *data.Contact3Relationship)
	}
	if data.Contact3IsConfidential != nil && *data.Contact3IsConfidential != "" {
		caseUpdates = append(caseUpdates, "contact3_is_confidential = ?")
		caseArgs = append(caseArgs, *data.Contact3IsConfidential)
	}

	// 連保一資料
	if data.Guarantor1Name != nil && *data.Guarantor1Name != "" {
		caseUpdates = append(caseUpdates, "guarantor1_name = ?")
		caseArgs = append(caseArgs, *data.Guarantor1Name)
	}
	if data.Guarantor1NationalID != nil && *data.Guarantor1NationalID != "" {
		caseUpdates = append(caseUpdates, "guarantor1_national_id = ?")
		caseArgs = append(caseArgs, *data.Guarantor1NationalID)
	}
	if data.Guarantor1Phone != nil && *data.Guarantor1Phone != "" {
		caseUpdates = append(caseUpdates, "guarantor1_phone = ?")
		caseArgs = append(caseArgs, *data.Guarantor1Phone)
	}
	if data.Guarantor1Relationship != nil && *data.Guarantor1Relationship != "" {
		caseUpdates = append(caseUpdates, "guarantor1_relationship = ?")
		caseArgs = append(caseArgs, *data.Guarantor1Relationship)
	}
	if data.Guarantor1IDIssueDate != nil && *data.Guarantor1IDIssueDate != "" {
		caseUpdates = append(caseUpdates, "guarantor1_id_issue_date = ?")
		caseArgs = append(caseArgs, *data.Guarantor1IDIssueDate)
	}
	if data.Guarantor1IDIssueType != nil && *data.Guarantor1IDIssueType != "" {
		caseUpdates = append(caseUpdates, "guarantor1_id_issue_type = ?")
		caseArgs = append(caseArgs, *data.Guarantor1IDIssueType)
	}
	if data.Guarantor1BirthDate != nil && *data.Guarantor1BirthDate != "" {
		caseUpdates = append(caseUpdates, "guarantor1_birth_date = ?")
		caseArgs = append(caseArgs, *data.Guarantor1BirthDate)
	}
	if data.Guarantor1IDIssueCity != nil && *data.Guarantor1IDIssueCity != "" {
		caseUpdates = append(caseUpdates, "guarantor1_id_issue_city = ?")
		caseArgs = append(caseArgs, *data.Guarantor1IDIssueCity)
	}
	if data.Guarantor1CurrentAddress != nil && *data.Guarantor1CurrentAddress != "" {
		caseUpdates = append(caseUpdates, "guarantor1_current_address = ?")
		caseArgs = append(caseArgs, *data.Guarantor1CurrentAddress)
	}
	if data.Guarantor1CurrentPhone != nil && *data.Guarantor1CurrentPhone != "" {
		caseUpdates = append(caseUpdates, "guarantor1_current_phone = ?")
		caseArgs = append(caseArgs, *data.Guarantor1CurrentPhone)
	}
	if data.Guarantor1HomeCity != nil && *data.Guarantor1HomeCity != "" {
		caseUpdates = append(caseUpdates, "guarantor1_home_address = ?")
		caseArgs = append(caseArgs, *data.Guarantor1HomeCity)
	}
	if data.Guarantor1HomePhone != nil && *data.Guarantor1HomePhone != "" {
		caseUpdates = append(caseUpdates, "guarantor1_home_phone = ?")
		caseArgs = append(caseArgs, *data.Guarantor1HomePhone)
	}
	if data.Guarantor1CompanyName != nil && *data.Guarantor1CompanyName != "" {
		caseUpdates = append(caseUpdates, "guarantor1_company_name = ?")
		caseArgs = append(caseArgs, *data.Guarantor1CompanyName)
	}
	if data.Guarantor1JobTitle != nil && *data.Guarantor1JobTitle != "" {
		caseUpdates = append(caseUpdates, "guarantor1_job_title = ?")
		caseArgs = append(caseArgs, *data.Guarantor1JobTitle)
	}
	if data.Guarantor1SeniorityYear != nil && *data.Guarantor1SeniorityYear != "" {
		caseUpdates = append(caseUpdates, "guarantor1_seniority_year = ?")
		caseArgs = append(caseArgs, *data.Guarantor1SeniorityYear)
	}
	if data.Guarantor1CompanyAddress != nil && *data.Guarantor1CompanyAddress != "" {
		caseUpdates = append(caseUpdates, "guarantor1_company_address = ?")
		caseArgs = append(caseArgs, *data.Guarantor1CompanyAddress)
	}
	if data.Guarantor1CompanyPhone != nil && *data.Guarantor1CompanyPhone != "" {
		caseUpdates = append(caseUpdates, "guarantor1_company_phone = ?")
		caseArgs = append(caseArgs, *data.Guarantor1CompanyPhone)
	}
	if data.Guarantor1CompanyExt != nil && *data.Guarantor1CompanyExt != "" {
		caseUpdates = append(caseUpdates, "guarantor1_company_ext = ?")
		caseArgs = append(caseArgs, *data.Guarantor1CompanyExt)
	}
	if data.Guarantor1MonthlySalary != nil && *data.Guarantor1MonthlySalary != "" {
		caseUpdates = append(caseUpdates, "guarantor1_monthly_salary = ?")
		caseArgs = append(caseArgs, *data.Guarantor1MonthlySalary)
	}

	// 連保二資料
	if data.Guarantor2Name != nil && *data.Guarantor2Name != "" {
		caseUpdates = append(caseUpdates, "guarantor2_name = ?")
		caseArgs = append(caseArgs, *data.Guarantor2Name)
	}
	if data.Guarantor2NationalID != nil && *data.Guarantor2NationalID != "" {
		caseUpdates = append(caseUpdates, "guarantor2_national_id = ?")
		caseArgs = append(caseArgs, *data.Guarantor2NationalID)
	}
	if data.Guarantor2Phone != nil && *data.Guarantor2Phone != "" {
		caseUpdates = append(caseUpdates, "guarantor2_phone = ?")
		caseArgs = append(caseArgs, *data.Guarantor2Phone)
	}
	if data.Guarantor2Relationship != nil && *data.Guarantor2Relationship != "" {
		caseUpdates = append(caseUpdates, "guarantor2_relationship = ?")
		caseArgs = append(caseArgs, *data.Guarantor2Relationship)
	}
	if data.Guarantor2IDIssueDate != nil && *data.Guarantor2IDIssueDate != "" {
		caseUpdates = append(caseUpdates, "guarantor2_id_issue_date = ?")
		caseArgs = append(caseArgs, *data.Guarantor2IDIssueDate)
	}
	if data.Guarantor2IDIssueType != nil && *data.Guarantor2IDIssueType != "" {
		caseUpdates = append(caseUpdates, "guarantor2_id_issue_type = ?")
		caseArgs = append(caseArgs, *data.Guarantor2IDIssueType)
	}
	if data.Guarantor2BirthDate != nil && *data.Guarantor2BirthDate != "" {
		caseUpdates = append(caseUpdates, "guarantor2_birth_date = ?")
		caseArgs = append(caseArgs, *data.Guarantor2BirthDate)
	}
	if data.Guarantor2IDIssueCity != nil && *data.Guarantor2IDIssueCity != "" {
		caseUpdates = append(caseUpdates, "guarantor2_id_issue_city = ?")
		caseArgs = append(caseArgs, *data.Guarantor2IDIssueCity)
	}
	if data.Guarantor2CurrentAddress != nil && *data.Guarantor2CurrentAddress != "" {
		caseUpdates = append(caseUpdates, "guarantor2_current_address = ?")
		caseArgs = append(caseArgs, *data.Guarantor2CurrentAddress)
	}
	if data.Guarantor2CurrentPhone != nil && *data.Guarantor2CurrentPhone != "" {
		caseUpdates = append(caseUpdates, "guarantor2_current_phone = ?")
		caseArgs = append(caseArgs, *data.Guarantor2CurrentPhone)
	}
	if data.Guarantor2HomeCity != nil && *data.Guarantor2HomeCity != "" {
		caseUpdates = append(caseUpdates, "guarantor2_home_address = ?")
		caseArgs = append(caseArgs, *data.Guarantor2HomeCity)
	}
	if data.Guarantor2HomePhone != nil && *data.Guarantor2HomePhone != "" {
		caseUpdates = append(caseUpdates, "guarantor2_home_phone = ?")
		caseArgs = append(caseArgs, *data.Guarantor2HomePhone)
	}
	if data.Guarantor2CompanyName != nil && *data.Guarantor2CompanyName != "" {
		caseUpdates = append(caseUpdates, "guarantor2_company_name = ?")
		caseArgs = append(caseArgs, *data.Guarantor2CompanyName)
	}
	if data.Guarantor2JobTitle != nil && *data.Guarantor2JobTitle != "" {
		caseUpdates = append(caseUpdates, "guarantor2_job_title = ?")
		caseArgs = append(caseArgs, *data.Guarantor2JobTitle)
	}
	if data.Guarantor2SeniorityYear != nil && *data.Guarantor2SeniorityYear != "" {
		caseUpdates = append(caseUpdates, "guarantor2_seniority_year = ?")
		caseArgs = append(caseArgs, *data.Guarantor2SeniorityYear)
	}
	if data.Guarantor2CompanyAddress != nil && *data.Guarantor2CompanyAddress != "" {
		caseUpdates = append(caseUpdates, "guarantor2_company_address = ?")
		caseArgs = append(caseArgs, *data.Guarantor2CompanyAddress)
	}
	if data.Guarantor2CompanyPhone != nil && *data.Guarantor2CompanyPhone != "" {
		caseUpdates = append(caseUpdates, "guarantor2_company_phone = ?")
		caseArgs = append(caseArgs, *data.Guarantor2CompanyPhone)
	}
	if data.Guarantor2CompanyExt != nil && *data.Guarantor2CompanyExt != "" {
		caseUpdates = append(caseUpdates, "guarantor2_company_ext = ?")
		caseArgs = append(caseArgs, *data.Guarantor2CompanyExt)
	}
	if data.Guarantor2MonthlySalary != nil && *data.Guarantor2MonthlySalary != "" {
		caseUpdates = append(caseUpdates, "guarantor2_monthly_salary = ?")
		caseArgs = append(caseArgs, *data.Guarantor2MonthlySalary)
	}

	// 商品資料
	if data.ProductPrice != nil {
		caseUpdates = append(caseUpdates, "product_price = ?")
		caseArgs = append(caseArgs, *data.ProductPrice)
	}
	if data.ProductQuantity != nil {
		caseUpdates = append(caseUpdates, "product_quantity = ?")
		caseArgs = append(caseArgs, *data.ProductQuantity)
	}
	if data.InstAmountDue != nil {
		caseUpdates = append(caseUpdates, "inst_amount_due = ?")
		caseArgs = append(caseArgs, *data.InstAmountDue)
	}

	// 執行案件資料更新
	if len(caseUpdates) > 0 {
		caseArgs = append(caseArgs, caseID)
		updateCaseSQL := fmt.Sprintf("UPDATE cases SET %s WHERE id = ?", strings.Join(caseUpdates, ", "))
		log.Printf("[PATCH] 更新案件 SQL: %s, args: %v\n", updateCaseSQL, caseArgs)

		_, err = tx.ExecContext(ctx, updateCaseSQL, caseArgs...)
		if err != nil {
			return 0, 0, fmt.Errorf("更新案件資料失敗: %w", err)
		}
		log.Printf("[PATCH] 成功更新案件資料: case_id=%d, 欄位數=%d\n", caseID, len(caseUpdates))
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return 0, 0, fmt.Errorf("failed to commit transaction: %w", err)
	}

	log.Printf("[PATCH] ✅ 舊案件更新完成: %s\n", caseSerialNumber)
	return caseID, customerID, nil
}

// ClearTestData 清空測試資料，僅供測試環境使用
// 刪除 invoice、cases、customer 資料
func (m *mysqlDBRepo) ClearTestData(ctx context.Context) (map[string]int64, error) {
	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		} else {
			tx.Commit()
		}
	}()

	// 建立結果統計
	result := make(map[string]int64)

	// 1. 先刪除發票資料 (invoice 有外鍵參考 cases)
	invoiceResult, err := tx.ExecContext(ctx, "DELETE FROM invoice")
	if err != nil {
		return nil, err
	}
	invoiceCount, _ := invoiceResult.RowsAffected()
	result["invoice"] = invoiceCount

	// 2. 刪除案件資料 (cases 有外鍵參考 customer)
	casesResult, err := tx.ExecContext(ctx, "DELETE FROM cases")
	if err != nil {
		return nil, err
	}
	casesCount, _ := casesResult.RowsAffected()
	result["cases"] = casesCount

	// 3. 最後刪除客戶資料
	customerResult, err := tx.ExecContext(ctx, "DELETE FROM customer")
	if err != nil {
		return nil, err
	}
	customerCount, _ := customerResult.RowsAffected()
	result["customer"] = customerCount

	return result, nil
}
