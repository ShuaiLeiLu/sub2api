package service

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

const (
	wxErrConnection = "微信容器连接失败，请核对地址、证书及登录信息"
	wxErrSession    = "未找到唯一的微信主窗口，请检查登录状态"
	wxErrClip       = "微信剪贴板内容未确认"
	wxErrUncertain  = "发送结果未确认，请在微信中核实，系统不会自动重发"
)

type wxNode struct {
	Role     string             `json:"role"`
	Name     string             `json:"name"`
	Text     string             `json:"text"`
	Children []wxNode           `json:"children"`
	States   map[string]bool    `json:"states"`
	Bounds   map[string]float64 `json:"bounds"`
}

type wxTree struct {
	Rect map[string]float64 `json:"rect"`
	Tree wxNode             `json:"tree"`
}

type wxDesktop struct {
	Focus   int64 `json:"focus"`
	Windows []struct {
		ID    int64   `json:"id"`
		AppID string  `json:"app_id"`
		Title string  `json:"title"`
		Scale float64 `json:"scale"`
	} `json:"windows"`
}

type wxClient struct {
	cfg      GroupMonitorWeChatSettings
	password string
	http     *http.Client
	tlsCfg   *tls.Config
}

func newWXClient(cfg GroupMonitorWeChatSettings, plainPassword string) (*wxClient, error) {
	if err := cfg.Validate(plainPassword); err != nil {
		return nil, err
	}
	tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12}
	pemData := strings.TrimSpace(cfg.CAPEM)
	if pemData == "" {
		for _, p := range []string{os.Getenv("SELKIES_CA_PEM_PATH"), "/app/private/selkies-ca.pem", "private/selkies-ca.pem"} {
			if p == "" {
				continue
			}
			if raw, err := os.ReadFile(p); err == nil && len(bytes.TrimSpace(raw)) > 0 {
				pemData = string(raw)
				break
			}
		}
	}
	if pemData != "" {
		pool, err := x509.SystemCertPool()
		if err != nil || pool == nil {
			pool = x509.NewCertPool()
		}
		if !pool.AppendCertsFromPEM([]byte(pemData)) {
			return nil, errors.New(wxErrConnection)
		}
		tlsCfg.RootCAs = pool
	}
	tr := &http.Transport{
		TLSClientConfig: tlsCfg,
		Proxy:           nil,
	}
	return &wxClient{
		cfg:      cfg,
		password: plainPassword,
		http: &http.Client{
			Timeout:   6 * time.Second,
			Transport: tr,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		tlsCfg: tlsCfg,
	}, nil
}

func (w *wxClient) call(ctx context.Context, path string, payload any) ([]byte, error) {
	endpoint := strings.TrimRight(w.cfg.URL, "/") + "/api/pelorus/" + path
	var body io.Reader
	method := http.MethodGet
	if payload != nil {
		method = http.MethodPost
		raw, err := json.Marshal(payload)
		if err != nil {
			return nil, errors.New(wxErrConnection)
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, errors.New(wxErrConnection)
	}
	req.SetBasicAuth(w.cfg.Username, w.password)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := w.http.Do(req)
	if err != nil {
		return nil, errors.New(wxErrConnection)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, errors.New(wxErrConnection)
	}
	out, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, errors.New(wxErrConnection)
	}
	return out, nil
}

func (w *wxClient) desktop(ctx context.Context) (*wxDesktop, error) {
	raw, err := w.call(ctx, "desktop", nil)
	if err != nil {
		return nil, err
	}
	var d wxDesktop
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, errors.New(wxErrConnection)
	}
	return &d, nil
}

func (w *wxClient) tree(ctx context.Context, id int64) (*wxTree, error) {
	raw, err := w.call(ctx, fmt.Sprintf("window/%d/tree", id), nil)
	if err != nil {
		return nil, err
	}
	var t wxTree
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil, errors.New(wxErrConnection)
	}
	return &t, nil
}

func (w *wxClient) tool(ctx context.Context, name string, args map[string]any) (string, error) {
	raw, err := w.call(ctx, "tool", map[string]any{"name": name, "arguments": args})
	if err != nil {
		return "", err
	}
	var resp struct {
		Failed *bool  `json:"failed"`
		Text   string `json:"text"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil || resp.Failed == nil || *resp.Failed {
		return "", errors.New("微信桌面操作失败")
	}
	return resp.Text, nil
}

func (w *wxClient) clipboard(ctx context.Context, text string) error {
	wsURL := strings.Replace(strings.TrimRight(w.cfg.URL, "/"), "https:", "wss:", 1) + "/api/websockets"
	auth := base64.StdEncoding.EncodeToString([]byte(w.cfg.Username + ":" + w.password))
	dialer := websocket.Dialer{
		TLSClientConfig:  w.tlsCfg,
		HandshakeTimeout: 6 * time.Second,
		Proxy:            nil,
	}
	headers := http.Header{"Authorization": []string{"Basic " + auth}}
	conn, _, err := dialer.DialContext(ctx, wsURL, headers)
	if err != nil {
		return errors.New(wxErrClip)
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetReadDeadline(time.Now().Add(8 * time.Second))
	_ = conn.SetWriteDeadline(time.Now().Add(8 * time.Second))

	encoded := base64.StdEncoding.EncodeToString([]byte(text))
	for _, frame := range []string{"cw," + encoded, "cr"} {
		if err := conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
			return errors.New(wxErrClip)
		}
	}
	tagged := false
	var parts []byte
	streaming := false
	startMarker := fmt.Sprintf("clipboard_start,text/plain,%d", len(text))
	for {
		mt, raw, err := conn.ReadMessage()
		if err != nil {
			return errors.New(wxErrClip)
		}
		if mt != websocket.TextMessage {
			continue
		}
		msg := string(raw)
		if msg == "clipboard_reply,cr" {
			tagged = true
			continue
		}
		if !tagged {
			continue
		}
		if v, ok := strings.CutPrefix(msg, "clipboard,"); ok {
			if v == encoded {
				return nil
			}
			return errors.New(wxErrClip)
		}
		if msg == startMarker {
			streaming = true
			parts = nil
			continue
		}
		if streaming {
			if chunk, ok := strings.CutPrefix(msg, "clipboard_data,"); ok {
				decoded, err := base64.StdEncoding.DecodeString(chunk)
				if err != nil {
					return errors.New(wxErrClip)
				}
				parts = append(parts, decoded...)
				if !strings.HasPrefix(text, string(parts)) {
					return errors.New(wxErrClip)
				}
			} else if msg == "clipboard_finish" && string(parts) == text {
				return nil
			}
		}
	}
}

func wxWalk(n *wxNode, out *[]*wxNode) {
	*out = append(*out, n)
	for i := range n.Children {
		wxWalk(&n.Children[i], out)
	}
}

func wxNodes(t *wxTree) []*wxNode {
	var out []*wxNode
	wxWalk(&t.Tree, &out)
	return out
}

func wxUnique(items []*wxNode) *wxNode {
	if len(items) == 1 {
		return items[0]
	}
	return nil
}

func wxRowMatches(row *wxNode, name string) bool {
	first, _, _ := strings.Cut(row.Name, "\n")
	return first == name
}

func wxEditorMatches(node *wxNode, name string) bool {
	if node.Name == name {
		return true
	}
	// Newer Linux WeChat appends a voice-input hint to an empty focused editor's accessible name.
	rest, ok := strings.CutPrefix(node.Name, name)
	return ok && rest == "按住鼠标 语音输入文字"
}

func wxPoint(t *wxTree, node *wxNode, scale float64) ([]int64, bool) {
	root := t.Tree.Bounds
	r := t.Rect
	b := node.Bounds
	axis := func(pos, size string) (int64, bool) {
		start, ok1 := root[pos]
		rootSize, ok2 := root[size]
		bx, ok3 := b[pos]
		bs, ok4 := b[size]
		rx, ok5 := r[pos]
		rs, ok6 := r[size]
		if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || !ok6 {
			return 0, false
		}
		left := math.Max(bx, start)
		right := math.Min(bx+bs, start+rootSize)
		p := math.Floor(((left+right)*0.5 - start) * scale)
		if left < right && p >= 0 && p < rs {
			return int64(rx + p), true
		}
		return 0, false
	}
	x, okX := axis("x", "w")
	y, okY := axis("y", "h")
	if !okX || !okY {
		return nil, false
	}
	return []int64{x, y}, true
}

func wxConversationPoint(t *wxTree, name string, scale float64) ([]int64, error) {
	var matches []*wxNode
	for _, n := range wxNodes(t) {
		if n.Role == "list" && n.Name == "会话" && n.States["showing"] {
			for i := range n.Children {
				row := &n.Children[i]
				if row.Role == "list item" && wxRowMatches(row, name) {
					matches = append(matches, row)
				}
			}
		}
	}
	if len(matches) == 0 {
		return nil, nil
	}
	if len(matches) > 1 {
		return nil, errors.New("存在同名会话，已取消发送")
	}
	if !matches[0].States["showing"] {
		return nil, nil
	}
	pt, _ := wxPoint(t, matches[0], scale)
	return pt, nil
}

type wxChat struct {
	editor *wxNode
	send   *wxNode
	count  int
}

func wxFindChat(t *wxTree, name, text string) *wxChat {
	all := wxNodes(t)
	visible := func(role, title string) *wxNode {
		var hit []*wxNode
		for _, n := range all {
			if n.Role == role && n.Name == title && n.States["showing"] {
				hit = append(hit, n)
			}
		}
		return wxUnique(hit)
	}
	var editors []*wxNode
	for _, n := range all {
		if n.Role == "text" && n.States["showing"] && wxEditorMatches(n, name) {
			editors = append(editors, n)
		}
	}
	editor := wxUnique(editors)
	if editor == nil || !editor.States["editable"] || !editor.States["enabled"] {
		return nil
	}
	selected := false
	if list := visible("list", "会话"); list != nil {
		matches := 0
		for i := range list.Children {
			r := &list.Children[i]
			if r.Role != "list item" {
				continue
			}
			hit := wxRowMatches(r, name)
			if hit {
				matches++
			}
			if r.States["selected"] {
				if !hit {
					return nil
				}
				selected = true
			}
		}
		if matches > 1 {
			return nil
		}
	}
	if !selected && visible("label", name) == nil {
		return nil
	}
	send := visible("button", "发送")
	msgs := visible("list", "消息")
	if send == nil || msgs == nil {
		return nil
	}
	count := 0
	for i := range msgs.Children {
		n := &msgs.Children[i]
		if n.Role == "list item" && n.Name == text {
			count++
		}
	}
	return &wxChat{editor: editor, send: send, count: count}
}

func wxMainWindow(d *wxDesktop) (int64, float64, error) {
	var hitIdx = -1
	for i, w := range d.Windows {
		if w.AppID == "wechat" && w.Title == "微信" {
			if hitIdx >= 0 {
				return 0, 0, errors.New(wxErrSession)
			}
			hitIdx = i
		}
	}
	if hitIdx < 0 {
		return 0, 0, errors.New(wxErrSession)
	}
	return d.Windows[hitIdx].ID, d.Windows[hitIdx].Scale, nil
}

func (w *wxClient) front(ctx context.Context, id int64) error {
	d, err := w.desktop(ctx)
	if err != nil {
		return err
	}
	if d.Focus != id {
		return errors.New("微信窗口失去焦点")
	}
	return nil
}

func (w *wxClient) search(ctx context.Context, id int64, name string) error {
	previous, err := w.desktop(ctx)
	if err != nil {
		return err
	}
	if _, err := w.tool(ctx, "key", map[string]any{"keys": "ctrl+f"}); err != nil {
		return err
	}
	findSearch := func(t *wxTree) (string, bool) {
		var hits []*wxNode
		for _, n := range wxNodes(t) {
			if n.Role == "text" && n.Name == "搜索" && n.States["editable"] && n.States["focused"] {
				hits = append(hits, n)
			}
		}
		u := wxUnique(hits)
		if u == nil {
			return "", false
		}
		return u.Text, true
	}
	for range 15 {
		time.Sleep(150 * time.Millisecond)
		t, err := w.tree(ctx, id)
		if err != nil {
			return err
		}
		if v, ok := findSearch(t); ok && v == "" {
			break
		}
	}
	if err := w.clipboard(ctx, name); err != nil {
		return err
	}
	if err := w.front(ctx, id); err != nil {
		return err
	}
	t, err := w.tree(ctx, id)
	if err != nil {
		return err
	}
	if v, ok := findSearch(t); !ok || v != "" {
		return errors.New("微信搜索框不可用")
	}
	if _, err := w.tool(ctx, "key", map[string]any{"keys": "ctrl+v"}); err != nil {
		return err
	}
	quotedName, _ := json.Marshal(name)
	expected := "list item " + string(quotedName)
	for range 20 {
		time.Sleep(250 * time.Millisecond)
		nowDesk, err := w.desktop(ctx)
		if err != nil {
			return err
		}
		var popups []int64
		for _, win := range nowDesk.Windows {
			if win.AppID != "wechat" {
				continue
			}
			existed := false
			for _, p := range previous.Windows {
				if p.ID == win.ID {
					existed = true
					break
				}
			}
			if !existed {
				popups = append(popups, win.ID)
			}
		}
		if len(popups) != 1 {
			continue
		}
		view, err := w.tool(ctx, "look", map[string]any{"window": popups[0]})
		if err != nil {
			return err
		}
		var refs []string
		for _, line := range strings.Split(view, "\n") {
			rest, ok := strings.CutPrefix(strings.TrimSpace(line), "[")
			if !ok {
				continue
			}
			ref, label, ok := strings.Cut(rest, "] ")
			if !ok {
				continue
			}
			label = strings.TrimSuffix(label, " [focused]")
			label = strings.TrimSuffix(label, " [selected]")
			label = strings.TrimSuffix(label, " [focused]")
			if label == expected && strings.HasPrefix(ref, "e") {
				refs = append(refs, ref)
			}
		}
		if len(refs) == 0 {
			continue
		}
		if len(refs) > 1 {
			return errors.New("存在同名会话，已取消发送")
		}
		curTree, err := w.tree(ctx, id)
		if err != nil {
			return err
		}
		if v, ok := findSearch(curTree); !ok || v != name {
			return errors.New("搜索内容已改变")
		}
		_, err = w.tool(ctx, "click", map[string]any{"ref": refs[0]})
		return err
	}
	if w.front(ctx, id) == nil {
		if curTree, err := w.tree(ctx, id); err == nil {
			if v, ok := findSearch(curTree); ok && v == name {
				_, _ = w.tool(ctx, "key", map[string]any{"keys": "Escape"})
			}
		}
	}
	return errors.New("最近会话和搜索中均未找到匹配项，请检查接收人全名")
}

func (w *wxClient) deliver(ctx context.Context, text string) error {
	name := w.cfg.Recipient
	if name == "" {
		return errors.New("请先保存微信收件人")
	}
	desk, err := w.desktop(ctx)
	if err != nil {
		return err
	}
	id, scale, err := wxMainWindow(desk)
	if err != nil {
		return err
	}
	if desk.Focus != id {
		if _, err := w.tool(ctx, "look", map[string]any{"window": id}); err != nil {
			return err
		}
	}
	if err := w.front(ctx, id); err != nil {
		return err
	}
	tree, err := w.tree(ctx, id)
	if err != nil {
		return err
	}
	at, err := wxConversationPoint(tree, name, scale)
	if err != nil {
		return err
	}
	if wxFindChat(tree, name, text) == nil {
		if at != nil {
			if err := w.front(ctx, id); err != nil {
				return err
			}
			if _, err := w.tool(ctx, "click", map[string]any{"at": at}); err != nil {
				return err
			}
		} else {
			if err := w.search(ctx, id, name); err != nil {
				return err
			}
		}
	}
	pasted := false
	for range 42 {
		time.Sleep(180 * time.Millisecond)
		t, err := w.tree(ctx, id)
		if err != nil {
			return err
		}
		c := wxFindChat(t, name, text)
		if c == nil {
			continue
		}
		if err := w.front(ctx, id); err != nil {
			return err
		}
		if !pasted {
			if c.editor.Text != "" || c.send.States["enabled"] {
				return errors.New("微信已有草稿，已取消发送")
			}
			if !c.editor.States["focused"] {
				pos, ok := wxPoint(t, c.editor, scale)
				if !ok {
					return errors.New("无法定位输入框")
				}
				if _, err := w.tool(ctx, "click", map[string]any{"at": pos}); err != nil {
					return err
				}
				continue
			}
			if err := w.clipboard(ctx, text); err != nil {
				return err
			}
			again, err := w.tree(ctx, id)
			if err != nil {
				return err
			}
			c = wxFindChat(again, name, text)
			if c == nil {
				return errors.New("微信会话已切换")
			}
			if !c.editor.States["focused"] || c.send.States["enabled"] || c.editor.Text != "" {
				return errors.New("微信输入框已改变")
			}
			if err := w.front(ctx, id); err != nil {
				return err
			}
			if _, err := w.tool(ctx, "key", map[string]any{"keys": "ctrl+v"}); err != nil {
				return err
			}
			pasted = true
		} else if c.editor.Text == text && c.editor.States["focused"] && c.send.States["enabled"] {
			if pos, ok := wxPoint(t, c.send, scale); ok {
				_, err = w.tool(ctx, "click", map[string]any{"at": pos})
			} else {
				_, err = w.tool(ctx, "key", map[string]any{"keys": "Return"})
			}
			if err != nil {
				return errors.New(wxErrUncertain)
			}
			for range 30 {
				time.Sleep(220 * time.Millisecond)
				after, err := w.tree(ctx, id)
				if err != nil {
					return errors.New(wxErrUncertain)
				}
				if a := wxFindChat(after, name, text); a != nil &&
					a.count > c.count &&
					!a.send.States["enabled"] &&
					a.editor.Text == "" {
					return nil
				}
			}
			return errors.New(wxErrUncertain)
		}
	}
	return errors.New("无法核实微信会话或草稿，已停止")
}

func wxVerify(ctx context.Context, cfg GroupMonitorWeChatSettings, plainPassword string) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	client, err := newWXClient(cfg, plainPassword)
	if err != nil {
		return err
	}
	desk, err := client.desktop(ctx)
	if err != nil {
		return err
	}
	id, _, err := wxMainWindow(desk)
	if err != nil {
		return err
	}
	tree, err := client.tree(ctx, id)
	if err != nil {
		return err
	}
	for _, n := range wxNodes(tree) {
		if n.Role == "list" && n.Name == "会话" {
			return nil
		}
	}
	return errors.New("微信会话列表不可用，请检查是否登录")
}

func wxSend(ctx context.Context, cfg GroupMonitorWeChatSettings, plainPassword, text string) error {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	client, err := newWXClient(cfg, plainPassword)
	if err != nil {
		return err
	}
	if err := client.deliver(ctx, text); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return errors.New(wxErrUncertain)
		}
		return err
	}
	return nil
}
