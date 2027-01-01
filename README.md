# L4D2 Launcher

App Windows giúp người không rành kỹ thuật tự thuê máy trên [CloudFly](https://my.cloudfly.vn/), cài server Left 4 Dead 2 kèm plugin và quản lý nó, không cần mở terminal.

## Cách dùng

1. Mở `L4D2Launcher.exe`. Windows có thể hiện cảnh báo SmartScreen vì file chưa được ký số.
2. Trên trang CloudFly: vào **Tài khoản**, mở tab **Truy cập API**, bấm **Kích hoạt API** rồi chép khoá. Tạo khoá mới sẽ làm khoá cũ mất hiệu lực.
3. Dán khoá vào app, bấm **Kết nối**.
4. Bấm **Tạo server đầu tiên**, đặt tên, chọn nơi đặt máy và gói máy, xem giá rồi xác nhận. Từ lúc này CloudFly bắt đầu tính tiền.
5. Chờ cài xong. Bước lâu nhất là tải khoảng 5 GB game; có [ổ lưu trữ](#ổ-lưu-trữ-để-lần-sau-cài-nhanh) thì chỉ phải tải lần đầu. Lỗi giữa chừng thì bấm **Thử lại**, app làm tiếp trên máy cũ, không thuê thêm máy.
6. Gửi địa chỉ server cho bạn bè, hoặc bấm **Vào chơi**.

> Tắt máy vẫn bị tính tiền. Chỉ **Xoá server** mới dừng tính tiền, và xoá là mất hết dữ liệu trên máy đó.

## Các tab

| Tab | Dùng để |
| --- | --- |
| Máy chủ | Xem tình trạng, vào chơi, khởi động lại game, cập nhật, bật/tắt/xoá máy |
| Plugin | Bật/tắt plugin, thêm hoặc gỡ file `.smx` |
| Addon | Tìm và cài từ Steam Workshop, tải lên `.vpk`, báo và cập nhật addon có bản mới, xoá addon |
| Cấu hình | Tên và mật khẩu server, đổi map, số người, quái, sát thương, thông báo, quản trị viên và người bị cấm, sửa file cvar |
| Lệnh | Gõ lệnh console của server game, xem kết quả |
| Ổ lưu trữ | Ổ Block Storage: tình trạng, dung lượng đã dùng, bản game trong ổ, giá và hạn trả tiền |
| Deploy | Số dư, tiền mỗi giờ, còn chạy được bao lâu, máy nào đang deploy, lịch sử và nhật ký |
| Tài khoản | API key, ngôn ngữ (Việt/Anh), giao diện sáng/tối/theo Windows |

Plugin đã tắt, plugin tự thêm và cấu hình đã sửa được giữ lại khi bấm **Cập nhật**.

## Mỗi tài khoản một server

App chỉ cho chạy **một** server trên mỗi tài khoản CloudFly, dù app được mở ở bao nhiêu máy tính.

- App nhận ra server L4D2 qua tên máy trên CloudFly (`l4d2-` và 8 ký tự). Trước khi thuê máy, app xem lại danh sách đó; đã có server thì không tạo thêm.
- Hai máy tính cùng bấm tạo một lúc: server tạo trước được giữ, bên tạo sau tự xoá máy vừa thuê.
- Mở app ở máy tính khác, hoặc sau khi cài lại Windows: tab Máy chủ hiện server đang có, bấm **Quản lý server này** để dùng tiếp.
- CloudFly nhận lệnh nhưng dựng máy hỏng: app tự xoá máy hỏng rồi tạo lại, tối đa 3 lần.
- Đừng đổi tên máy `l4d2-…` trên trang CloudFly, vì app sẽ không nhận ra nó nữa.

## Ổ lưu trữ để lần sau cài nhanh

Không bắt buộc. Có ổ thì server sau chép game từ ổ ra thay vì tải lại từ Steam.

1. Trên trang CloudFly, thuê một ổ **Block Storage**, loại HDD 40 GB là đủ (tháng 1/2027: 40.000 đ/tháng, chưa VAT). Ổ chỉ gắn được vào máy **cùng khu vực** với nó.
2. Tạo server trong app như bình thường. App chọn sẵn khu vực có ổ. Lần đầu game vẫn tải từ Steam, tải xong app cất một bản vào ổ.
3. Từ lần sau, app gắn ổ vào máy mới, chép game ra rồi tháo ổ.

Đo thật ngày 01/01/2027 ở Việt Nam 02, gói rẻ nhất: tải từ Steam mất 7 phút 27 giây, lấy từ ổ mất 3 phút 18 giây. Lần đầu có thêm khoảng 2 phút để cất game vào ổ.

- Trong ổ chỉ có game gốc, cất trước khi cài plugin. Server mới luôn bắt đầu từ bản gốc, không dính cấu hình, mật khẩu hay addon của server cũ.
- Game có bản mới trên Steam thì lần cài đó tải phần mới rồi cất lại vào ổ.
- Ổ chỉ gắn vào máy trong lúc cài, nên xoá server không làm mất ổ.
- Ổ trống được app định dạng. Ổ đã có dữ liệu khác thì app không đụng tới.
- Ổ bận, hỏng hoặc khác khu vực: app tải game từ Steam như thường, chỉ chậm hơn.
- App không thuê, gia hạn hay xoá ổ. Các việc đó làm trên trang CloudFly.

## Nạp tiền ngay trong app

Nút **Nạp tiền** nằm dưới số dư ở góc trái, trong tab Deploy, tab Tài khoản và trong bảng tạo server khi số dư không đủ.

1. Chọn số tiền (10.000 đ đến 50.000.000 đ, chẵn nghìn), bấm **Tiếp tục**. CloudFly lập một hoá đơn chờ thanh toán; chưa chuyển khoản thì chưa mất tiền.
2. Quét mã QR bằng app ngân hàng, hoặc chép số tài khoản, số tiền và nội dung. Nhập tay thì phải giữ đúng nội dung.
3. Cứ để bảng mở, tiền về là app tự báo và cập nhật số dư. Đóng bảng cũng không sao, tiền vẫn vào tài khoản CloudFly.

- App không tự chuyển tiền và không hỏi thông tin thẻ hay ngân hàng của bạn.
- Số tài khoản nhận tiền lấy từ hoá đơn của CloudFly mỗi lần nạp, không ghi sẵn trong app. Thông tin không khớp nhau thì app không hiện mã, chỉ đưa nút mở hoá đơn trên trang CloudFly.
- Đang có hoá đơn chưa trả cùng số tiền và còn hạn thì app dùng lại, không lập thêm.
- MoMo, PayPal và cách khác: bấm nút mở hoá đơn trên trang CloudFly.
- Mã QR do `img.vietqr.io` vẽ, đúng dịch vụ mà trang CloudFly dùng.

## Dữ liệu và bảo mật

- Dữ liệu nằm ở `%APPDATA%\L4D2Launcher`. API key và khoá SSH được mã hoá bằng tài khoản Windows (DPAPI), chép sang máy khác không dùng được.
- App chỉ mở giao diện ở `127.0.0.1`, có mã bí mật mới mỗi lần chạy.
- Tường lửa của VPS chỉ mở cổng 22, 80 và 27015. Trên máy không có web quản trị: app làm mọi việc qua SSH.
- Dấu vân tay SSH của máy được ghi nhớ. Nếu nó thay đổi, app từ chối kết nối.

## Build

Cần Go 1.26 trở lên.

```powershell
.\build.bat
```

Lệnh này chép `..\scripts\*.sh` vào bộ cài, chạy `go vet` và `go test`, rồi tạo `dist\L4D2Launcher.exe`. Sửa script trong `scripts/` thì phải build lại app.

## Chạy thử không tốn tiền

```powershell
go run ./cmd/mock -data C:\tam\mock -step 200ms
```

Lệnh in ra địa chỉ giao diện và API key giả. Không có máy thật nào được tạo.

| Cờ | Ý nghĩa |
| --- | --- |
| `-fail game` | Bước `game` lỗi một lần, để thử nút Thử lại |
| `-totp` | Xoá máy cần mã 2 lớp `123456` |
| `-full` | Ổ lưu trữ đã có sẵn bản game |
| `-other` | Tài khoản đã có server tạo từ máy tính khác |
| `-pay 40s` | Hoá đơn nạp tiền tự được trả sau 40 giây (mặc định 12 giây) |
| `-game ..\l4d2-sourcemod` | Lấy plugin và cấu hình từ thư mục thật, để thử tab Plugin và Cấu hình |

## Cấu trúc code

| Đường dẫn | Nội dung |
| --- | --- |
| `main.go` | Mở cửa sổ WebView2 (thiếu thì dùng Edge) |
| `internal/cloudfly` | Gọi API CloudFly |
| `internal/remote` | SSH, chép file |
| `internal/store` | Lưu `state.json`, mã hoá khoá |
| `internal/app/deploy.go` | Các bước tạo máy và cài đặt |
| `internal/app/disk.go` | Ổ lưu trữ: chọn, gắn, tháo, đọc tình trạng |
| `internal/app/single.go` | Mỗi tài khoản một server, nhận quản lý server có sẵn |
| `internal/app/topup.go`, `internal/cloudfly/billing.go` | Nạp tiền: lập hoá đơn, đọc thông tin chuyển khoản, chờ tiền về |
| `internal/app/manage.go` | Tab Plugin |
| `internal/app/config.go`, `cfgfile.go` | Tab Cấu hình, đọc và sửa file `.cfg` |
| `internal/app/addons.go`, `workshop.go` | Tab Addon, tìm và tải từ Steam Workshop |
| `internal/app/people.go` | Quản trị viên, người bị cấm, tab Lệnh |
| `internal/app/payload/install.sh` | Bộ cài chạy trên VPS, chạy lại nhiều lần được |
| `internal/app/payload/disk.sh` | Cất bản game vào ổ lưu trữ và chép ra |
| `internal/app/payload/game.sh` | Các lệnh app gọi khi quản lý server (đọc/ghi cấu hình, addon, gửi lệnh vào game) |
| `internal/app/payload/keep.sh` | Giữ lựa chọn của người dùng qua mỗi lần cập nhật |
| `internal/app/ui` | Giao diện HTML/CSS/JS, không cần bước build |
| `internal/fake`, `cmd/mock` | CloudFly và VPS giả để test |

### Việc hay gặp

- **Thêm chữ trên giao diện:** viết tiếng Việt trong `t('…')`, thêm bản Anh vào `ui/en.js`. `go test ./internal/app` báo lỗi nếu thiếu bản dịch.
- **Thêm cvar vào tab Cấu hình:** thêm ô vào `ui/config-data.js`, ghi file `.cfg` chứa cvar đó vào `cvar-files.json`, thêm bản Anh vào `ui/en-config.js`.
- **Thêm icon:** sửa danh sách tên trong `tools/icons.mjs` rồi chạy theo chỉ dẫn đầu file.
- **Đổi icon hoặc phiên bản exe:** sửa `winres/`, rồi chạy `go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64`.

Font và icon đi kèm có giấy phép ghi ở `internal/app/ui/licenses.txt`.
