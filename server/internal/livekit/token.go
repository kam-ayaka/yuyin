package livekit

import (
	"fmt"
	"time"

	"github.com/livekit/protocol/auth"

	"yuyin/server/internal/service"
)

// 这里是 LiveKit token 适配层。
// 当前保留 stub 模式是为了让 API 骨架先跑通。
// DeepSeek 接力时要优先确认当前依赖版本对应的 auth API 是否一致，
// 然后补成真实可联调的 token 生成逻辑。

type TokenProvider struct {
	apiKey          string
	apiSecret       string
	allowFakeTokens bool
}

func NewTokenProvider(
	apiKey string,
	apiSecret string,
	allowFakeTokens bool,
) *TokenProvider {
	return &TokenProvider{
		apiKey:          apiKey,
		apiSecret:       apiSecret,
		allowFakeTokens: allowFakeTokens,
	}
}

func (p *TokenProvider) IssueJoinToken(
	roomName string,
	identity string,
	displayName string,
	roomAdmin bool,
) (service.IssuedToken, error) {
	if p.apiKey == "" || p.apiSecret == "" {
		if p.allowFakeTokens {
			return service.IssuedToken{
				Value: "DEV_ONLY_FAKE_TOKEN_NEEDS_REAL_LIVEKIT_CONFIG",
				Mode:  "stub",
			}, nil
		}

		return service.IssuedToken{}, fmt.Errorf("livekit credentials are missing")
	}

	canPublish := true
	canPublishData := true
	canSubscribe := true

	at := auth.NewAccessToken(p.apiKey, p.apiSecret)
	grant := &auth.VideoGrant{
		RoomJoin:       true,
		Room:           roomName,
		RoomAdmin:      roomAdmin,
		CanPublish:     &canPublish,
		CanPublishData: &canPublishData,
		CanSubscribe:   &canSubscribe,
	}

	at.SetVideoGrant(grant).
		SetName(displayName).
		SetIdentity(identity).
		SetValidFor(time.Hour)

	token, err := at.ToJWT()
	if err != nil {
		return service.IssuedToken{}, err
	}

	return service.IssuedToken{
		Value: token,
		Mode:  "real",
	}, nil
}
