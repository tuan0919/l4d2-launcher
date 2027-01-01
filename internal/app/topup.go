package app

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"l4d2-launcher/internal/cloudfly"
	"l4d2-launcher/internal/store"
)

// Nạp tiền: app chỉ lập hoá đơn nạp tiền và hiện mã chuyển khoản CloudFly trả về.
// Người dùng tự trả bằng app ngân hàng; app không giữ và không chuyển tiền.

const (
	minTopUp = 10_000
	maxTopUp = 50_000_000
)

type topUpView struct {
	ID     int                    `json:"id"`
	Amount float64                `json:"amount"`
	Before *float64               `json:"before"` // số dư lúc lập, để nhận ra tiền về; nil nếu không đọc được
	Bank   *cloudfly.BankTransfer `json:"bank"`   // nil: phải trả trên trang CloudFly
	QR     string                 `json:"qr"`     // ảnh dạng data:, rỗng nếu không tải được
}

func (a *App) topUp(r *http.Request) (any, error) {
	var in struct {
		Amount int `json:"amount"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	if in.Amount < minTopUp || in.Amount > maxTopUp {
		return nil, bad("Số tiền phải từ 10.000 đ tới 50.000.000 đ.")
	}
	a.paying.Lock() // hai lần bấm liền nhau không được lập hai hoá đơn
	defer a.paying.Unlock()
	before := a.balance(r.Context())
	api := a.api()
	v, err := api.TopUp(r.Context(), in.Amount)
	if err != nil {
		return nil, err
	}
	out := topUpView{ID: v.ID, Amount: float64(v.Total), Before: before}
	if out.Bank, err = api.Bank(r.Context(), v); err != nil {
		return out, nil // hoá đơn đã có, giao diện mời mở trang CloudFly
	}
	out.QR, _ = a.fetchQR(r.Context(), out.Bank.QR) // thiếu ảnh thì vẫn chép tay được
	return out, nil
}

// topUpStatus cho biết hoá đơn đã trả chưa và số dư hiện tại.
func (a *App) topUpStatus(r *http.Request) (any, error) {
	id, err := invoiceID(r)
	if err != nil {
		return nil, err
	}
	v, err := a.api().Invoice(r.Context(), id)
	if err != nil {
		return nil, err
	}
	return map[string]any{"paid": v.Paid(), "main": a.balance(r.Context())}, nil
}

func (a *App) balance(ctx context.Context) *float64 {
	var id string
	a.st.View(func(s *store.State) { id = s.ClientID })
	w, err := a.api().Wallet(ctx, id)
	if err != nil {
		return nil
	}
	return &w.Main
}

func (a *App) openInvoice(r *http.Request) (any, error) {
	id, err := invoiceID(r)
	if err != nil {
		return nil, err
	}
	return nil, a.opt.OpenURL("https://my.cloudfly.vn/billing/invoices/" + strconv.Itoa(id))
}

func invoiceID(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		return 0, bad("Số hoá đơn không đúng.")
	}
	return id, nil
}

// fetchQR tải ảnh mã VietQR về dạng data:, vì giao diện không được phép gọi ra mạng.
func (a *App) fetchQR(ctx context.Context, raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if a.opt.QRBase != "" {
		base, err := url.Parse(a.opt.QRBase)
		if err != nil {
			return "", err
		}
		u.Scheme, u.Host = base.Scheme, base.Host
	}
	scheme, host := u.Scheme, u.Host
	c := &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(q *http.Request, via []*http.Request) error {
		if len(via) > 3 || q.URL.Scheme != scheme || q.URL.Host != host {
			return errors.New("ảnh mã QR bị chuyển sang nơi khác")
		}
		return nil
	}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", err
	}
	resp, err := c.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	const limit = 1 << 20
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	kind, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	switch {
	case err != nil:
		return "", err
	case resp.StatusCode != http.StatusOK, len(b) == 0, len(b) > limit,
		kind != "image/png" && kind != "image/jpeg" && kind != "image/svg+xml":
		return "", fmt.Errorf("không tải được ảnh mã QR (HTTP %d)", resp.StatusCode)
	}
	return "data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(b), nil
}
