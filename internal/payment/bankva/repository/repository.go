package repository

import (
	"context"
	"database/sql"
	"lightpay-backend/internal/domain/entities"
	"time"
)

// VirtualAccountRepository 虛擬帳號 Repository
type VirtualAccountRepository interface {
	Create(ctx context.Context, va *entities.VirtualAccount) error
	FindByID(ctx context.Context, id int) (*entities.VirtualAccount, error)
	FindByVirtualAccount(ctx context.Context, virtualAccount string) (*entities.VirtualAccount, error)
	FindByContractID(ctx context.Context, contractID int) (*entities.VirtualAccount, error)
	FindByCaseID(ctx context.Context, caseID int) (*entities.VirtualAccount, error)
	Update(ctx context.Context, va *entities.VirtualAccount) error
	UpdateStatus(ctx context.Context, id int, status string) error
	UpdateAccumulate(ctx context.Context, virtualAccount string, amount string) error
}

// PaymentRepository 繳款記錄 Repository
type PaymentRepository interface {
	Create(ctx context.Context, payment *entities.Payment) error
	FindByID(ctx context.Context, id int) (*entities.Payment, error)
	FindByUUID(ctx context.Context, uuid string) (*entities.Payment, error)
	FindByVirtualAccount(ctx context.Context, virtualAccount string) ([]*entities.Payment, error)
	FindByContractID(ctx context.Context, contractID int) ([]*entities.Payment, error)
	UpdateStatus(ctx context.Context, id int, status string, errorMsg string) error
}

// BlockAmountRepository 圈存記錄 Repository
type BlockAmountRepository interface {
	Create(ctx context.Context, block *entities.BlockAmount) error
	FindByID(ctx context.Context, id int) (*entities.BlockAmount, error)
	FindByUUID(ctx context.Context, uuid string) (*entities.BlockAmount, error)
	FindByVirtualAccount(ctx context.Context, virtualAccount string) ([]*entities.BlockAmount, error)
	FindByContractID(ctx context.Context, contractID int) ([]*entities.BlockAmount, error)
}

// MySQL 實作

type virtualAccountRepo struct {
	db *sql.DB
}

func NewVirtualAccountRepository(db *sql.DB) VirtualAccountRepository {
	return &virtualAccountRepo{db: db}
}

func (r *virtualAccountRepo) Create(ctx context.Context, va *entities.VirtualAccount) error {
	query := `INSERT INTO virtual_accounts 
		(contract_id, case_id, virtual_account, check_repeat, check_single, single_limit, 
		 check_total, total_limit, total_accumulate, check_deadline, deadline, recycle_date, status, created_at, updated_at) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query,
		va.ContractID, va.CaseID, va.VirtualAccount, va.CheckRepeat, va.CheckSingle, va.SingleLimit,
		va.CheckTotal, va.TotalLimit, va.TotalAccumulate, va.CheckDeadline, va.Deadline, va.RecycleDate,
		va.Status, now, now,
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	va.ID = int(id)
	va.CreatedAt = now
	va.UpdatedAt = now
	return nil
}

func (r *virtualAccountRepo) FindByID(ctx context.Context, id int) (*entities.VirtualAccount, error) {
	va := &entities.VirtualAccount{}
	query := `SELECT id, contract_id, case_id, virtual_account, check_repeat, check_single, single_limit,
		check_total, total_limit, total_accumulate, check_deadline, deadline, recycle_date, status, created_at, updated_at
		FROM virtual_accounts WHERE id = ?`

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&va.ID, &va.ContractID, &va.CaseID, &va.VirtualAccount, &va.CheckRepeat, &va.CheckSingle, &va.SingleLimit,
		&va.CheckTotal, &va.TotalLimit, &va.TotalAccumulate, &va.CheckDeadline, &va.Deadline, &va.RecycleDate,
		&va.Status, &va.CreatedAt, &va.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return va, nil
}

func (r *virtualAccountRepo) FindByVirtualAccount(ctx context.Context, virtualAccount string) (*entities.VirtualAccount, error) {
	va := &entities.VirtualAccount{}
	query := `SELECT id, contract_id, case_id, virtual_account, check_repeat, check_single, single_limit,
		check_total, total_limit, total_accumulate, check_deadline, deadline, recycle_date, status, created_at, updated_at
		FROM virtual_accounts WHERE virtual_account = ?`

	err := r.db.QueryRowContext(ctx, query, virtualAccount).Scan(
		&va.ID, &va.ContractID, &va.CaseID, &va.VirtualAccount, &va.CheckRepeat, &va.CheckSingle, &va.SingleLimit,
		&va.CheckTotal, &va.TotalLimit, &va.TotalAccumulate, &va.CheckDeadline, &va.Deadline, &va.RecycleDate,
		&va.Status, &va.CreatedAt, &va.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return va, nil
}

func (r *virtualAccountRepo) FindByContractID(ctx context.Context, contractID int) (*entities.VirtualAccount, error) {
	va := &entities.VirtualAccount{}
	query := `SELECT id, contract_id, case_id, virtual_account, check_repeat, check_single, single_limit,
		check_total, total_limit, total_accumulate, check_deadline, deadline, recycle_date, status, created_at, updated_at
		FROM virtual_accounts WHERE contract_id = ?`

	err := r.db.QueryRowContext(ctx, query, contractID).Scan(
		&va.ID, &va.ContractID, &va.CaseID, &va.VirtualAccount, &va.CheckRepeat, &va.CheckSingle, &va.SingleLimit,
		&va.CheckTotal, &va.TotalLimit, &va.TotalAccumulate, &va.CheckDeadline, &va.Deadline, &va.RecycleDate,
		&va.Status, &va.CreatedAt, &va.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return va, nil
}

func (r *virtualAccountRepo) FindByCaseID(ctx context.Context, caseID int) (*entities.VirtualAccount, error) {
	va := &entities.VirtualAccount{}
	query := `SELECT id, contract_id, case_id, virtual_account, check_repeat, check_single, single_limit,
		check_total, total_limit, total_accumulate, check_deadline, deadline, recycle_date, status, created_at, updated_at
		FROM virtual_accounts WHERE case_id = ?`

	err := r.db.QueryRowContext(ctx, query, caseID).Scan(
		&va.ID, &va.ContractID, &va.CaseID, &va.VirtualAccount, &va.CheckRepeat, &va.CheckSingle, &va.SingleLimit,
		&va.CheckTotal, &va.TotalLimit, &va.TotalAccumulate, &va.CheckDeadline, &va.Deadline, &va.RecycleDate,
		&va.Status, &va.CreatedAt, &va.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return va, nil
}

func (r *virtualAccountRepo) Update(ctx context.Context, va *entities.VirtualAccount) error {
	query := `UPDATE virtual_accounts SET 
		contract_id = ?, case_id = ?, virtual_account = ?, check_repeat = ?, check_single = ?, single_limit = ?,
		check_total = ?, total_limit = ?, total_accumulate = ?, check_deadline = ?, deadline = ?, recycle_date = ?,
		status = ?, updated_at = ?
		WHERE id = ?`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, query,
		va.ContractID, va.CaseID, va.VirtualAccount, va.CheckRepeat, va.CheckSingle, va.SingleLimit,
		va.CheckTotal, va.TotalLimit, va.TotalAccumulate, va.CheckDeadline, va.Deadline, va.RecycleDate,
		va.Status, now, va.ID,
	)
	if err != nil {
		return err
	}
	va.UpdatedAt = now
	return nil
}

func (r *virtualAccountRepo) UpdateStatus(ctx context.Context, id int, status string) error {
	query := `UPDATE virtual_accounts SET status = ?, updated_at = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, status, time.Now(), id)
	return err
}

func (r *virtualAccountRepo) UpdateAccumulate(ctx context.Context, virtualAccount string, amount string) error {
	query := `UPDATE virtual_accounts SET total_accumulate = total_accumulate + ?, updated_at = ? WHERE virtual_account = ?`
	_, err := r.db.ExecContext(ctx, query, amount, time.Now(), virtualAccount)
	return err
}

// Payment Repository 實作

type paymentRepo struct {
	db *sql.DB
}

func NewPaymentRepository(db *sql.DB) PaymentRepository {
	return &paymentRepo{db: db}
}

func (r *paymentRepo) Create(ctx context.Context, payment *entities.Payment) error {
	query := `INSERT INTO payments 
		(uuid, contract_id, case_id, virtual_account, amount, payment_datetime, pay_bank, pay_account, 
		 transaction_seq_no, key_sn, status, error_message, created_at, updated_at) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query,
		payment.UUID, payment.ContractID, payment.CaseID, payment.VirtualAccount, payment.Amount,
		payment.PaymentDateTime, payment.PayBank, payment.PayAccount, payment.TransactionSeqNo,
		payment.KeySN, payment.Status, payment.ErrorMessage, now, now,
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	payment.ID = int(id)
	payment.CreatedAt = now
	payment.UpdatedAt = now
	return nil
}

func (r *paymentRepo) FindByID(ctx context.Context, id int) (*entities.Payment, error) {
	payment := &entities.Payment{}
	query := `SELECT id, uuid, contract_id, case_id, virtual_account, amount, payment_datetime, 
		pay_bank, pay_account, transaction_seq_no, key_sn, status, processed_at, error_message, created_at, updated_at
		FROM payments WHERE id = ?`

	var processedAt sql.NullTime
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&payment.ID, &payment.UUID, &payment.ContractID, &payment.CaseID, &payment.VirtualAccount,
		&payment.Amount, &payment.PaymentDateTime, &payment.PayBank, &payment.PayAccount,
		&payment.TransactionSeqNo, &payment.KeySN, &payment.Status, &processedAt, &payment.ErrorMessage,
		&payment.CreatedAt, &payment.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if processedAt.Valid {
		payment.ProcessedAt = &processedAt.Time
	}
	return payment, nil
}

func (r *paymentRepo) FindByUUID(ctx context.Context, uuid string) (*entities.Payment, error) {
	payment := &entities.Payment{}
	query := `SELECT id, uuid, contract_id, case_id, virtual_account, amount, payment_datetime,
		pay_bank, pay_account, transaction_seq_no, key_sn, status, processed_at, error_message, created_at, updated_at
		FROM payments WHERE uuid = ?`

	var processedAt sql.NullTime
	err := r.db.QueryRowContext(ctx, query, uuid).Scan(
		&payment.ID, &payment.UUID, &payment.ContractID, &payment.CaseID, &payment.VirtualAccount,
		&payment.Amount, &payment.PaymentDateTime, &payment.PayBank, &payment.PayAccount,
		&payment.TransactionSeqNo, &payment.KeySN, &payment.Status, &processedAt, &payment.ErrorMessage,
		&payment.CreatedAt, &payment.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if processedAt.Valid {
		payment.ProcessedAt = &processedAt.Time
	}
	return payment, nil
}

func (r *paymentRepo) FindByVirtualAccount(ctx context.Context, virtualAccount string) ([]*entities.Payment, error) {
	query := `SELECT id, uuid, contract_id, case_id, virtual_account, amount, payment_datetime,
		pay_bank, pay_account, transaction_seq_no, key_sn, status, processed_at, error_message, created_at, updated_at
		FROM payments WHERE virtual_account = ? ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, virtualAccount)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []*entities.Payment
	for rows.Next() {
		payment := &entities.Payment{}
		var processedAt sql.NullTime
		err := rows.Scan(
			&payment.ID, &payment.UUID, &payment.ContractID, &payment.CaseID, &payment.VirtualAccount,
			&payment.Amount, &payment.PaymentDateTime, &payment.PayBank, &payment.PayAccount,
			&payment.TransactionSeqNo, &payment.KeySN, &payment.Status, &processedAt, &payment.ErrorMessage,
			&payment.CreatedAt, &payment.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		if processedAt.Valid {
			payment.ProcessedAt = &processedAt.Time
		}
		payments = append(payments, payment)
	}
	return payments, rows.Err()
}

func (r *paymentRepo) FindByContractID(ctx context.Context, contractID int) ([]*entities.Payment, error) {
	query := `SELECT id, uuid, contract_id, case_id, virtual_account, amount, payment_datetime,
		pay_bank, pay_account, transaction_seq_no, key_sn, status, processed_at, error_message, created_at, updated_at
		FROM payments WHERE contract_id = ? ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, contractID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []*entities.Payment
	for rows.Next() {
		payment := &entities.Payment{}
		var processedAt sql.NullTime
		err := rows.Scan(
			&payment.ID, &payment.UUID, &payment.ContractID, &payment.CaseID, &payment.VirtualAccount,
			&payment.Amount, &payment.PaymentDateTime, &payment.PayBank, &payment.PayAccount,
			&payment.TransactionSeqNo, &payment.KeySN, &payment.Status, &processedAt, &payment.ErrorMessage,
			&payment.CreatedAt, &payment.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		if processedAt.Valid {
			payment.ProcessedAt = &processedAt.Time
		}
		payments = append(payments, payment)
	}
	return payments, rows.Err()
}

func (r *paymentRepo) UpdateStatus(ctx context.Context, id int, status string, errorMsg string) error {
	query := `UPDATE payments SET status = ?, error_message = ?, updated_at = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, status, errorMsg, time.Now(), id)
	return err
}

// BlockAmount Repository 實作

type blockAmountRepo struct {
	db *sql.DB
}

func NewBlockAmountRepository(db *sql.DB) BlockAmountRepository {
	return &blockAmountRepo{db: db}
}

func (r *blockAmountRepo) Create(ctx context.Context, block *entities.BlockAmount) error {
	query := `INSERT INTO block_amounts 
		(uuid, contract_id, virtual_account, amount, block_datetime, hold_code, block_code, 
		 block_remark, txn_datetime, transaction_seq_no, key_sn, status, created_at, updated_at) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query,
		block.UUID, block.ContractID, block.VirtualAccount, block.Amount, block.BlockDateTime,
		block.HoldCode, block.BlockCode, block.BlockRemark, block.TxnDateTime,
		block.TransactionSeqNo, block.KeySN, block.Status, now, now,
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	block.ID = int(id)
	block.CreatedAt = now
	block.UpdatedAt = now
	return nil
}

func (r *blockAmountRepo) FindByID(ctx context.Context, id int) (*entities.BlockAmount, error) {
	block := &entities.BlockAmount{}
	query := `SELECT id, uuid, contract_id, virtual_account, amount, block_datetime, hold_code, 
		block_code, block_remark, txn_datetime, transaction_seq_no, key_sn, status, processed_at, created_at, updated_at
		FROM block_amounts WHERE id = ?`

	var processedAt sql.NullTime
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&block.ID, &block.UUID, &block.ContractID, &block.VirtualAccount, &block.Amount,
		&block.BlockDateTime, &block.HoldCode, &block.BlockCode, &block.BlockRemark,
		&block.TxnDateTime, &block.TransactionSeqNo, &block.KeySN, &block.Status, &processedAt,
		&block.CreatedAt, &block.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if processedAt.Valid {
		block.ProcessedAt = &processedAt.Time
	}
	return block, nil
}

func (r *blockAmountRepo) FindByUUID(ctx context.Context, uuid string) (*entities.BlockAmount, error) {
	block := &entities.BlockAmount{}
	query := `SELECT id, uuid, contract_id, virtual_account, amount, block_datetime, hold_code,
		block_code, block_remark, txn_datetime, transaction_seq_no, key_sn, status, processed_at, created_at, updated_at
		FROM block_amounts WHERE uuid = ?`

	var processedAt sql.NullTime
	err := r.db.QueryRowContext(ctx, query, uuid).Scan(
		&block.ID, &block.UUID, &block.ContractID, &block.VirtualAccount, &block.Amount,
		&block.BlockDateTime, &block.HoldCode, &block.BlockCode, &block.BlockRemark,
		&block.TxnDateTime, &block.TransactionSeqNo, &block.KeySN, &block.Status, &processedAt,
		&block.CreatedAt, &block.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if processedAt.Valid {
		block.ProcessedAt = &processedAt.Time
	}
	return block, nil
}

func (r *blockAmountRepo) FindByVirtualAccount(ctx context.Context, virtualAccount string) ([]*entities.BlockAmount, error) {
	query := `SELECT id, uuid, contract_id, virtual_account, amount, block_datetime, hold_code,
		block_code, block_remark, txn_datetime, transaction_seq_no, key_sn, status, processed_at, created_at, updated_at
		FROM block_amounts WHERE virtual_account = ? ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, virtualAccount)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var blocks []*entities.BlockAmount
	for rows.Next() {
		block := &entities.BlockAmount{}
		var processedAt sql.NullTime
		err := rows.Scan(
			&block.ID, &block.UUID, &block.ContractID, &block.VirtualAccount, &block.Amount,
			&block.BlockDateTime, &block.HoldCode, &block.BlockCode, &block.BlockRemark,
			&block.TxnDateTime, &block.TransactionSeqNo, &block.KeySN, &block.Status, &processedAt,
			&block.CreatedAt, &block.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		if processedAt.Valid {
			block.ProcessedAt = &processedAt.Time
		}
		blocks = append(blocks, block)
	}
	return blocks, rows.Err()
}

func (r *blockAmountRepo) FindByContractID(ctx context.Context, contractID int) ([]*entities.BlockAmount, error) {
	query := `SELECT id, uuid, contract_id, virtual_account, amount, block_datetime, hold_code,
		block_code, block_remark, txn_datetime, transaction_seq_no, key_sn, status, processed_at, created_at, updated_at
		FROM block_amounts WHERE contract_id = ? ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, contractID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var blocks []*entities.BlockAmount
	for rows.Next() {
		block := &entities.BlockAmount{}
		var processedAt sql.NullTime
		err := rows.Scan(
			&block.ID, &block.UUID, &block.ContractID, &block.VirtualAccount, &block.Amount,
			&block.BlockDateTime, &block.HoldCode, &block.BlockCode, &block.BlockRemark,
			&block.TxnDateTime, &block.TransactionSeqNo, &block.KeySN, &block.Status, &processedAt,
			&block.CreatedAt, &block.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		if processedAt.Valid {
			block.ProcessedAt = &processedAt.Time
		}
		blocks = append(blocks, block)
	}
	return blocks, rows.Err()
}
