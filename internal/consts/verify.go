package consts

// VerifyPurpose 為 Email 驗證碼的用途，不同用途的驗證碼互不通用
type VerifyPurpose string

const (
	VerifyPurposeRegister      VerifyPurpose = "register"       // 註冊
	VerifyPurposeChangeEmail   VerifyPurpose = "change_email"   // 變更信箱
	VerifyPurposeResetPassword VerifyPurpose = "reset_password" // 忘記密碼
)
