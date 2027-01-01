// Package steam: đổi SteamID và hỏi thông tin server qua giao thức A2S_INFO.
package steam

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const id64Base = 76561197960265728

var (
	reID64 = regexp.MustCompile(`(?:^|/profiles/)(7656119\d{10})(?:$|[/?#])`)
	reID2  = regexp.MustCompile(`^STEAM_[01]:([01]):(\d{1,10})$`)
	reID3  = regexp.MustCompile(`^\[?U:1:(\d{1,10})\]?$`)
)

// ParseID nhận SteamID64, link /profiles/, STEAM_x:y:z hoặc [U:1:n]; trả dạng
// STEAM_1:y:z mà SourceMod dùng cho L4D2.
func ParseID(s string) (string, error) {
	s = strings.TrimSpace(s)
	if m := reID64.FindStringSubmatch(s); m != nil {
		n, _ := strconv.ParseUint(m[1], 10, 64)
		if n < id64Base {
			return "", errors.New("SteamID64 không hợp lệ")
		}
		n -= id64Base
		return fmt.Sprintf("STEAM_1:%d:%d", n&1, n>>1), nil
	}
	if m := reID2.FindStringSubmatch(strings.ToUpper(s)); m != nil {
		return "STEAM_1:" + m[1] + ":" + m[2], nil
	}
	if m := reID3.FindStringSubmatch(strings.ToUpper(s)); m != nil {
		n, _ := strconv.ParseUint(m[1], 10, 64)
		return fmt.Sprintf("STEAM_1:%d:%d", n&1, n>>1), nil
	}
	if strings.Contains(s, "/id/") {
		return "", errors.New("link dạng /id/ không chứa SteamID; mở steamid.io để lấy SteamID64 (17 chữ số)")
	}
	return "", fmt.Errorf("%q không phải SteamID", s)
}

type Info struct {
	Name       string `json:"name"`
	Map        string `json:"map"`
	Players    int    `json:"players"`
	MaxPlayers int    `json:"max_players"`
}

var a2sRequest = append([]byte("\xFF\xFF\xFF\xFFTSource Engine Query"), 0)

// Query hỏi server game từ máy người dùng, tức cũng kiểm tra được cổng UDP có thông không.
func Query(ctx context.Context, addr string) (*Info, error) {
	conn, err := (&net.Dialer{}).DialContext(ctx, "udp", addr)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	req, buf := a2sRequest, make([]byte, 2048)
	for i := 0; i < 5; i++ {
		if _, err := conn.Write(req); err != nil {
			return nil, err
		}
		conn.SetReadDeadline(time.Now().Add(1500 * time.Millisecond))
		n, err := conn.Read(buf)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			continue
		}
		p := buf[:n]
		if n >= 9 && p[4] == 'A' { // challenge
			req = append(append([]byte(nil), a2sRequest...), p[5:9]...)
			continue
		}
		return parseInfo(p)
	}
	return nil, errors.New("server game không trả lời")
}

func parseInfo(p []byte) (*Info, error) {
	bad := errors.New("server game trả dữ liệu lạ")
	if len(p) < 6 || binary.LittleEndian.Uint32(p) != 0xFFFFFFFF || p[4] != 'I' {
		return nil, bad
	}
	p = p[6:]
	var s [4]string // name, map, folder, game
	for i := range s {
		j := bytes.IndexByte(p, 0)
		if j < 0 {
			return nil, bad
		}
		s[i], p = string(p[:j]), p[j+1:]
	}
	if len(p) < 4 {
		return nil, bad
	}
	return &Info{Name: s[0], Map: s[1], Players: int(p[2]), MaxPlayers: int(p[3])}, nil
}
