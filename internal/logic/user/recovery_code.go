package user

import (
	"backend/internal/dao"
	"backend/internal/model/entity"
	"backend/utility"
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
)

// findRecoveryCode 比對使用者輸入的復原碼，回傳符合的未使用復原碼 ID；0 代表沒有符合的
func findRecoveryCode(ctx context.Context, userId int, input string) (id int, err error) {
	// 正規化後長度不對就不可能比對成功
	if len(utility.NormalizeRecoveryCode(input)) != utility.RecoveryCodeLen {
		return 0, nil
	}

	cols := dao.UserRecoveryCodes.Columns()
	var codes []entity.UserRecoveryCodes
	err = dao.UserRecoveryCodes.Ctx(ctx).
		Fields(cols.Id, cols.CodeHash).
		Where(cols.UserId, userId).
		WhereNull(cols.UsedAt).
		OrderAsc(cols.Id).
		Scan(&codes)
	if err != nil {
		return 0, gerror.WrapCode(gcode.CodeInternalError, err, "復原碼讀取失敗")
	}

	for _, code := range codes {
		if utility.CompareRecoveryCode(input, code.CodeHash) {
			return code.Id, nil
		}
	}
	return 0, nil
}

// VerifyRecoveryCode 只比對使用者輸入的復原碼，不標記為已使用（重設驗證器的重新驗證用）
func VerifyRecoveryCode(ctx context.Context, userId int, input string) (ok bool, err error) {
	id, err := findRecoveryCode(ctx, userId, input)
	if err != nil {
		return false, err
	}
	return id != 0, nil
}

// VerifyAndUseRecoveryCode 比對使用者輸入的復原碼，成功時標記為已使用
func VerifyAndUseRecoveryCode(ctx context.Context, userId int, input string) (ok bool, err error) {
	id, err := findRecoveryCode(ctx, userId, input)
	if err != nil || id == 0 {
		return false, err
	}

	cols := dao.UserRecoveryCodes.Columns()
	result, err := dao.UserRecoveryCodes.Ctx(ctx).
		Data(cols.UsedAt, gtime.Now()).
		Where(cols.Id, id).
		WhereNull(cols.UsedAt).
		Update()
	if err != nil {
		return false, gerror.WrapCode(gcode.CodeInternalError, err, "復原碼使用紀錄寫入失敗")
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, gerror.WrapCode(gcode.CodeInternalError, err, "復原碼使用紀錄寫入失敗")
	}
	// 0 筆代表同一組復原碼已被並行請求搶先使用
	return affected == 1, nil
}

// CountRemainingRecoveryCodes 回傳使用者尚未使用的復原碼數量
func CountRemainingRecoveryCodes(ctx context.Context, userId int) (int, error) {
	cols := dao.UserRecoveryCodes.Columns()
	count, err := dao.UserRecoveryCodes.Ctx(ctx).
		Where(cols.UserId, userId).
		WhereNull(cols.UsedAt).
		Count()
	if err != nil {
		return 0, gerror.WrapCode(gcode.CodeInternalError, err, "復原碼數量讀取失敗")
	}
	return count, nil
}
