package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode"
)

const (
	wxErrConnection     = "无法连接 WeChatPadPro 服务，请检查地址与服务运行状态"
	wxErrTokenDecrypt   = "微信 Access Token 解密失败（可能是 TOTP_ENCRYPTION_KEY 变更），请在设置页重新保存 Token"
	wxErrNotOnline      = "WeChatPadPro 微信账号未在线，请先完成扫码登录"
	wxContactMaxPages   = 50
	wxContactBatchSize  = 20
	wxHTTPTimeout       = 20 * time.Second
	wxMaxResponseBytes  = 4 << 20
)

type wxPadClient struct {
	baseURL     string
	accessToken string
	http        *http.Client
}

type wxPadResponse struct {
	Code      int64           `json:"Code"`
	Success   bool            `json:"Success"`
	Message   string          `json:"Message"`
	CodeValue string          `json:"CodeValue"`
	Data      json.RawMessage `json:"Data"`
}

type wxPadLoginStatusData struct {
	Online      bool   `json:"online"`
	LoginState  string `json:"loginState"`
	WxID        string `json:"wxid"`
	NickName    string `json:"nickName"`
	LoginErrMsg string `json:"loginErrMsg"`
}

type wxPadInitContactData struct {
	CurrentWxcontactSeq       int32    `json:"CurrentWxcontactSeq"`
	CurrentChatRoomContactSeq int32    `json:"CurrentChatRoomContactSeq"`
	CountinueFlag             int32    `json:"CountinueFlag"`
	ContactUsernameList       []string `json:"ContactUsernameList"`
}

type wxPadSKString struct {
	Value string `json:"string"`
}

type wxPadContactDetailData struct {
	ContactList []struct {
		UserName *wxPadSKString `json:"UserName"`
		NickName *wxPadSKString `json:"NickName"`
		Remark   *wxPadSKString `json:"Remark"`
	} `json:"ContactList"`
}

func newWXPadClient(cfg GroupMonitorWeChatSettings, accessToken string) (*wxPadClient, error) {
	if err := cfg.Validate(accessToken); err != nil {
		return nil, err
	}
	return &wxPadClient{
		baseURL:     strings.TrimRight(strings.TrimSpace(cfg.URL), "/"),
		accessToken: strings.TrimSpace(accessToken),
		http:        &http.Client{Timeout: wxHTTPTimeout},
	}, nil
}

func (c *wxPadClient) doJSON(ctx context.Context, method, path string, body any) (*wxPadResponse, int, error) {
	var bodyReader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, 0, fmt.Errorf("构造请求失败: %w", err)
		}
		bodyReader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("构造请求失败: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}
	if c.accessToken != "" {
		req.Header.Set("X-Access-Token", c.accessToken)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", wxErrConnection, err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, wxMaxResponseBytes))
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("读取 WeChatPadPro 响应失败: %w", err)
	}

	var parsed wxPadResponse
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &parsed); err != nil {
			if resp.StatusCode >= 400 {
				return nil, resp.StatusCode, fmt.Errorf("WeChatPadPro 返回 HTTP %d", resp.StatusCode)
			}
			return nil, resp.StatusCode, fmt.Errorf("解析 WeChatPadPro 响应失败: %w", err)
		}
	}
	return &parsed, resp.StatusCode, nil
}

func wxPadErrorMessage(resp *wxPadResponse, statusCode int, fallback string) string {
	if resp != nil {
		if msg := strings.TrimSpace(resp.Message); msg != "" {
			return msg
		}
		if codeVal := strings.TrimSpace(resp.CodeValue); codeVal != "" {
			return fmt.Sprintf("%s (%s)", fallback, codeVal)
		}
	}
	if statusCode >= 400 {
		return fmt.Sprintf("%s (HTTP %d)", fallback, statusCode)
	}
	return fallback
}

func (c *wxPadClient) getLoginStatus(ctx context.Context) (*GroupMonitorWeChatVerifyResult, error) {
	resp, statusCode, err := c.doJSON(ctx, http.MethodGet, "/api/Login/GetLoginStatus", nil)
	if err != nil {
		return nil, err
	}
	var data wxPadLoginStatusData
	if len(resp.Data) > 0 {
		_ = json.Unmarshal(resp.Data, &data)
	}
	if !resp.Success || !data.Online {
		reason := strings.TrimSpace(data.LoginErrMsg)
		if reason == "" {
			reason = wxPadErrorMessage(resp, statusCode, wxErrNotOnline)
		}
		return nil, fmt.Errorf("WeChatPadPro 账号未在线：%s", reason)
	}
	return &GroupMonitorWeChatVerifyResult{
		Online:     true,
		WxID:       strings.TrimSpace(data.WxID),
		NickName:   strings.TrimSpace(data.NickName),
		LoginState: strings.TrimSpace(data.LoginState),
	}, nil
}

// wxIsDirectRecipient reports whether recipient is already a direct WeChat target ID
// accepted by /api/Msg/SendTxt without contact-list name resolution.
func wxIsDirectRecipient(recipient string) bool {
	r := strings.TrimSpace(recipient)
	if r == "" {
		return false
	}
	if r == "filehelper" {
		return true
	}
	return strings.HasSuffix(r, "@chatroom") ||
		strings.HasSuffix(r, "@im.chatroom") ||
		strings.HasSuffix(r, "@openim") ||
		strings.HasPrefix(r, "wxid_") ||
		strings.HasPrefix(r, "gh_")
}

func (c *wxPadClient) listContactUsernames(ctx context.Context) ([]string, error) {
	var (
		all     []string
		wxSeq   int32
		roomSeq int32
	)
	for page := 0; page < wxContactMaxPages; page++ {
		resp, statusCode, err := c.doJSON(ctx, http.MethodPost, "/api/Friend/GetContractList", map[string]int32{
			"currentWxcontactSeq":       wxSeq,
			"currentChatRoomContactSeq": roomSeq,
		})
		if err != nil {
			return nil, err
		}
		if !resp.Success {
			return nil, errors.New(wxPadErrorMessage(resp, statusCode, "获取微信通讯录失败"))
		}
		var data wxPadInitContactData
		if len(resp.Data) > 0 {
			if err := json.Unmarshal(resp.Data, &data); err != nil {
				return nil, fmt.Errorf("解析微信通讯录失败: %w", err)
			}
		}
		all = append(all, data.ContactUsernameList...)
		if data.CountinueFlag == 0 {
			break
		}
		if data.CurrentWxcontactSeq == wxSeq && data.CurrentChatRoomContactSeq == roomSeq {
			break
		}
		wxSeq = data.CurrentWxcontactSeq
		roomSeq = data.CurrentChatRoomContactSeq
	}
	seen := make(map[string]struct{}, len(all))
	unique := make([]string, 0, len(all))
	for _, raw := range all {
		id := strings.TrimSpace(raw)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	return unique, nil
}

func (c *wxPadClient) resolveRecipientByName(ctx context.Context, name string) (string, error) {
	target := strings.TrimSpace(name)
	usernames, err := c.listContactUsernames(ctx)
	if err != nil {
		return "", err
	}
	for _, id := range usernames {
		if id == target {
			return id, nil
		}
	}

	// Prioritize chatrooms first because monitoring reports usually target a group chat.
	var rooms, contacts []string
	for _, id := range usernames {
		if strings.HasSuffix(id, "@chatroom") || strings.HasSuffix(id, "@im.chatroom") {
			rooms = append(rooms, id)
		} else {
			contacts = append(contacts, id)
		}
	}
	sort.Strings(rooms)
	sort.Strings(contacts)
	ordered := append(rooms, contacts...)

	var matched []string
	matchedSet := map[string]struct{}{}
	for i := 0; i < len(ordered); i += wxContactBatchSize {
		end := i + wxContactBatchSize
		if end > len(ordered) {
			end = len(ordered)
		}
		batch := ordered[i:end]
		resp, statusCode, err := c.doJSON(ctx, http.MethodPost, "/api/Friend/GetContractDetail", map[string]string{
			"userName": strings.Join(batch, ","),
		})
		if err != nil {
			return "", err
		}
		if !resp.Success {
			return "", errors.New(wxPadErrorMessage(resp, statusCode, "查询微信联系人详情失败"))
		}
		var detail wxPadContactDetailData
		if len(resp.Data) > 0 {
			if err := json.Unmarshal(resp.Data, &detail); err != nil {
				return "", fmt.Errorf("解析微信联系人详情失败: %w", err)
			}
		}
		for _, item := range detail.ContactList {
			uid := ""
			if item.UserName != nil {
				uid = strings.TrimSpace(item.UserName.Value)
			}
			if uid == "" {
				continue
			}
			remark := ""
			if item.Remark != nil {
				remark = strings.TrimSpace(item.Remark.Value)
			}
			nick := ""
			if item.NickName != nil {
				nick = strings.TrimSpace(item.NickName.Value)
			}
			if uid == target || remark == target || nick == target {
				if _, ok := matchedSet[uid]; !ok {
					matchedSet[uid] = struct{}{}
					matched = append(matched, uid)
				}
			}
		}
	}

	switch len(matched) {
	case 0:
		return "", fmt.Errorf("未找到名称为「%s」的微信联系人或群聊，可直接填写 wxid 或 xxx@chatroom", target)
	case 1:
		return matched[0], nil
	default:
		return "", fmt.Errorf("找到多个名为「%s」的微信对象（%s），请直接填写具体的 wxid 或群聊 ID", target, strings.Join(matched, "、"))
	}
}

func (c *wxPadClient) sendText(ctx context.Context, toWxid, text string) error {
	resp, statusCode, err := c.doJSON(ctx, http.MethodPost, "/api/Msg/SendTxt", map[string]any{
		"ToWxid":  toWxid,
		"Content": text,
		"Type":    1,
		"At":      "",
	})
	if err != nil {
		return err
	}
	if !resp.Success || (resp.Code != 0 && resp.Code != 200) {
		return fmt.Errorf("微信推送失败：%s", wxPadErrorMessage(resp, statusCode, "消息发送失败"))
	}
	return nil
}

func wxVerify(ctx context.Context, cfg GroupMonitorWeChatSettings, accessToken string) (*GroupMonitorWeChatVerifyResult, error) {
	client, err := newWXPadClient(cfg, accessToken)
	if err != nil {
		return nil, err
	}
	return client.getLoginStatus(ctx)
}

func validateWeChatPadConnection(rawURL, plainToken string) (string, error) {
	for _, r := range plainToken {
		if unicode.IsControl(r) {
			return "", errors.New("Access Token 不能包含控制字符")
		}
	}
	trimmed := strings.TrimRight(strings.TrimSpace(rawURL), "/")
	u, err := url.Parse(trimmed)
	if err != nil {
		return "", errors.New("WeChatPadPro 地址无效")
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return "", errors.New("请填写有效的 WeChatPadPro HTTP/HTTPS 根地址（如 http://127.0.0.1:18062）")
	}
	return trimmed, nil
}

func wxSendToWxID(ctx context.Context, rawURL, accessToken, recipient, text string) error {
	target := strings.TrimSpace(recipient)
	if target == "" {
		return errors.New("请先填写微信接收人")
	}
	if strings.TrimSpace(text) == "" {
		return errors.New("推送内容不能为空")
	}
	baseURL, err := validateWeChatPadConnection(rawURL, accessToken)
	if err != nil {
		return err
	}
	client := &wxPadClient{
		baseURL:     baseURL,
		accessToken: strings.TrimSpace(accessToken),
		http:        &http.Client{Timeout: wxHTTPTimeout},
	}
	toWxid := target
	if !wxIsDirectRecipient(target) {
		resolved, err := client.resolveRecipientByName(ctx, target)
		if err != nil {
			return err
		}
		toWxid = resolved
	}
	return client.sendText(ctx, toWxid, text)
}

func wxSend(ctx context.Context, cfg GroupMonitorWeChatSettings, accessToken, text string) error {
	recipient := strings.TrimSpace(cfg.Recipient)
	if recipient == "" {
		return errors.New("请先填写微信接收人")
	}
	if strings.TrimSpace(text) == "" {
		return errors.New("推送内容不能为空")
	}
	client, err := newWXPadClient(cfg, accessToken)
	if err != nil {
		return err
	}
	toWxid := recipient
	if !wxIsDirectRecipient(recipient) {
		resolved, err := client.resolveRecipientByName(ctx, recipient)
		if err != nil {
			return err
		}
		toWxid = resolved
	}
	return client.sendText(ctx, toWxid, text)
}
