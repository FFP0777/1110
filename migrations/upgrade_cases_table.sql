-- ============================================
-- 升級 cases 表結構
-- 新增 72 個欄位以支援完整申請表資料
-- 執行前請先備份資料庫！
-- ============================================

USE lightpay;

-- 1. 申請人基本資料（新增在 case_serial_number 之後）
ALTER TABLE cases ADD COLUMN application_date VARCHAR(50) COMMENT '申請日' AFTER case_serial_number;
ALTER TABLE cases ADD COLUMN customer_name VARCHAR(100) COMMENT '申請人姓名' AFTER application_date;
ALTER TABLE cases ADD COLUMN national_id VARCHAR(20) COMMENT '身份證字號' AFTER customer_name;
ALTER TABLE cases ADD COLUMN birth_date VARCHAR(50) COMMENT '出生日期' AFTER national_id;
ALTER TABLE cases ADD COLUMN id_issue_date VARCHAR(50) COMMENT '身分證補換發日' AFTER birth_date;
ALTER TABLE cases ADD COLUMN id_issue_type VARCHAR(20) COMMENT '初補換發' AFTER id_issue_date;
ALTER TABLE cases ADD COLUMN id_issue_city VARCHAR(50) COMMENT '發證縣市' AFTER id_issue_type;
ALTER TABLE cases ADD COLUMN marital_status VARCHAR(20) COMMENT '婚姻狀況' AFTER id_issue_city;
ALTER TABLE cases ADD COLUMN mobile_phone VARCHAR(20) COMMENT '行動電話' AFTER marital_status;
ALTER TABLE cases ADD COLUMN other_note VARCHAR(500) COMMENT '其他備註' AFTER mobile_phone;
ALTER TABLE cases ADD COLUMN home_city VARCHAR(200) COMMENT '戶籍地址' AFTER other_note;
ALTER TABLE cases ADD COLUMN home_phone VARCHAR(20) COMMENT '戶籍電話' AFTER home_city;
ALTER TABLE cases ADD COLUMN current_address VARCHAR(200) COMMENT '現住地址' AFTER home_phone;
ALTER TABLE cases ADD COLUMN current_phone VARCHAR(20) COMMENT '現住電話' AFTER current_address;
ALTER TABLE cases ADD COLUMN company_name VARCHAR(100) COMMENT '公司名稱' AFTER current_phone;
ALTER TABLE cases ADD COLUMN company_phone VARCHAR(20) COMMENT '公司電話' AFTER company_name;
ALTER TABLE cases ADD COLUMN company_ext VARCHAR(10) COMMENT '分機' AFTER company_phone;
ALTER TABLE cases ADD COLUMN company_address VARCHAR(200) COMMENT '公司地址' AFTER company_ext;
ALTER TABLE cases ADD COLUMN job_title VARCHAR(50) COMMENT '職稱' AFTER company_address;
ALTER TABLE cases ADD COLUMN monthly_salary VARCHAR(20) COMMENT '月薪' AFTER job_title;
ALTER TABLE cases ADD COLUMN seniority_year VARCHAR(20) COMMENT '年資' AFTER monthly_salary;

-- 2. 信用卡資料
ALTER TABLE cases ADD COLUMN card_info VARCHAR(100) COMMENT '信用卡資料' AFTER seniority_year;
ALTER TABLE cases ADD COLUMN card_bank VARCHAR(50) COMMENT '發卡銀行' AFTER card_info;
ALTER TABLE cases ADD COLUMN card_expiry VARCHAR(20) COMMENT '有效期限' AFTER card_bank;

-- 3. 商品資料（插入在 project_id 之後）
ALTER TABLE cases ADD COLUMN product_name VARCHAR(200) COMMENT '商品名稱/型號/規格' AFTER project_id;
ALTER TABLE cases ADD COLUMN product_price INT COMMENT '商品總價' AFTER product_name;
ALTER TABLE cases ADD COLUMN product_quantity INT COMMENT '商品數量' AFTER product_price;
ALTER TABLE cases ADD COLUMN total_amount INT COMMENT '分期總金額' AFTER product_quantity;
ALTER TABLE cases ADD COLUMN total_installment INT COMMENT '期數' AFTER total_amount;
ALTER TABLE cases ADD COLUMN inst_amount_due INT COMMENT '每期應繳金額' AFTER loan_term;

-- 4. 保證人1擴充（在現有 guarantor1_name 之後新增）
ALTER TABLE cases ADD COLUMN guarantor1_national_id VARCHAR(20) COMMENT '保人1身分證字號' AFTER guarantor1_name;
ALTER TABLE cases ADD COLUMN guarantor1_relationship VARCHAR(50) COMMENT '保人1關係' AFTER guarantor1_national_id;
ALTER TABLE cases ADD COLUMN guarantor1_id_issue_date VARCHAR(50) COMMENT '保人1身分證補發日' AFTER guarantor1_relationship;
ALTER TABLE cases ADD COLUMN guarantor1_id_issue_type VARCHAR(20) COMMENT '保人1初補換發' AFTER guarantor1_id_issue_date;
ALTER TABLE cases ADD COLUMN guarantor1_birth_date VARCHAR(50) COMMENT '保人1出生日期' AFTER guarantor1_id_issue_type;
ALTER TABLE cases ADD COLUMN guarantor1_id_issue_city VARCHAR(50) COMMENT '保人1發證縣市' AFTER guarantor1_birth_date;
ALTER TABLE cases ADD COLUMN guarantor1_current_address VARCHAR(200) COMMENT '保人1現住地址' AFTER guarantor1_id_issue_city;
ALTER TABLE cases ADD COLUMN guarantor1_current_phone VARCHAR(20) COMMENT '保人1現住電話' AFTER guarantor1_current_address;
ALTER TABLE cases ADD COLUMN guarantor1_home_address VARCHAR(200) COMMENT '保人1戶籍地址' AFTER guarantor1_current_phone;
ALTER TABLE cases ADD COLUMN guarantor1_home_phone VARCHAR(20) COMMENT '保人1戶籍電話' AFTER guarantor1_home_address;
-- guarantor1_phone 已存在，跳過
ALTER TABLE cases ADD COLUMN guarantor1_company_name VARCHAR(100) COMMENT '保人1公司名稱' AFTER guarantor1_phone;
ALTER TABLE cases ADD COLUMN guarantor1_job_title VARCHAR(50) COMMENT '保人1職稱' AFTER guarantor1_company_name;
ALTER TABLE cases ADD COLUMN guarantor1_seniority_year VARCHAR(20) COMMENT '保人1年資' AFTER guarantor1_job_title;
ALTER TABLE cases ADD COLUMN guarantor1_company_address VARCHAR(200) COMMENT '保人1公司地址' AFTER guarantor1_seniority_year;
ALTER TABLE cases ADD COLUMN guarantor1_company_phone VARCHAR(20) COMMENT '保人1公司電話' AFTER guarantor1_company_address;
ALTER TABLE cases ADD COLUMN guarantor1_company_ext VARCHAR(10) COMMENT '保人1分機' AFTER guarantor1_company_phone;
ALTER TABLE cases ADD COLUMN guarantor1_monthly_salary VARCHAR(20) COMMENT '保人1月薪' AFTER guarantor1_company_ext;

-- 5. 保證人2擴充（在現有 guarantor2_name 之後新增）
ALTER TABLE cases ADD COLUMN guarantor2_national_id VARCHAR(20) COMMENT '保人2身分證字號' AFTER guarantor2_name;
ALTER TABLE cases ADD COLUMN guarantor2_relationship VARCHAR(50) COMMENT '保人2關係' AFTER guarantor2_national_id;
ALTER TABLE cases ADD COLUMN guarantor2_id_issue_date VARCHAR(50) COMMENT '保人2身分證補發日' AFTER guarantor2_relationship;
ALTER TABLE cases ADD COLUMN guarantor2_id_issue_type VARCHAR(20) COMMENT '保人2初補換發' AFTER guarantor2_id_issue_date;
ALTER TABLE cases ADD COLUMN guarantor2_birth_date VARCHAR(50) COMMENT '保人2出生日期' AFTER guarantor2_id_issue_type;
ALTER TABLE cases ADD COLUMN guarantor2_id_issue_city VARCHAR(50) COMMENT '保人2發證縣市' AFTER guarantor2_birth_date;
ALTER TABLE cases ADD COLUMN guarantor2_current_address VARCHAR(200) COMMENT '保人2現住地址' AFTER guarantor2_id_issue_city;
ALTER TABLE cases ADD COLUMN guarantor2_current_phone VARCHAR(20) COMMENT '保人2現住電話' AFTER guarantor2_current_address;
ALTER TABLE cases ADD COLUMN guarantor2_home_address VARCHAR(200) COMMENT '保人2戶籍地址' AFTER guarantor2_current_phone;
ALTER TABLE cases ADD COLUMN guarantor2_home_phone VARCHAR(20) COMMENT '保人2戶籍電話' AFTER guarantor2_home_address;
-- guarantor2_phone 已存在，跳過
ALTER TABLE cases ADD COLUMN guarantor2_company_name VARCHAR(100) COMMENT '保人2公司名稱' AFTER guarantor2_phone;
ALTER TABLE cases ADD COLUMN guarantor2_job_title VARCHAR(50) COMMENT '保人2職稱' AFTER guarantor2_company_name;
ALTER TABLE cases ADD COLUMN guarantor2_seniority_year VARCHAR(20) COMMENT '保人2年資' AFTER guarantor2_job_title;
ALTER TABLE cases ADD COLUMN guarantor2_company_address VARCHAR(200) COMMENT '保人2公司地址' AFTER guarantor2_seniority_year;
ALTER TABLE cases ADD COLUMN guarantor2_company_phone VARCHAR(20) COMMENT '保人2公司電話' AFTER guarantor2_company_address;
ALTER TABLE cases ADD COLUMN guarantor2_company_ext VARCHAR(10) COMMENT '保人2分機' AFTER guarantor2_company_phone;
ALTER TABLE cases ADD COLUMN guarantor2_monthly_salary VARCHAR(20) COMMENT '保人2月薪' AFTER guarantor2_company_ext;

-- 6. 聯絡人擴充（在現有欄位之後新增）
ALTER TABLE cases ADD COLUMN contact1_relationship VARCHAR(50) COMMENT '聯絡人1關係' AFTER contact1_name;
ALTER TABLE cases ADD COLUMN contact1_is_confidential VARCHAR(10) COMMENT '聯絡人1是否保密' AFTER contact1_phone;
ALTER TABLE cases ADD COLUMN contact2_relationship VARCHAR(50) COMMENT '聯絡人2關係' AFTER contact2_name;
ALTER TABLE cases ADD COLUMN contact2_is_confidential VARCHAR(10) COMMENT '聯絡人2是否保密' AFTER contact2_phone;
ALTER TABLE cases ADD COLUMN contact3_relationship VARCHAR(50) COMMENT '聯絡人3關係' AFTER contact3_name;
ALTER TABLE cases ADD COLUMN contact3_is_confidential VARCHAR(10) COMMENT '聯絡人3是否保密' AFTER contact3_phone;

-- 完成！檢查表結構
SELECT '升級完成！請執行 DESCRIBE cases; 檢查結果' AS status;
