package user

import (
	v1 "backend/api/user/v1"
	"backend/internal/consts"
	"backend/internal/dao"
	"backend/internal/model/do"
	"backend/utility"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	disposable "github.com/rocketlaunchr/anti-disposable-email"
)

const (
	RegisterSessionTTL       = 15 * time.Minute // begin → finish 之間的有效時間
	registerTotpMaxAttempts  = 5                // finish 最多可嘗試輸入 TOTP 的次數
	registerSessionIdByteLen = 32
)

var (
	ErrEmailDisposable             = gerror.NewCode(gcode.CodeBusinessValidationFailed, "不允許使用一次性信箱")
	ErrEmailRegistered             = gerror.NewCode(gcode.CodeBusinessValidationFailed, "Email 已經被註冊")
	ErrUsernameTaken               = gerror.NewCode(gcode.CodeBusinessValidationFailed, "使用者名稱已被使用")
	ErrRegisterSessionExpired      = gerror.NewCode(gcode.CodeValidationFailed, "註冊資料已過期，請重新註冊")
	ErrRegisterTotpWrong           = gerror.NewCode(gcode.CodeValidationFailed, "TOTP 錯誤")
	ErrRegisterTotpTooManyAttempts = gerror.NewCode(gcode.CodeValidationFailed, "TOTP 錯誤次數過多，請重新註冊")
)

// registerSession 為 begin 階段暫存在 Redis 的註冊資料
type registerSession struct {
	Email        string `json:"email"`
	Username     string `json:"username"`
	PasswordHash string `json:"passwordHash"`
	PhoneCountry string `json:"phoneCountry"`
	PhoneNumber  string `json:"phoneNumber"`
	TotpSecret   string `json:"totpSecret"` // 已加密
}

// CheckRegisterEmail 檢查 Email 可用於註冊：不可為一次性信箱、不可已被註冊
func CheckRegisterEmail(ctx context.Context, email string) error {
	email = utility.NormalizeEmail(email)
	parsedEmail, _ := disposable.ParseEmail(email)
	if parsedEmail.Disposable {
		return ErrEmailDisposable
	}
	return checkEmailAvailable(ctx, email)
}

// checkEmailAvailable 檢查 Email 是否未被使用（email 需已正規化）
// 包含已軟刪除的帳號：徹底刪除前 UNIQUE 仍被佔用，避免 INSERT / UPDATE 撞到 UNIQUE
func checkEmailAvailable(ctx context.Context, email string) error {
	exist, err := dao.Users.Ctx(ctx).Unscoped().Where(dao.Users.Columns().Email, email).Exist()
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "使用者讀取失敗")
	}
	if exist {
		return ErrEmailRegistered
	}
	return nil
}

// checkUsernameAvailable 檢查使用者名稱是否未被使用（包含已軟刪除的帳號，理由同 checkEmailAvailable）
func checkUsernameAvailable(ctx context.Context, username string) error {
	exist, err := dao.Users.Ctx(ctx).Unscoped().Where(dao.Users.Columns().Username, username).Exist()
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "使用者讀取失敗")
	}
	if exist {
		return ErrUsernameTaken
	}
	return nil
}

// BeginRegister 檢查註冊資料與 Email 驗證碼，產生 TOTP secret 並暫存，尚未建立帳號
func BeginRegister(ctx context.Context, req *v1.BeginRegisterReq) (sessionId, totpQR, totpSecret string, err error) {
	email := utility.NormalizeEmail(req.Email)
	if err = CheckRegisterEmail(ctx, email); err != nil {
		return "", "", "", err
	}
	if err = checkUsernameAvailable(ctx, req.Username); err != nil {
		return "", "", "", err
	}

	// Email 驗證碼通過後即清除，finish 失敗時不需要重新收信
	if err = CheckVerifyCode(ctx, consts.VerifyPurposeRegister, email, req.VerifyEmailCode); err != nil {
		return "", "", "", err
	}
	ClearVerifyCode(ctx, consts.VerifyPurposeRegister, email)

	passwordHash, err := utility.HashSecret(req.Password)
	if err != nil {
		return "", "", "", gerror.WrapCode(gcode.CodeInternalError, err, "密碼 Hash 失敗")
	}
	totpSecret, totpQR, err = utility.GenTotp(email)
	if err != nil {
		return "", "", "", gerror.WrapCode(gcode.CodeInternalError, err, "TOTP 產生失敗")
	}
	encryptedSecret, err := utility.EncryptTotpSecret(totpSecret)
	if err != nil {
		return "", "", "", gerror.WrapCode(gcode.CodeInternalError, err, "TOTP secret 加密失敗")
	}

	phoneCountry, phoneNumber := req.PhoneCountry, utility.NormalizePhoneNumber(req.PhoneNumber)
	if phoneNumber == "" {
		if req.PhoneNumber != "" { // 全是 0
			return "", "", "", ErrPhoneNumberInvalid
		}
		phoneCountry = ""
	}

	data, err := json.Marshal(registerSession{
		Email:        email,
		Username:     req.Username,
		PasswordHash: passwordHash,
		PhoneCountry: phoneCountry,
		PhoneNumber:  phoneNumber,
		TotpSecret:   encryptedSecret,
	})
	if err != nil {
		return "", "", "", gerror.WrapCode(gcode.CodeInternalError, err, "註冊資料序列化失敗")
	}

	idBytes := make([]byte, registerSessionIdByteLen)
	if _, err = rand.Read(idBytes); err != nil {
		return "", "", "", gerror.WrapCode(gcode.CodeInternalError, err, "註冊 session 產生失敗")
	}
	sessionId = base64.RawURLEncoding.EncodeToString(idBytes)

	err = g.Redis().SetEX(ctx, consts.CacheRegisterSession+sessionId, data, int64(RegisterSessionTTL.Seconds()))
	if err != nil {
		return "", "", "", gerror.WrapCode(gcode.CodeInternalError, err, "註冊資料儲存失敗")
	}
	return sessionId, totpQR, totpSecret, nil
}

// FinishRegister 驗證 TOTP 後建立帳號與復原碼，回傳新使用者 ID 與復原碼原文（只會出現這一次）
func FinishRegister(ctx context.Context, sessionId, totpCode string) (userId int, recoveryCodes []string, err error) {
	sessionKey := consts.CacheRegisterSession + sessionId
	attemptsKey := consts.CacheRegisterAttempts + sessionId

	value, err := g.Redis().Get(ctx, sessionKey)
	if err != nil {
		return 0, nil, gerror.WrapCode(gcode.CodeInternalError, err, "註冊資料讀取失敗")
	}
	if value.IsNil() || value.IsEmpty() {
		return 0, nil, ErrRegisterSessionExpired
	}
	var session registerSession
	if err = json.Unmarshal(value.Bytes(), &session); err != nil {
		return 0, nil, gerror.WrapCode(gcode.CodeInternalError, err, "註冊資料解析失敗")
	}

	// TOTP 嘗試次數上限
	attempts, err := g.Redis().Incr(ctx, attemptsKey)
	if err != nil {
		return 0, nil, gerror.WrapCode(gcode.CodeInternalError, err, "TOTP 嘗試次數更新失敗")
	}
	if attempts == 1 {
		if _, err = g.Redis().Expire(ctx, attemptsKey, int64(RegisterSessionTTL.Seconds())); err != nil {
			return 0, nil, gerror.WrapCode(gcode.CodeInternalError, err, "TOTP 嘗試次數設定失敗")
		}
	}
	if attempts > registerTotpMaxAttempts {
		clearRegisterSession(ctx, sessionId)
		return 0, nil, ErrRegisterTotpTooManyAttempts
	}

	secret, err := utility.DecryptTotpSecret(session.TotpSecret)
	if err != nil {
		return 0, nil, gerror.WrapCode(gcode.CodeInternalError, err, "TOTP secret 解密失敗")
	}
	if !utility.ValidateTotp(totpCode, secret) {
		return 0, nil, ErrRegisterTotpWrong
	}

	// begin 之後可能被搶先註冊，這時 session 已無法完成，直接作廢
	if err = checkRegisterConflict(ctx, session); err != nil {
		if gerror.Code(err) != gcode.CodeInternalError {
			clearRegisterSession(ctx, sessionId)
		}
		return 0, nil, err
	}

	recoveryCodes, recoveryHashes, err := utility.GenRecoveryCodes()
	if err != nil {
		return 0, nil, gerror.WrapCode(gcode.CodeInternalError, err, "復原碼產生失敗")
	}

	err = dao.Users.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		id, err := dao.Users.Ctx(ctx).TX(tx).Data(do.Users{
			Username:     session.Username,
			Email:        session.Email,
			Password:     session.PasswordHash,
			PhoneCountry: session.PhoneCountry,
			PhoneNumber:  session.PhoneNumber,
			RoleId:       consts.RoleUser,
			TotpSecret:   session.TotpSecret,
		}).InsertAndGetId()
		if err != nil {
			return err
		}
		userId = int(id)

		rows := make([]do.UserRecoveryCodes, 0, len(recoveryHashes))
		for _, hash := range recoveryHashes {
			rows = append(rows, do.UserRecoveryCodes{UserId: userId, CodeHash: hash})
		}
		_, err = dao.UserRecoveryCodes.Ctx(ctx).TX(tx).Data(rows).Insert()
		return err
	})
	if err != nil {
		// 檢查與寫入之間仍可能被搶註（UNIQUE 衝突），再確認一次以回傳正確錯誤
		if conflictErr := checkRegisterConflict(ctx, session); conflictErr != nil && gerror.Code(conflictErr) != gcode.CodeInternalError {
			clearRegisterSession(ctx, sessionId)
			return 0, nil, conflictErr
		}
		return 0, nil, gerror.WrapCode(gcode.CodeInternalError, err, "新增使用者失敗")
	}

	clearRegisterSession(ctx, sessionId)

	// 註冊用掉的 TOTP 碼不能馬上再拿去登入
	if _, err = markTotpUsed(ctx, userId, totpCode); err != nil {
		g.Log().Error(ctx, "標記 TOTP 已使用失敗: ", err)
	}

	return userId, recoveryCodes, nil
}

func checkRegisterConflict(ctx context.Context, session registerSession) error {
	if err := checkEmailAvailable(ctx, session.Email); err != nil {
		return err
	}
	return checkUsernameAvailable(ctx, session.Username)
}

func clearRegisterSession(ctx context.Context, sessionId string) {
	_, err := g.Redis().Del(ctx, consts.CacheRegisterSession+sessionId, consts.CacheRegisterAttempts+sessionId)
	if err != nil {
		g.Log().Error(ctx, "清理註冊資料失敗: ", err)
	}
}
