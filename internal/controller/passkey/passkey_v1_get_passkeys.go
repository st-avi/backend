package passkey

import (
	v1 "backend/api/passkey/v1"
	"backend/internal/logic/user"
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) GetPasskeys(ctx context.Context, req *v1.GetPasskeysReq) (res *v1.GetPasskeysRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	rows, err := user.ListPasskeys(ctx, r.GetCtxVar("userId").Int())
	if err != nil {
		return nil, respondError(ctx, r, err)
	}

	passkeys := make([]v1.PasskeyItem, 0, len(rows))
	for _, row := range rows {
		credential := user.CredentialFromEntity(row)
		passkeys = append(passkeys, v1.PasskeyItem{
			Id:         row.Id,
			Name:       row.Name,
			Synced:     credential.Flags.BackupState,
			Transports: row.Transports,
			CreatedAt:  row.CreatedAt,
			LastUsedAt: row.LastUsedAt,
		})
	}

	return &v1.GetPasskeysRes{Passkeys: passkeys}, nil
}
