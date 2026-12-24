package user

import (
	v1 "backend/api/user/v1"
	"backend/internal/consts"
	"backend/internal/dao"
	"backend/internal/model/entity"
	"backend/utility"
	"context"
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) GetUsers(ctx context.Context, req *v1.GetUsersReq) (res *v1.GetUsersRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	cols := dao.Users.Columns()
	m := dao.Users.Ctx(ctx)
	if keyword := strings.TrimSpace(req.Keyword); keyword != "" {
		pattern := utility.LikeContains(keyword)
		m = m.Where("(username ILIKE ? OR email ILIKE ?)", pattern, pattern)
	}

	var (
		users []entity.Users
		total int
	)
	err = m.OrderDesc(cols.Id).Page(req.Page, req.Size).ScanAndCount(&users, &total, false)
	if err != nil {
		g.Log().Error(ctx, "取得使用者列表失敗: ", err)
		r.Response.Status = http.StatusInternalServerError
		return nil, gerror.NewCode(gcode.CodeInternalError, "取得使用者列表失敗")
	}

	list := make([]v1.GetUsersData, 0, len(users))
	for _, user := range users {
		list = append(list, v1.GetUsersData{
			Id:           user.Id,
			Username:     user.Username,
			Email:        user.Email,
			PhoneCountry: user.PhoneCountry,
			PhoneNumber:  user.PhoneNumber,
			Role:         consts.Role(user.RoleId).String(),
			Avatar:       utility.S3FileUrl(user.Avatar),
			CreatedAt:    user.CreatedAt,
		})
	}

	return &v1.GetUsersRes{
		List:  list,
		Total: total,
	}, nil
}
