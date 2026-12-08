package user

import (
	v1 "backend/api/user/v1"
	"backend/internal/consts"
	"backend/internal/dao"
	"backend/internal/model/entity"
	"backend/utility"
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// EmailChangeTTL 變更信箱 begin → finish 之間的有效時間
const EmailChangeTTL = 15 * time.Minute

var (
	ErrUserNotFound          = gerror.NewCode(gcode.CodeNotAuthorized, "無效的 token")
	ErrUsernameLength        = gerror.NewCode(gcode.CodeValidationFailed, "使用者名稱長度需為 3~40")
	ErrPhoneNumberInvalid    = gerror.NewCode(gcode.CodeValidationFailed, "電話號碼格式錯誤")
	ErrPasswordUnchanged     = gerror.NewCode(gcode.CodeValidationFailed, "新密碼不可與目前密碼相同")
	ErrEmailUnchanged        = gerror.NewCode(gcode.CodeValidationFailed, "新信箱不可與目前信箱相同")
	ErrEmailChangeExpired    = gerror.NewCode(gcode.CodeValidationFailed, "變更信箱流程已過期，請重新開始")
	ErrDeleteConfirmMismatch = gerror.NewCode(gcode.CodeValidationFailed, "確認文字與使用者名稱不符")
	ErrLastAdmin             = gerror.NewCode(gcode.CodeBusinessValidationFailed, "無法刪除最後一位管理員")
)

func emailChangeKey(userId int) string {
	return consts.CacheEmailChange + strconv.Itoa(userId)
}

// GetUser 讀取使用者（已軟刪除的視為不存在，回 ErrUserNotFound → 401）
func GetUser(ctx context.Context, userId int) (*entity.Users, error) {
	var user entity.Users
	err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, userId).Scan(&user)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.WrapCode(gcode.CodeInternalError, err, "使用者讀取失敗")
	}
	if user.Id == 0 {
		return nil, ErrUserNotFound
	}
	return &user, nil
}

// UpdateProfile 只更新有帶的欄位（nil 代表不修改），回傳更新後的使用者
//   - phone_number 為空字串代表清空電話，國碼一併清空
//   - 使用者名稱衝突（含已軟刪除的帳號、並行搶名稱造成的 UNIQUE 衝突）→ ErrUsernameTaken（409）
func UpdateProfile(ctx context.Context, userId int, req *v1.UpdateProfileReq) (*entity.Users, error) {
	user, err := GetUser(ctx, userId)
	if err != nil {
		return nil, err
	}

	cols := dao.Users.Columns()
	data := g.Map{}
	usernameChanged := false
	if req.Username != nil && *req.Username != user.Username {
		// length 規則遇到空字串會略過（非 required），這裡補上
		if *req.Username == "" {
			return nil, ErrUsernameLength
		}
		if err = checkUsernameAvailable(ctx, *req.Username); err != nil {
			return nil, err
		}
		data[cols.Username] = *req.Username
		usernameChanged = true
	}
	if req.PhoneNumber != nil && *req.PhoneNumber == "" {
		data[cols.PhoneNumber] = ""
		data[cols.PhoneCountry] = ""
	} else {
		if req.PhoneNumber != nil {
			phone := utility.NormalizePhoneNumber(*req.PhoneNumber)
			if phone == "" { // 全是 0
				return nil, ErrPhoneNumberInvalid
			}
			data[cols.PhoneNumber] = phone
		}
		if req.PhoneCountry != nil {
			data[cols.PhoneCountry] = *req.PhoneCountry
		}
	}
	if len(data) == 0 {
		return user, nil
	}

	if _, err = dao.Users.Ctx(ctx).Where(cols.Id, userId).Data(data).Update(); err != nil {
		// 檢查與更新之間仍可能被搶走名稱（UNIQUE 衝突），再確認一次以回傳正確錯誤
		if usernameChanged {
			if conflictErr := checkUsernameAvailable(ctx, *req.Username); conflictErr != nil && gerror.Code(conflictErr) != gcode.CodeInternalError {
				return nil, conflictErr
			}
		}
		return nil, gerror.WrapCode(gcode.CodeInternalError, err, "個人資料更新失敗")
	}
	return GetUser(ctx, userId)
}

// ChangePassword 重新驗證後更新密碼；撤銷 session、重新簽發 token 與寄通知信由呼叫端處理
func ChangePassword(ctx context.Context, userId int, password, totp, newPassword string) error {
	// 重新驗證成功代表 password 就是目前密碼，因此直接比對輸入即可，
	// 不需要等重新驗證後才比對（避免白白用掉 TOTP），也不會變成猜密碼的管道
	if newPassword == password {
		return ErrPasswordUnchanged
	}
	if err := VerifyReauth(ctx, userId, password, totp); err != nil {
		return err
	}

	hash, err := utility.HashSecret(newPassword)
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "密碼 Hash 失敗")
	}
	cols := dao.Users.Columns()
	result, err := dao.Users.Ctx(ctx).Where(cols.Id, userId).Data(g.Map{cols.Password: hash}).Update()
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "密碼更新失敗")
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return ErrUserNotFound
	}
	return nil
}

// BeginChangeEmail 重新驗證後寄驗證碼到新信箱，並暫存新信箱 15 分鐘
func BeginChangeEmail(ctx context.Context, userId int, password, totp, newEmail string) error {
	if err := VerifyReauth(ctx, userId, password, totp); err != nil {
		return err
	}
	newEmail = utility.NormalizeEmail(newEmail)

	user, err := GetUser(ctx, userId)
	if err != nil {
		return err
	}
	// 先比對目前信箱，否則會被 CheckRegisterEmail 當成「已被註冊」回 409
	if newEmail == user.Email {
		return ErrEmailUnchanged
	}
	if err = CheckRegisterEmail(ctx, newEmail); err != nil {
		return err
	}

	// 先存新信箱再寄信：即使寄送被冷卻擋下，也能之後用 resend 重寄，不需再用一組 TOTP
	if err = g.Redis().SetEX(ctx, emailChangeKey(userId), newEmail, int64(EmailChangeTTL.Seconds())); err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "變更信箱資料儲存失敗")
	}
	return SendVerifyCode(ctx, consts.VerifyPurposeChangeEmail, newEmail)
}

// getPendingEmailChange 讀取暫存的新信箱，不存在回 ErrEmailChangeExpired
func getPendingEmailChange(ctx context.Context, userId int) (string, error) {
	value, err := g.Redis().Get(ctx, emailChangeKey(userId))
	if err != nil {
		return "", gerror.WrapCode(gcode.CodeInternalError, err, "變更信箱資料讀取失敗")
	}
	if value.IsNil() || value.IsEmpty() {
		return "", ErrEmailChangeExpired
	}
	return value.String(), nil
}

// ResendChangeEmailCode 重寄驗證碼到暫存的新信箱（沿用驗證碼本身的冷卻與次數限制）
func ResendChangeEmailCode(ctx context.Context, userId int) error {
	newEmail, err := getPendingEmailChange(ctx, userId)
	if err != nil {
		return err
	}
	return SendVerifyCode(ctx, consts.VerifyPurposeChangeEmail, newEmail)
}

// FinishChangeEmail 驗證新信箱的驗證碼後更新登入信箱，回傳舊信箱與新信箱
func FinishChangeEmail(ctx context.Context, userId int, code string) (oldEmail, newEmail string, err error) {
	newEmail, err = getPendingEmailChange(ctx, userId)
	if err != nil {
		return "", "", err
	}
	if err = CheckVerifyCode(ctx, consts.VerifyPurposeChangeEmail, newEmail, code); err != nil {
		return "", "", err
	}

	user, err := GetUser(ctx, userId)
	if err != nil {
		return "", "", err
	}
	oldEmail = user.Email

	// begin 之後新信箱可能已被註冊，這時流程無法完成，直接作廢
	if err = checkEmailAvailable(ctx, newEmail); err != nil {
		if gerror.Code(err) != gcode.CodeInternalError {
			clearEmailChange(ctx, userId, newEmail)
		}
		return "", "", err
	}

	cols := dao.Users.Columns()
	result, err := dao.Users.Ctx(ctx).Where(cols.Id, userId).Data(g.Map{cols.Email: newEmail}).Update()
	if err != nil {
		// 檢查與更新之間仍可能被搶註（UNIQUE 衝突），再確認一次以回傳正確錯誤
		if conflictErr := checkEmailAvailable(ctx, newEmail); conflictErr != nil && gerror.Code(conflictErr) != gcode.CodeInternalError {
			clearEmailChange(ctx, userId, newEmail)
			return "", "", conflictErr
		}
		return "", "", gerror.WrapCode(gcode.CodeInternalError, err, "信箱更新失敗")
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return "", "", ErrUserNotFound
	}

	clearEmailChange(ctx, userId, newEmail)
	return oldEmail, newEmail, nil
}

// clearEmailChange 清除暫存的新信箱與驗證碼
func clearEmailChange(ctx context.Context, userId int, newEmail string) {
	if _, err := g.Redis().Del(ctx, emailChangeKey(userId)); err != nil {
		g.Log().Error(ctx, "清理變更信箱資料失敗: ", err)
	}
	ClearVerifyCode(ctx, consts.VerifyPurposeChangeEmail, newEmail)
}

// DeleteAccount 確認文字、重新驗證後軟刪除帳號，回傳刪除前的 Email（寄通知信用）
// 撤銷 session、清 cookie 與寄通知信由呼叫端處理
func DeleteAccount(ctx context.Context, userId int, password, totp, confirm string) (email string, err error) {
	user, err := GetUser(ctx, userId)
	if err != nil {
		return "", err
	}
	// 確認文字與最後一位管理員先檢查，避免白白用掉 TOTP
	if confirm != user.Username {
		return "", ErrDeleteConfirmMismatch
	}
	isAdmin := user.RoleId == int(consts.RoleAdmin)
	if isAdmin {
		if err = checkNotLastAdmin(ctx, nil); err != nil {
			return "", err
		}
	}

	if err = VerifyReauth(ctx, userId, password, totp); err != nil {
		return "", err
	}

	cols := dao.Users.Columns()
	err = dao.Users.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 鎖住所有管理員再計算一次，避免兩位管理員同時刪除帳號
		if isAdmin {
			if err := checkNotLastAdmin(ctx, tx); err != nil {
				return err
			}
		}
		// users 有 deleted_at，dao 的 Delete 會自動改為軟刪除
		result, err := dao.Users.Ctx(ctx).TX(tx).Where(cols.Id, userId).Delete()
		if err != nil {
			return gerror.WrapCode(gcode.CodeInternalError, err, "帳號刪除失敗")
		}
		if n, _ := result.RowsAffected(); n == 0 {
			return ErrUserNotFound
		}
		return nil
	})
	if err != nil {
		return "", err
	}

	if _, err = g.Redis().Del(ctx, emailChangeKey(userId)); err != nil {
		g.Log().Error(ctx, "清理變更信箱資料失敗: ", err)
	}
	return user.Email, nil
}

// checkNotLastAdmin 檢查除了目前這位之外仍有其他（未刪除的）管理員；tx 不為 nil 時以 FOR UPDATE 鎖住管理員資料列
func checkNotLastAdmin(ctx context.Context, tx gdb.TX) error {
	cols := dao.Users.Columns()
	m := dao.Users.Ctx(ctx).Fields(cols.Id).Where(cols.RoleId, int(consts.RoleAdmin))
	if tx != nil {
		m = m.TX(tx).LockUpdate()
	}
	ids, err := m.Array()
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "管理員讀取失敗")
	}
	if len(ids) <= 1 {
		return ErrLastAdmin
	}
	return nil
}
