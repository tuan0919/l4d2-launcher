package cloudfly

import (
	"context"
	"encoding/json"
	"errors"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Các endpoint /billing là của trang Portal, KHÔNG nằm trong tài liệu API công
// khai: CloudFly có thể đổi bất cứ lúc nào, nên nơi gọi luôn phải có đường lui
// là mở trang hoá đơn trên my.cloudfly.vn.

type Invoice struct {
	ID       int       `json:"id"`
	Status   string    `json:"status"` // unpaid, paid…
	Type     string    `json:"invoice_type"`
	Total    flexFloat `json:"total"`
	Currency string    `json:"currency"`
	Due      string    `json:"due_date"`
}

func (v *Invoice) Paid() bool { return v.Status == "paid" }

var vietnam = time.FixedZone("+07", 7*3600)

// Open: hoá đơn nạp tiền còn trả được ít nhất một giờ nữa.
func (v *Invoice) Open() bool {
	due, err := time.ParseInLocation("2006-01-02 15:04:05", v.Due, vietnam)
	return v.Status == "unpaid" && v.Type == "credit" && err == nil && time.Until(due) > time.Hour
}

func (c *Client) Invoice(ctx context.Context, id int) (*Invoice, error) {
	var v Invoice
	if err := c.do(ctx, http.MethodGet, "/billing/invoices/"+strconv.Itoa(id), nil, &v); err != nil {
		return nil, err
	}
	if v.ID != id || v.Status == "" {
		return nil, errors.New("CloudFly không trả thông tin hoá đơn")
	}
	return &v, nil
}

// TopUp trả hoá đơn nạp tiền đúng số tiền đang chờ trả; chưa có thì mới lập hoá đơn
// mới, để bấm nhiều lần không để lại nhiều hoá đơn thừa. Lập hoá đơn chưa mất tiền.
func (c *Client) TopUp(ctx context.Context, amount int) (*Invoice, error) {
	var list struct {
		Results []Invoice `json:"results"`
	}
	if err := c.do(ctx, http.MethodGet, "/billing/invoices?page_size=50&status=unpaid&invoice_type=credit&ordering=-id", nil, &list); err != nil {
		return nil, err
	}
	for _, v := range list.Results {
		if v.Open() && float64(v.Total) == float64(amount) && v.Currency == "VND" {
			return &v, nil
		}
	}
	var made struct {
		InvoiceID json.Number `json:"invoice_id"`
		ID        json.Number `json:"id"`
	}
	if err := c.do(ctx, http.MethodPost, "/billing/invoices/add_credit_invoice", map[string]any{"credit": amount}, &made); err != nil {
		return nil, err
	}
	id, err := strconv.Atoi(made.InvoiceID.String())
	if err != nil {
		if id, err = strconv.Atoi(made.ID.String()); err != nil {
			return nil, errors.New("CloudFly đã nhận yêu cầu nạp tiền nhưng không trả số hoá đơn. Hãy mở trang CloudFly để trả.")
		}
	}
	return c.Invoice(ctx, id)
}

// BankTransfer là thông tin chuyển khoản CloudFly trả cho một hoá đơn.
type BankTransfer struct {
	Bank    string  `json:"bank"`
	Account string  `json:"account"`
	Name    string  `json:"name"`
	Content string  `json:"content"`
	Amount  float64 `json:"amount"`
	QR      string  `json:"-"` // địa chỉ ảnh mã VietQR
}

// ErrNoBank: không đọc chắc chắn được thông tin chuyển khoản. Khi đó không hiện gì
// cả, thà mở trang CloudFly còn hơn để người dùng chuyển nhầm.
var ErrNoBank = errors.New("chưa đọc được thông tin chuyển khoản của CloudFly")

const QRHost = "img.vietqr.io"

var (
	reImg     = regexp.MustCompile(`(?i)<img[^>]*\ssrc\s*=\s*["'](https://` + regexp.QuoteMeta(QRHost) + `/[^"']+)["']`)
	reQRPath  = regexp.MustCompile(`^/image/[A-Za-z0-9]+-([0-9]{6,24})-[A-Za-z0-9_]+\.(?:jpg|png|svg)$`)
	reTag     = regexp.MustCompile(`(?s)<[^>]*>`)
	reContent = regexp.MustCompile(`^[A-Za-z0-9 ]{4,50}$`)
)

// Bank đọc thông tin chuyển khoản của hoá đơn. CloudFly gửi nó dưới dạng một đoạn
// HTML có ảnh VietQR: lấy số liệu từ địa chỉ ảnh rồi đối chiếu với phần chữ.
func (c *Client) Bank(ctx context.Context, v *Invoice) (*BankTransfer, error) {
	var r struct {
		Gateways []struct {
			Code    string `json:"code"`
			Payable *bool  `json:"is_payable"`
			Options []struct {
				Name string `json:"name"`
				HTML string `json:"description"`
			} `json:"options"`
		} `json:"gateways"`
	}
	if err := c.do(ctx, http.MethodGet, "/billing/invoices/"+strconv.Itoa(v.ID)+"/payment_options", nil, &r); err != nil {
		return nil, err
	}
	for _, g := range r.Gateways {
		if g.Code != "bank_transfer" || g.Payable != nil && !*g.Payable {
			continue
		}
		for _, o := range g.Options {
			if b := parseBank(o.HTML, v); b != nil {
				b.Bank = o.Name
				return b, nil
			}
		}
	}
	return nil, ErrNoBank
}

func parseBank(src string, v *Invoice) *BankTransfer {
	m := reImg.FindStringSubmatch(src)
	if m == nil || v.Currency != "VND" {
		return nil
	}
	u, err := url.Parse(strings.ReplaceAll(html.UnescapeString(m[1]), " ", "%20"))
	if err != nil || u.Host != QRHost || u.User != nil {
		return nil
	}
	path := reQRPath.FindStringSubmatch(u.Path)
	if path == nil {
		return nil
	}
	q := u.Query()
	b := &BankTransfer{Account: path[1], Name: q.Get("accountName"), Content: q.Get("addInfo")}
	b.Amount, _ = strconv.ParseFloat(q.Get("amount"), 64)
	if b.Amount <= 0 || b.Amount != float64(v.Total) || !reContent.MatchString(b.Content) {
		return nil
	}
	words := " " + strings.Join(strings.Fields(html.UnescapeString(reTag.ReplaceAllString(src, " "))), " ") + " "
	if !strings.Contains(words, " "+b.Account+" ") || !strings.Contains(words, " "+b.Content+" ") {
		return nil
	}
	u.RawQuery = q.Encode()
	b.QR = u.String()
	return b
}
