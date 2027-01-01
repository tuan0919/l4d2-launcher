// Package cloudfly là client tối thiểu cho CloudFly API v2 (docs.cloudfly.vn).
package cloudfly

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
	"strconv"
	"strings"
	"time"
)

const DefaultBase = "https://api.cloudfly.vn/backend/vi/api"

type Client struct {
	Base  string
	Token string
	HTTP  *http.Client
	// RetryDelay là thời gian chờ cơ sở giữa các lần thử lại GET.
	RetryDelay time.Duration
}

func New(base, token string) *Client {
	if base == "" {
		base = DefaultBase
	}
	return &Client{Base: base, Token: token, HTTP: &http.Client{Timeout: 45 * time.Second}, RetryDelay: 2 * time.Second}
}

// Error là lỗi API trả về, Message đã sẵn sàng hiển thị cho người dùng.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return e.Message }

// ErrTOTP: CloudFly yêu cầu mã 2FA. Lệnh CHƯA được thực hiện.
var ErrTOTP = errors.New("CloudFly yêu cầu mã xác thực 2 lớp (2FA)")

func IsNotFound(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.Status == http.StatusNotFound
}

func (c *Client) do(ctx context.Context, method, path string, in, out any) error {
	var body []byte
	if in != nil {
		var err error
		if body, err = json.Marshal(in); err != nil {
			return err
		}
	}
	// Chỉ GET được tự thử lại: gửi lại POST có thể tạo (và tính tiền) hai máy.
	attempts := 1
	if method == http.MethodGet {
		attempts = 4
	}
	var lastErr error
	for i := 0; i < attempts; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(c.RetryDelay * time.Duration(1<<(i-1))):
			}
		}
		req, err := http.NewRequestWithContext(ctx, method, c.Base+path, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Token "+c.Token)
		req.Header.Set("Accept", "application/json")
		if in != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := c.HTTP.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("không kết nối được CloudFly, kiểm tra mạng Internet: %w", err)
			continue
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			lastErr = &Error{resp.StatusCode, friendly(resp.StatusCode, data)}
			continue
		}
		if resp.StatusCode >= 400 {
			return &Error{resp.StatusCode, friendly(resp.StatusCode, data)}
		}
		var sfa struct {
			Required bool `json:"sfa_required"`
		}
		if json.Unmarshal(data, &sfa) == nil && sfa.Required {
			return ErrTOTP
		}
		if out != nil && len(bytes.TrimSpace(data)) > 0 {
			if err := json.Unmarshal(data, out); err != nil {
				return fmt.Errorf("CloudFly trả dữ liệu lạ: %w", err)
			}
		}
		return nil
	}
	return lastErr
}

func friendly(status int, body []byte) string {
	if status == http.StatusUnauthorized {
		return "API key không đúng, đã bị xoá, hoặc máy bạn không nằm trong danh sách IP được phép."
	}
	if m := errorText(body); m != "" {
		return "CloudFly: " + m
	}
	if status == http.StatusTooManyRequests {
		return "CloudFly đang giới hạn tần suất, thử lại sau ít phút."
	}
	return fmt.Sprintf("CloudFly trả lỗi HTTP %d", status)
}

func errorText(body []byte) string {
	var m map[string]any
	if json.Unmarshal(body, &m) != nil {
		return ""
	}
	for _, k := range []string{"detail", "details", "messages", "errors"} {
		if s := flatten(m[k]); s != "" {
			return s
		}
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		if s := flatten(m[k]); s != "" {
			parts = append(parts, k+": "+s)
		}
	}
	return strings.Join(parts, "; ")
}

func flatten(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case []any:
		var p []string
		for _, x := range t {
			if s := flatten(x); s != "" {
				p = append(p, s)
			}
		}
		return strings.Join(p, ", ")
	case map[string]any:
		var p []string
		for k, x := range t {
			if s := flatten(x); s != "" {
				p = append(p, k+": "+s)
			}
		}
		sort.Strings(p)
		return strings.Join(p, "; ")
	}
	return ""
}

// ---- Tài khoản ----

func (c *Client) CheckToken(ctx context.Context) error {
	return c.do(ctx, http.MethodGet, "/v2/instances/permissions", nil, nil)
}

type Wallet struct {
	Main     float64
	Bonus    float64
	Currency string
}

// flexFloat nhận cả số lẫn chuỗi số ("170000.00").
type flexFloat float64

func (f *flexFloat) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "" || s == "null" {
		return nil
	}
	v, err := strconv.ParseFloat(s, 64)
	*f = flexFloat(v)
	return err
}

// Wallet đọc số dư. Endpoint /clients/{id} là endpoint Portal đang dùng, KHÔNG nằm
// trong tài liệu API công khai, nên nơi gọi phải coi lỗi ở đây là không nghiêm trọng.
func (c *Client) Wallet(ctx context.Context, clientID string) (*Wallet, error) {
	var r struct {
		Wallet *struct {
			Main     *flexFloat `json:"main_balance"`
			Bonus    flexFloat  `json:"remain_bonus"`
			Currency string     `json:"currency"`
		} `json:"wallet"`
	}
	if err := c.do(ctx, http.MethodGet, "/clients/"+url.PathEscape(clientID), nil, &r); err != nil {
		return nil, err
	}
	if r.Wallet == nil || r.Wallet.Main == nil {
		return nil, errors.New("CloudFly không trả thông tin số dư")
	}
	return &Wallet{Main: float64(*r.Wallet.Main), Bonus: float64(r.Wallet.Bonus), Currency: r.Wallet.Currency}, nil
}

// ---- Tuỳ chọn tạo máy ----

type Region struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Available   bool   `json:"available"`
}

type FlavorGroup struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Image struct {
	Name    string          `json:"name"`
	Group   json.RawMessage `json:"group"`
	MinDisk int             `json:"min_disk"`
	MinRAM  int             `json:"min_ram"`
}

type Options struct {
	Regions   []Region      `json:"region"`
	Selected  string        `json:"selected_region"`
	Groups    []FlavorGroup `json:"flavor_groups"`
	CanCreate *bool         `json:"can_create_resource"`
	Boot      struct {
		Images []Image `json:"image"`
	} `json:"bootSources"`
	Client struct {
		ID json.Number `json:"id"`
	} `json:"client"`
}

func (c *Client) Options(ctx context.Context, group int, region string) (*Options, error) {
	q := url.Values{}
	if group > 0 {
		q.Set("flavor_group", strconv.Itoa(group))
	}
	if region != "" {
		q.Set("region", region)
	}
	p := "/v2/instances/create_options"
	if len(q) > 0 {
		p += "?" + q.Encode()
	}
	var o Options
	return &o, c.do(ctx, http.MethodGet, p, nil, &o)
}

// UbuntuImage chọn image Ubuntu theo thứ tự đã kiểm chứng với L4D2.
// Tên thật trên CloudFly có hậu tố (vd "Ubuntu-22.04_64bit") nên so theo tiền tố;
// các image cài sẵn app dạng "aaPanel_Ubuntu-24.04" vì vậy không bị chọn nhầm.
func (o *Options) UbuntuImage() (string, error) {
	for _, want := range []string{"Ubuntu-22.04", "Ubuntu-24.04"} {
		for _, im := range o.Boot.Images {
			if len(im.Group) > 0 && string(im.Group) != "null" && strings.HasPrefix(im.Name, want) {
				return im.Name, nil
			}
		}
	}
	return "", errors.New("khu vực này không có Ubuntu 22.04 hoặc 24.04")
}

type Spec struct {
	Region      string `json:"region"`
	ImageName   string `json:"image_name"`
	FlavorGroup int    `json:"flavor_group"`
	VCPUs       int    `json:"vcpus"`
	RAM         int    `json:"ram"`
	Disk        int    `json:"disk"`
	AutoBackup  bool   `json:"auto_backup"`
}

func (c *Client) Price(ctx context.Context, s Spec) (float64, error) {
	var r struct {
		PerHour flexFloat `json:"price_per_hour"`
	}
	if err := c.do(ctx, http.MethodPost, "/v2/instances/get_price", s, &r); err != nil {
		return 0, err
	}
	if r.PerHour <= 0 {
		return 0, errors.New("CloudFly không trả giá hợp lệ")
	}
	return float64(r.PerHour), nil
}

// ---- SSH key ----

func (c *Client) AddSSHKey(ctx context.Context, name, publicKey string) (int, error) {
	var r struct {
		ID int `json:"id"`
	}
	err := c.do(ctx, http.MethodPost, "/ssh-keys", map[string]string{"name": name, "public_key": publicKey}, &r)
	if err == nil && r.ID == 0 {
		err = errors.New("CloudFly không trả ID của SSH key")
	}
	return r.ID, err
}

func (c *Client) DeleteSSHKey(ctx context.Context, id int) error {
	return c.do(ctx, http.MethodDelete, "/ssh-keys/"+strconv.Itoa(id), nil, nil)
}

// ---- Máy chủ ----

type RegionRef struct {
	ID   string `json:"id"`
	Name string `json:"description"`
}

type Instance struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Status    string   `json:"status"`
	TaskState *string  `json:"task_state"`
	IP        string   `json:"accessIPv4"`
	Region    string   `json:"region"`
	Created   string   `json:"created"`
	Locked    bool     `json:"locked"`
	Actions   []string `json:"allowed_actions"`
	// Chỉ có khi hỏi từng máy (Get).
	RegionObj RegionRef `json:"region_obj"`
	Flavor    struct {
		VCPUs int `json:"vcpus"`
		RAM   int `json:"memory_gb"`
		Disk  int `json:"root_gb"`
		Group struct {
			ID int `json:"id"`
		} `json:"flavor_group"`
	} `json:"flavor"`
}

func (i *Instance) Busy() bool { return i.TaskState != nil && *i.TaskState != "" }

// Create tạo máy theo giờ. API không trả ID; dùng FindByName để lấy.
func (c *Client) Create(ctx context.Context, s Spec, name string, keyID int) error {
	return c.do(ctx, http.MethodPost, "/v2/instances", struct {
		Spec
		Names []string `json:"instance_name"`
		Keys  []int    `json:"ssh_key_ids"`
		IPv6  bool     `json:"enable_ipv6"`
	}{s, []string{name}, []int{keyID}, false}, nil)
}

func (c *Client) List(ctx context.Context) ([]Instance, error) {
	var r struct {
		Results []Instance `json:"results"`
	}
	return r.Results, c.do(ctx, http.MethodGet, "/v2/instances?page_size=200&ordering=-created", nil, &r)
}

// FindByName trả nil nếu không có máy nào trùng tên chính xác.
func (c *Client) FindByName(ctx context.Context, name string) (*Instance, error) {
	var r struct {
		Results []Instance `json:"results"`
	}
	q := url.Values{"search": {name}, "ordering": {"-created"}, "page_size": {"50"}}
	if err := c.do(ctx, http.MethodGet, "/v2/instances?"+q.Encode(), nil, &r); err != nil {
		return nil, err
	}
	for i := range r.Results {
		if r.Results[i].Name == name {
			return &r.Results[i], nil
		}
	}
	return nil, nil
}

func (c *Client) Get(ctx context.Context, id string) (*Instance, error) {
	var i Instance
	return &i, c.do(ctx, http.MethodGet, "/v2/instances/"+url.PathEscape(id), nil, &i)
}

// Login trả tài khoản/mật khẩu hệ điều hành do CloudFly sinh (có thể cần 2FA).
func (c *Client) Login(ctx context.Context, id string) (user, pass string, err error) {
	var r struct {
		Login struct {
			Username string `json:"username"`
			Password string `json:"password"`
		} `json:"login"`
	}
	err = c.do(ctx, http.MethodGet, "/v2/instances/"+url.PathEscape(id)+"/server_info", nil, &r)
	return r.Login.Username, r.Login.Password, err
}

// Power: action là start, stop hoặc reboot.
func (c *Client) Power(ctx context.Context, id, action, totp string) error {
	in := map[string]string{}
	if action == "reboot" {
		in["reboot_type"] = "soft"
	}
	if totp != "" {
		in["totp"] = totp
	}
	return c.do(ctx, http.MethodPost, "/v2/instances/"+url.PathEscape(id)+"/"+action, in, nil)
}

func (c *Client) Delete(ctx context.Context, id, totp string) error {
	var in any
	if totp != "" {
		in = map[string]string{"totp": totp}
	}
	return c.do(ctx, http.MethodDelete, "/v2/instances/"+url.PathEscape(id), in, nil)
}

// ---- Ổ lưu trữ (Block Storage) ----

type Volume struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Status  string    `json:"status"` // available, in-use, attaching…
	Size    int       `json:"size"`
	Type    string    `json:"type"`
	Region  RegionRef `json:"region"`
	Package struct {
		Name string `json:"display_name"`
	} `json:"package"`
	Attached *struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"attach_instance"`
	Service struct {
		Status    string `json:"status"`
		PaidUntil string `json:"paid_until"`
		AutoRenew bool   `json:"auto_renew"`
		Cycle     struct {
			Name string `json:"display_name"`
		} `json:"cycle"`
		Options []struct {
			Price flexFloat `json:"price"`
		} `json:"configurable_options"`
	} `json:"service"`
}

// Price là tiền mỗi kỳ (thường là tháng), chưa gồm VAT.
func (v *Volume) Price() (sum float64) {
	for _, o := range v.Service.Options {
		sum += float64(o.Price)
	}
	return
}

// Device là đường dẫn ổ trên máy đang gắn nó: virtio chỉ giữ 20 ký tự đầu của ID.
func (v *Volume) Device() string { return "/dev/disk/by-id/virtio-" + v.ID[:min(20, len(v.ID))] }

func (c *Client) Volumes(ctx context.Context) ([]Volume, error) {
	var r struct {
		Results []Volume `json:"results"`
	}
	return r.Results, c.do(ctx, http.MethodGet, "/volumes?page_size=50", nil, &r)
}

func (c *Client) AttachVolume(ctx context.Context, id, instanceID string) error {
	return c.do(ctx, http.MethodPost, "/volumes/"+url.PathEscape(id)+"/attach", map[string]string{"instance_id": instanceID}, nil)
}

// DetachVolume tháo ổ khỏi máy. Ổ không gắn vào đó thì coi như xong.
func (c *Client) DetachVolume(ctx context.Context, id, instanceID string) error {
	var r struct {
		Data []struct {
			ID     string `json:"id"`
			Server string `json:"server_id"`
		} `json:"data"`
	}
	p := "/volumes/" + url.PathEscape(id)
	if err := c.do(ctx, http.MethodGet, p+"/get_attachments", nil, &r); err != nil {
		return err
	}
	for _, x := range r.Data {
		if x.Server == instanceID {
			return c.do(ctx, http.MethodPost, p+"/detach", map[string]string{"attachment": x.ID}, nil)
		}
	}
	return nil
}
