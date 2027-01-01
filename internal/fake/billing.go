package fake

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// bankHTML giữ đúng dạng CloudFly trả thật; số tài khoản ở đây là bịa.
const bankHTML = `<div class="border p-3 rounded">
  <div><img src="https://media.cloudfly.vn/posts/Icon-Vietcombank.png" width="20" alt="Vietcombank Icon" /> Vietcombank</div>
  <div><img
        src="https://img.vietqr.io/image/970436-0000012345-pPm9TiK.jpg?amount=%[1]d&addInfo=NAP0000007&accountName=CONG TY CHAY THU"
        style="width: 200px"></div>
  <div><span class="mr-1">Số tài khoản:</span> <span class="font-bold">0000012345</span></div>
  <div><span class="mr-1">Số tiền:</span> <span class="font-bold">%[1]d VNĐ</span></div>
  <div><span class="mr-1">Nội dung chuyển khoản:</span> <span class="font-bold">NAP0000007</span></div>
</div>`

// settle trả các hoá đơn đã tới giờ tự trả.
func (w *World) settle() {
	for _, v := range w.Invoices {
		if w.PayAfter > 0 && !v.Paid && time.Since(v.Born) > w.PayAfter {
			v.Paid = true
			w.Balance += v.Amount
		}
	}
}

func (w *World) billing(path, method string, in map[string]any, reply func(int, any)) {
	type m = map[string]any
	w.settle()
	view := func(v *Invoice) m {
		s := "unpaid"
		if v.Paid && !w.SilentPay {
			s = "paid"
		}
		return m{"id": v.ID, "status": s, "invoice_type": "credit", "total": fmt.Sprintf("%.2f", v.Amount), "currency": "VND",
			"due_date": v.Born.Add(48 * time.Hour).In(time.FixedZone("", 7*3600)).Format("2006-01-02 15:04:05")}
	}
	switch {
	case path == "":
		res := []m{}
		for _, v := range w.Invoices {
			if x := view(v); x["status"] == "unpaid" {
				res = append(res, x)
			}
		}
		reply(200, m{"count": len(res), "results": res})
		return
	case path == "add_credit_invoice" && method == http.MethodPost:
		amount, _ := in["credit"].(float64)
		if w.NoTopUp || amount < 20000 {
			reply(400, m{"detail": "Số tiền nạp tối thiểu là 20.000 VND"})
			return
		}
		v := &Invoice{ID: 9001 + len(w.Invoices), Amount: amount, Born: time.Now()}
		w.Invoices = append(w.Invoices, v)
		reply(200, m{"invoice_id": v.ID})
		return
	}
	id, action, _ := strings.Cut(path, "/")
	n, _ := strconv.Atoi(id)
	for _, v := range w.Invoices {
		if v.ID != n {
			continue
		}
		if action == "payment_options" {
			s := fmt.Sprintf(bankHTML, int(v.Amount))
			if w.BankHTML != nil {
				s = w.BankHTML(s)
			}
			reply(200, m{"gateways": []m{{"code": "momo", "is_payable": true, "options": []m{}},
				{"code": "bank_transfer", "is_payable": true, "options": []m{{"name": "Vietcombank", "value": "vcb", "description": s}}}}})
			return
		}
		reply(200, view(v))
		return
	}
	reply(404, m{"detail": "Không tìm thấy."})
}

// qrImage vẽ một hình giống mã QR nhưng ghi rõ là mẫu, không quét được.
func qrImage(rw http.ResponseWriter, r *http.Request) {
	if p, ok := strings.CutSuffix(r.URL.Path, ".jpg"); ok { // VietQR thật cũng chuyển hướng như vậy
		http.Redirect(rw, r, p+".svg?"+r.URL.RawQuery, http.StatusMovedPermanently)
		return
	}
	var b strings.Builder
	for i, x := 0, uint32(7); i < 29*29; i++ {
		x = x*1664525 + 1013904223
		if x>>30&1 == 1 {
			fmt.Fprintf(&b, "M%d %dh1v1h-1z", i%29+2, i/29+2)
		}
	}
	rw.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	fmt.Fprintf(rw, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 33 33"><rect width="33" height="33" fill="#fff"/><path d="%s"/><rect x="6" y="12" width="21" height="9" fill="#fff"/><text x="16.5" y="18.6" font-size="6" text-anchor="middle" font-family="sans-serif">MẪU</text></svg>`, b.String())
}
