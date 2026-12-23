package bilibiliclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"strings"
)

// FetchCreatorCard 通过轻量公开名片接口获取 UP 主昵称与头像地址。
func (c *Client) FetchCreatorCard(ctx context.Context, uid int64) (CreatorProfile, error) {
	if uid <= 0 {
		return CreatorProfile{}, fmt.Errorf("%w: bilibili UID must be positive", ErrInvalidArgument)
	}
	endpoint := fmt.Sprintf("%s%s?mid=%d", c.apiBaseURL, CreatorCardPath, uid)
	result, err := c.get(ctx, endpoint, c.session.headers())
	if err != nil {
		return CreatorProfile{}, err
	}
	c.session.absorbCookies(result.Cookies)
	return DecodeCreatorCard(uid, result.Payload)
}

type creatorCardResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Card struct {
			MID  flexInt64 `json:"mid"`
			Name string    `json:"name"`
			Face string    `json:"face"`
		} `json:"card"`
	} `json:"data"`
}

// DecodeCreatorCard 解码 /x/web-interface/card 原始 JSON 响应。
func DecodeCreatorCard(uid int64, payload []byte) (CreatorProfile, error) {
	var answer creatorCardResponse
	if err := json.Unmarshal(payload, &answer); err != nil {
		return CreatorProfile{}, bad("creator card is not an object", payload)
	}
	if answer.Code != 0 {
		return CreatorProfile{}, badRejected("creator card API", rejected("creator card API", answer.Code, answer.Message), answer.Code, payload)
	}
	card := answer.Data.Card
	name := strings.TrimSpace(card.Name)
	if int64(card.MID) != uid || name == "" {
		return CreatorProfile{}, bad("creator card has no valid profile", payload)
	}
	return CreatorProfile{
		UID:       uid,
		Name:      name,
		AvatarURL: strings.TrimSpace(card.Face),
	}, nil
}

// FetchAvatar 下载并校验 UP 头像字节（纯标准库支持 PNG/JPEG/GIF 及 WebP 容器魔数识别）。
func (c *Client) FetchAvatar(ctx context.Context, rawURL string) ([]byte, error) {
	endpoint := c.NormalizeAvatarURL(rawURL)
	if endpoint == "" {
		return nil, fmt.Errorf("%w: avatar URL is empty", ErrInvalidArgument)
	}
	result, err := c.get(ctx, endpoint, BrowserHeaders())
	if err != nil {
		return nil, err
	}
	if !isSupportedImage(result.Payload) {
		return nil, bad("avatar payload is not a supported image", result.Payload)
	}
	return append([]byte(nil), result.Payload...), nil
}

func isSupportedImage(raw []byte) bool {
	if isWebP(raw) {
		return true
	}
	_, _, err := image.DecodeConfig(bytes.NewReader(raw))
	return err == nil
}

// isWebP 识别标准 RIFF....WEBP 容器头部，避免为了 WebP 格式引入额外第三方依赖。
func isWebP(raw []byte) bool {
	return len(raw) >= 12 &&
		raw[0] == 'R' && raw[1] == 'I' && raw[2] == 'F' && raw[3] == 'F' &&
		raw[8] == 'W' && raw[9] == 'E' && raw[10] == 'B' && raw[11] == 'P'
}
