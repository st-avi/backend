package utility

import (
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/gctx"
)

// WebAuthnSessionTTL 為 begin → finish 之間 challenge 的有效時間
const WebAuthnSessionTTL = 5 * time.Minute

var WebAuthn *webauthn.WebAuthn

func init() {
	ctx := gctx.New()

	rpId, err := gcfg.Instance().Get(ctx, "webauthn.rpId")
	if err != nil {
		panic("webauthn.rpId 讀取失敗: " + err.Error())
	}
	rpDisplayName, err := gcfg.Instance().Get(ctx, "webauthn.rpDisplayName")
	if err != nil {
		panic("webauthn.rpDisplayName 讀取失敗: " + err.Error())
	}
	rpOrigins, err := gcfg.Instance().Get(ctx, "webauthn.rpOrigins")
	if err != nil {
		panic("webauthn.rpOrigins 讀取失敗: " + err.Error())
	}

	timeout := webauthn.TimeoutConfig{
		Enforce:    true,
		Timeout:    WebAuthnSessionTTL,
		TimeoutUVD: WebAuthnSessionTTL,
	}

	WebAuthn, err = webauthn.New(&webauthn.Config{
		RPID:                  rpId.String(),
		RPDisplayName:         rpDisplayName.String(),
		RPOrigins:             rpOrigins.Strings(),
		AttestationPreference: protocol.PreferNoAttestation,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			RequireResidentKey: protocol.ResidentKeyRequired(),
			ResidentKey:        protocol.ResidentKeyRequirementRequired,
			UserVerification:   protocol.VerificationPreferred,
		},
		Timeouts: webauthn.TimeoutsConfig{
			Login:        timeout,
			Registration: timeout,
		},
	})
	if err != nil {
		panic("WebAuthn 初始化失敗: " + err.Error())
	}
}
