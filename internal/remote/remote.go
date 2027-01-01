// Package remote: phiên SSH tới VPS (khoá riêng từng server, host key ghim lần đầu).
package remote

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

var ErrHostKey = errors.New("máy chủ đổi khoá nhận dạng (host key). App ngừng kết nối để tránh bị giả mạo")

// IsAuth cho biết lỗi do sai khoá/mật khẩu chứ không phải do mạng.
func IsAuth(err error) bool {
	return err != nil && strings.Contains(err.Error(), "unable to authenticate")
}

func NewKey(comment string) (private, public string, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	blk, err := ssh.MarshalPrivateKey(priv, comment)
	if err != nil {
		return "", "", err
	}
	sp, err := ssh.NewPublicKey(pub)
	if err != nil {
		return "", "", err
	}
	line := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(sp))) + " " + comment
	return string(pem.EncodeToMemory(blk)), line, nil
}

type Target struct {
	Addr       string // host:port
	User       string
	PrivateKey string
	Password   string // tuỳ chọn, chỉ dùng khi máy không nhận khoá
	HostKey    string // rỗng ở lần đầu
}

type Conn struct {
	c       *ssh.Client
	sudo    bool
	HostKey string
}

func Dial(ctx context.Context, t Target) (*Conn, error) {
	signer, err := ssh.ParsePrivateKey([]byte(t.PrivateKey))
	if err != nil {
		return nil, err
	}
	auth := []ssh.AuthMethod{ssh.PublicKeys(signer)}
	if t.Password != "" {
		auth = append(auth, ssh.Password(t.Password))
	}
	seen, mismatch := "", false
	cfg := &ssh.ClientConfig{
		User: t.User, Auth: auth, Timeout: 15 * time.Second,
		// Một loại khoá cố định để lần sau so đúng khoá đã ghim.
		HostKeyAlgorithms: []string{ssh.KeyAlgoED25519},
		HostKeyCallback: func(_ string, _ net.Addr, k ssh.PublicKey) error {
			seen = strings.TrimSpace(string(ssh.MarshalAuthorizedKey(k)))
			if t.HostKey != "" && t.HostKey != seen {
				mismatch = true
				return ErrHostKey
			}
			return nil
		},
	}
	nc, err := (&net.Dialer{Timeout: 15 * time.Second}).DialContext(ctx, "tcp", t.Addr)
	if err != nil {
		return nil, err
	}
	nc.SetDeadline(time.Now().Add(30 * time.Second))
	cc, chans, reqs, err := ssh.NewClientConn(nc, t.Addr, cfg)
	if err != nil {
		nc.Close()
		if mismatch {
			return nil, ErrHostKey
		}
		return nil, err
	}
	nc.SetDeadline(time.Time{})
	return &Conn{c: ssh.NewClient(cc, chans, reqs), sudo: t.User != "root", HostKey: seen}, nil
}

func (c *Conn) Close() error { return c.c.Close() }

// Quote bọc chuỗi an toàn cho shell POSIX.
func Quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// Run chạy script bash bằng root, trả stdout. ctx hết hạn thì đóng phiên.
func (c *Conn) Run(ctx context.Context, script string, stdin io.Reader) ([]byte, error) {
	var out bytes.Buffer
	err := c.Stream(ctx, script, stdin, &out)
	return out.Bytes(), err
}

// Stream giống Run nhưng ghi stdout vào out ngay khi có.
func (c *Conn) Stream(ctx context.Context, script string, stdin io.Reader, out io.Writer) error {
	s, err := c.c.NewSession()
	if err != nil {
		return err
	}
	defer s.Close()
	var errb bytes.Buffer
	s.Stdout, s.Stderr, s.Stdin = out, &errb, stdin
	cmd := "bash -c " + Quote(script)
	if c.sudo {
		cmd = "sudo -n " + cmd
	}
	done := make(chan error, 1)
	go func() { done <- s.Run(cmd) }()
	select {
	case <-ctx.Done():
		c.c.Close()
		<-done // sau đây không còn ai ghi vào out
		return ctx.Err()
	case err = <-done:
	}
	if err != nil {
		if m := strings.TrimSpace(errb.String()); m != "" {
			err = fmt.Errorf("%w: %s", err, m)
		}
	}
	return err
}

// Watch giữ phiên SSH sống và phát hiện đứt mạng; kênh trả về đóng khi phiên kết thúc.
func (c *Conn) Watch() <-chan struct{} {
	done := make(chan struct{})
	go func() { c.c.Wait(); close(done) }()
	go func() {
		for {
			select {
			case <-done:
				return
			case <-time.After(20 * time.Second):
			}
			ok := make(chan error, 1)
			go func() { _, _, e := c.c.SendRequest("keepalive@openssh.com", true, nil); ok <- e }()
			select {
			case e := <-ok:
				if e == nil {
					continue
				}
			case <-time.After(20 * time.Second):
			}
			c.c.Close()
			return
		}
	}()
	return done
}

// IsExit cho biết lệnh đã chạy xong trên VPS và trả mã lỗi (khác với đứt kết nối).
func IsExit(err error) bool {
	var e *ssh.ExitError
	return errors.As(err, &e)
}
