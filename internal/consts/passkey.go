package consts

const (
	PasskeyMaxPerUser    = 10               // 每位使用者最多可註冊的 Passkey 數量
	PasskeySessionCookie = "passkeySession" // 登入流程暫存 challenge 用的 Cookie 名稱
	PasskeyDefaultName   = "Passkey"        // 未指定名稱時的預設名稱
)
