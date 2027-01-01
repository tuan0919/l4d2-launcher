package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
)

type topUpJSON struct {
	ID     int
	Amount float64
	Before *float64
	Bank   *struct {
		Bank, Account, Name, Content string
		Amount                       float64
	}
	QR string
}

func (r *rig) topUp(amount int) (v topUpJSON) {
	r.t.Helper()
	if err := json.Unmarshal([]byte(r.must("POST", "/api/topup", fmt.Sprintf(`{"amount":%d}`, amount))), &v); err != nil {
		r.t.Fatal(err)
	}
	return
}

func TestTopUp(t *testing.T) {
	r := newRig(t)
	v := r.topUp(100000)
	if v.Bank == nil || v.Bank.Bank != "Vietcombank" || v.Bank.Account != "0000012345" || v.Bank.Name != "CONG TY CHAY THU" ||
		v.Bank.Content != "NAP0000007" || v.Bank.Amount != 100000 || v.Amount != 100000 || v.Before == nil || *v.Before != 85000 {
		t.Fatalf("thông tin chuyển khoản sai: %+v %+v", v, v.Bank)
	}
	if !strings.HasPrefix(v.QR, "data:image/svg+xml;base64,") {
		t.Fatalf("thiếu ảnh QR: %.60s", v.QR)
	}
	status := func() (s struct {
		Paid bool
		Main float64
	}) {
		json.Unmarshal([]byte(r.must("GET", fmt.Sprintf("/api/topup/%d", v.ID), "")), &s)
		return
	}
	if s := status(); s.Paid || s.Main != 85000 {
		t.Fatalf("chưa trả mà báo %+v", s)
	}
	r.w.Lock()
	r.w.Invoices[0].Paid, r.w.Balance = true, 185000
	r.w.Unlock()
	if s := status(); !s.Paid || s.Main != 185000 {
		t.Fatalf("đã trả mà báo %+v", s)
	}
	r.must("POST", "/api/refresh", "")
	r.wait("số dư mới", func(s stateJSON) bool { return s.Wallet != nil && s.Wallet.Main == 185000 })
	r.must("POST", fmt.Sprintf("/api/topup/%d/open", v.ID), "")
	if r.opened != fmt.Sprintf("https://my.cloudfly.vn/billing/invoices/%d", v.ID) {
		t.Fatal(r.opened)
	}
	if next := r.topUp(100000); next.ID == v.ID {
		t.Fatal("dùng lại hoá đơn đã trả")
	}
}

// Bấm nhiều lần chỉ được để lại một hoá đơn cho mỗi số tiền.
func TestTopUpReusesInvoice(t *testing.T) {
	r := newRig(t)
	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		go func() { defer wg.Done(); r.call("POST", "/api/topup", `{"amount":50000}`) }()
	}
	wg.Wait()
	a, b := r.topUp(50000), r.topUp(200000)
	if a.ID == b.ID || len(r.w.Invoices) != 2 {
		t.Fatalf("có %d hoá đơn", len(r.w.Invoices))
	}
	r.w.Lock()
	r.w.Invoices[0].Born = r.w.Invoices[0].Born.AddDate(0, 0, -3)
	r.w.Unlock()
	if c := r.topUp(50000); c.ID == a.ID {
		t.Fatal("dùng lại hoá đơn quá hạn")
	}
}

func TestTopUpRefusesBadInput(t *testing.T) {
	r := newRig(t)
	for _, b := range []string{`{}`, `{"amount":-50000}`, `{"amount":9000}`, `{"amount":60000000}`, `{"amount":"50000"}`, `{"amount":50000.5}`} {
		if code, out := r.call("POST", "/api/topup", b); code != 400 {
			t.Errorf("%s: %d %s", b, code, out)
		}
	}
	for _, id := range []string{"0", "-1", "abc", "9001%2F..%2Fx"} {
		if code, _ := r.call("POST", "/api/topup/"+id+"/open", ""); code == 200 {
			t.Errorf("mở được hoá đơn %s", id)
		}
	}
	if len(r.w.Invoices) != 0 || r.opened != "" {
		t.Fatal("dữ liệu sai vẫn lập hoá đơn")
	}
	if code, out := r.call("POST", "/api/topup", `{"amount":10000}`); code == 200 || !strings.Contains(out, "tối thiểu là 20.000") {
		t.Fatalf("phải báo nguyên văn lý do của CloudFly: %d %s", code, out)
	}
}

// Thông tin chuyển khoản đáng ngờ thì không được hiện ra.
func TestTopUpHidesDoubtfulBank(t *testing.T) {
	swap := func(from, to string) func(string) string {
		return func(s string) string { return strings.Replace(s, from, to, 1) }
	}
	for name, f := range map[string]func(string) string{
		"ảnh ở nơi khác":      swap("img.vietqr.io", "img.vietqr.io.example.com"),
		"không mã hoá":        swap("https://img.vietqr.io", "http://img.vietqr.io"),
		"lệch số tiền":        swap("amount=50000", "amount=5000000"),
		"lệch số tài khoản":   swap("970436-0000012345", "970436-9999999999"),
		"lệch nội dung":       swap("addInfo=NAP0000007", "addInfo=NAP0000008"),
		"nội dung có mã HTML": swap("addInfo=NAP0000007", "addInfo=%3Cb%3E"),
		"không có ảnh":        func(string) string { return "<p>Bảo trì</p>" },
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			r.w.BankHTML = f
			if v := r.topUp(50000); v.Bank != nil || v.QR != "" || v.ID == 0 {
				t.Fatalf("%+v %+v", v, v.Bank)
			}
		})
	}
}

// Không tải được ảnh QR thì vẫn có số tài khoản để chép tay.
func TestTopUpWithoutQRImage(t *testing.T) {
	r := newRig(t)
	r.w.QR.Close()
	if v := r.topUp(50000); v.Bank == nil || v.QR != "" {
		t.Fatalf("%+v", v)
	}
}
