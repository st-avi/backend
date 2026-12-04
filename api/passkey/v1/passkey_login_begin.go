package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type BeginPasskeyLoginReq struct {
	g.Meta `path:"/passkey/login/begin" tags:"Passkey" sm:"開始 Passkey 登入" dc:"不需輸入帳號；回傳的 publicKey 傳入瀏覽器 PublicKeyCredential.parseRequestOptionsFromJSON()，並以 HttpOnly Cookie 暫存 challenge 的 session" method:"post"`
}

type BeginPasskeyLoginRes struct {
	g.Meta    `status:"200" resEg:"api/example/passkey/v1/passkey_login_begin.json"`
	PublicKey any `json:"publicKey"`
}
